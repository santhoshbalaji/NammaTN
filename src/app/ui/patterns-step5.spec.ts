import { provideHttpClient, withXhr } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { ChangeDetectionStrategy, Component, signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { afterEach, describe, expect, it } from 'vitest';
import { environment } from '../../environments/environment';
import { NotificationService } from '../core/notifications/notification.service';
import type { AppNotification } from '../core/notifications/notification.models';
import { HlmButton, buttonVariants } from '@spartan-ng/helm/button';
import { BUTTON_SIZES, BUTTON_VARIANTS, type ButtonSize, type ButtonVariant } from './helm/button/src/lib/hlm-button.variants';
import { UiEditableTableImports } from './editable-table';
import { UiBtn } from './ui-btn.directive';

const settle = async (f: { detectChanges(): void; whenStable(): Promise<unknown> }) => {
  f.detectChanges();
  await f.whenStable();
  await new Promise((r) => setTimeout(r, 0));
  f.detectChanges();
};

afterEach(() => TestBed.resetTestingModule());

const classSet = (el: Element) => new Set([...el.classList].filter((c) => !c.startsWith('ng-')));

@Component({
  imports: [UiBtn, HlmButton],
  changeDetection: ChangeDetectionStrategy.Eager,
  template: `
    <button id="ui" uiBtn [variant]="variant()" [size]="size()">x</button>
    <button id="hlm" hlmBtn [variant]="variant()" [size]="size()">x</button>
  `,
})
class BtnHost {
  readonly variant = signal<ButtonVariant>('default');
  readonly size = signal<ButtonSize>('default');
}

describe('uiBtn (initial-bundle button)', () => {
  it('renders exactly the helm button classes for every variant and size', async () => {
    const f = TestBed.createComponent(BtnHost);
    for (const v of Object.keys(BUTTON_VARIANTS) as ButtonVariant[]) {
      for (const s of Object.keys(BUTTON_SIZES) as ButtonSize[]) {
        f.componentInstance.variant.set(v);
        f.componentInstance.size.set(s);
        await settle(f);
        const ui = f.nativeElement.querySelector('#ui') as HTMLElement;
        const hlm = f.nativeElement.querySelector('#hlm') as HTMLElement;
        expect(classSet(ui), `${v}/${s}`).toEqual(classSet(hlm));
        // and the recipe itself is the shared maps (no drift between the two).
        expect(buttonVariants({ variant: v, size: s }).split(' ').sort()).toEqual(
          [...`hlm-btn group/button ${BUTTON_VARIANTS[v]} ${BUTTON_SIZES[s]}`.split(' ')].sort(),
        );
      }
    }
  });

  it('keeps static classes next to the variant classes', async () => {
    @Component({ imports: [UiBtn], template: `<button uiBtn variant="ghost" class="bell-button">x</button>` })
    class StaticHost {}
    const f = TestBed.createComponent(StaticHost);
    await settle(f);
    const b = f.nativeElement.querySelector('button') as HTMLElement;
    expect(b.classList.contains('bell-button')).toBe(true);
    expect(b.classList.contains('hlm-btn')).toBe(true);
    expect(b.getAttribute('data-slot')).toBe('button');
  });
});

@Component({
  imports: [UiEditableTableImports],
  changeDetection: ChangeDetectionStrategy.Eager,
  template: `
    <table><tbody>
      <tr uiEditableRow [editing]="editing()" [saving]="saving()" (cancel)="log.push('esc')">
        <td>@if (editing()) { <input uiCellInput="sm" value="3" /> }</td>
        <td>
          <ui-row-edit-actions [editing]="editing()" [saving]="saving()" [error]="error()" rowLabel="2024-25"
            (edit)="log.push('edit'); editing.set(true)" (save)="log.push('save')" (cancel)="log.push('cancel'); editing.set(false)" />
        </td>
      </tr>
    </tbody></table>
  `,
})
class EditHost {
  readonly editing = signal(false);
  readonly saving = signal(false);
  readonly error = signal('');
  log: string[] = [];
}

describe('editable table (uiEditableRow · uiCellInput · ui-row-edit-actions)', () => {
  it('switches Edit → Save/Cancel, names the row, reports busy state and errors', async () => {
    const f = TestBed.createComponent(EditHost);
    await settle(f);
    const root = f.nativeElement as HTMLElement;
    const row = root.querySelector('tr') as HTMLElement;
    const buttons = () => [...root.querySelectorAll('button')] as HTMLButtonElement[];
    expect(buttons().map((b) => b.getAttribute('aria-label'))).toEqual(['Edit: 2024-25']);
    expect(row.hasAttribute('data-editing')).toBe(false);

    buttons()[0].click();
    await settle(f);
    expect(row.getAttribute('data-editing')).toBe('true');
    expect(root.querySelector('input')?.getAttribute('data-size')).toBe('sm');
    expect(buttons().map((b) => b.textContent?.trim())).toEqual(['Save', 'Cancel']);

    f.componentInstance.saving.set(true);
    f.componentInstance.error.set('Could not save.');
    await settle(f);
    expect(row.getAttribute('aria-busy')).toBe('true');
    expect(buttons().every((b) => b.disabled)).toBe(true);
    expect(root.querySelector('[role="alert"]')?.textContent?.trim()).toBe('Could not save.');

    // Escape is ignored while saving, cancels once idle.
    row.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
    f.componentInstance.saving.set(false);
    await settle(f);
    row.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
    buttons()[1].click();
    await settle(f);
    expect(f.componentInstance.log).toEqual(['edit', 'esc', 'cancel']);
  });
});

const n = (id: number, read = false): AppNotification =>
  ({ id, type: 'issue_update', title: `N${id}`, body: '', read, createdAt: '2026-11-16T00:00:00Z' }) as AppNotification;

describe('NotificationService — bell list vs /notifications page', () => {
  const base = `${environment.apiUrl}/notifications`;
  const setup = () => {
    TestBed.configureTestingModule({ providers: [provideHttpClient(withXhr()), provideHttpClientTesting()] });
    return { svc: TestBed.inject(NotificationService), http: TestBed.inject(HttpTestingController) };
  };

  it('the bell always loads the latest, without touching the page the list is on', () => {
    const { svc, http } = setup();
    svc.list(false, 30, 30).subscribe(); // /notifications on page 2
    http.expectOne((r) => r.url === base && r.params.get('offset') === '30').flush([n(10), n(9)]);
    expect(svc.items().map((x) => x.id)).toEqual([10, 9]);

    svc.loadRecent(); // open the bell
    const req = http.expectOne((r) => r.url === base && r.params.get('offset') === '0');
    expect(req.request.params.get('limit')).toBe('8');
    req.flush([n(40), n(39)]);
    expect(svc.recent().map((x) => x.id)).toEqual([40, 39]);
    expect(svc.items().map((x) => x.id)).toEqual([10, 9]); // page 2 untouched
    http.verify();
  });

  it('read state stays in step across both lists', () => {
    const { svc, http } = setup();
    svc.unreadCount.set(2);
    svc.list().subscribe();
    http.expectOne((r) => r.url === base).flush([n(40), n(39)]);
    svc.loadRecent();
    http.expectOne((r) => r.url === base).flush([n(40), n(39)]);

    svc.markRead(40);
    http.expectOne(`${base}/40/read`).flush({});
    expect(svc.items().find((x) => x.id === 40)?.read).toBe(true);
    expect(svc.recent().find((x) => x.id === 40)?.read).toBe(true);
    expect(svc.unreadCount()).toBe(1); // counted once, not per list

    svc.markAllRead();
    http.expectOne(`${base}/read-all`).flush({});
    expect([...svc.items(), ...svc.recent()].every((x) => x.read)).toBe(true);
    expect(svc.unreadCount()).toBe(0);
    http.verify();
  });
});
