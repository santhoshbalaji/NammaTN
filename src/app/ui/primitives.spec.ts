import { ChangeDetectionStrategy, Component, signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { afterEach, describe, expect, it } from 'vitest';
import { ButtonComponent } from './button.component';
import { ComboboxComponent, type ComboboxOption } from './combobox.component';
import { ConfirmDialogComponent } from './confirm-dialog.component';
import { InputDirective } from './input.directive';
import { SwitchComponent } from './switch.component';

// jsdom has no ResizeObserver / scrollIntoView; brain's autocomplete uses both.
globalThis.ResizeObserver ??= class {
  observe(): void {}
  unobserve(): void {}
  disconnect(): void {}
} as unknown as typeof ResizeObserver;
Element.prototype.scrollIntoView ??= function () {};

const settle = async (f: { detectChanges(): void; whenStable(): Promise<unknown> }) => {
  f.detectChanges();
  await f.whenStable();
  await new Promise((r) => setTimeout(r, 0));
  f.detectChanges();
};

afterEach(() => {
  TestBed.resetTestingModule();
  document.querySelectorAll('.cdk-overlay-container').forEach((n) => n.remove());
});

@Component({
  imports: [SwitchComponent],
  changeDetection: ChangeDetectionStrategy.Eager,
  template: `<ui-switch [checked]="on()" ariaLabel="Portal" (checkedChange)="requests.push($event); accept && on.set($event)" />`,
})
class SwitchHost {
  readonly on = signal(false);
  accept = true;
  requests: boolean[] = [];
}

describe('ui-switch (brain switch)', () => {
  const btn = (el: HTMLElement) => el.querySelector('button[role="switch"]') as HTMLButtonElement;

  it('is an accessible switch that emits the requested value and follows [checked]', async () => {
    const f = TestBed.createComponent(SwitchHost);
    await settle(f);
    const el = f.nativeElement as HTMLElement;
    expect(btn(el).getAttribute('aria-checked')).toBe('false');
    expect(btn(el).getAttribute('aria-label')).toBe('Portal');
    btn(el).click();
    await settle(f);
    expect(f.componentInstance.requests).toEqual([true]);
    expect(btn(el).getAttribute('aria-checked')).toBe('true');
  });

  it('stays controlled when the parent refuses the change', async () => {
    const f = TestBed.createComponent(SwitchHost);
    f.componentInstance.accept = false;
    await settle(f);
    const el = f.nativeElement as HTMLElement;
    btn(el).click();
    await settle(f);
    expect(f.componentInstance.requests).toEqual([true]);
    expect(btn(el).getAttribute('aria-checked')).toBe('false');
  });
});

@Component({
  imports: [ButtonComponent, InputDirective],
  changeDetection: ChangeDetectionStrategy.Eager,
  template: `
    <ui-button variant="secondary" [loading]="true">Save</ui-button>
    <input hlmInput id="name" aria-describedby="name-hint" />
  `,
})
class ButtonInputHost {}

describe('ui-button / hlmInput (helm)', () => {
  it('renders a helm button, disabled while loading, and keeps page-supplied input attributes', async () => {
    const f = TestBed.createComponent(ButtonInputHost);
    await settle(f);
    const el = f.nativeElement as HTMLElement;
    const b = el.querySelector('button[data-slot="button"]') as HTMLButtonElement;
    expect(b).not.toBeNull();
    expect(b.disabled).toBe(true);
    expect(b.className).toContain('bg-card');
    const i = el.querySelector('input') as HTMLInputElement;
    expect(i.id).toBe('name');
    expect(i.getAttribute('aria-describedby')).toBe('name-hint');
    expect(i.className).toContain('rounded-lg');
  });
});

@Component({
  imports: [ComboboxComponent],
  changeDetection: ChangeDetectionStrategy.Eager,
  template: `
    <ui-combobox inputId="dept" [options]="options" [value]="text()" (valueChange)="text.set($event)" (picked)="picked.push($event)" />
  `,
})
class ComboHost {
  readonly text = signal('');
  readonly options: ComboboxOption[] = [
    { value: 'Finance', hint: 'Secretariat' },
    { value: 'Health and Family Welfare' },
    { value: 'Highways' },
  ];
  picked: ComboboxOption[] = [];
}

describe('ui-combobox (brain autocomplete)', () => {
  it('filters as you type, keeps free text, and reports list picks separately', async () => {
    const f = TestBed.createComponent(ComboHost);
    await settle(f);
    const input = (f.nativeElement as HTMLElement).querySelector('input') as HTMLInputElement;
    expect(input.getAttribute('role')).toBe('combobox');
    input.value = 'h';
    input.dispatchEvent(new Event('input'));
    await settle(f);
    expect(f.componentInstance.text()).toBe('h');
    const opts = [...document.querySelectorAll<HTMLElement>('[role="option"]')];
    expect(opts.map((o) => o.textContent?.trim())).toEqual(['Health and Family Welfare', 'Highways']);
    input.value = 'high';
    input.dispatchEvent(new Event('input'));
    await settle(f);
    const high = [...document.querySelectorAll<HTMLElement>('[role="option"]')];
    expect(high.length).toBe(1);
    high[0].click();
    await settle(f);
    expect(f.componentInstance.picked.map((o) => o.value)).toEqual(['Highways']);
    expect(f.componentInstance.text()).toBe('Highways');
  });

  it('picks the highlighted option with ArrowDown + Enter (with and without keyCode)', async () => {
    // Real keystrokes carry keyCode (CDK's key manager reads it); scripted /
    // assistive input often sets only `key` — both must pick.
    const codes: Record<string, number> = { ArrowDown: 40, Enter: 13 };
    for (const [typed, withCode] of [['', true], ['h', true], ['', false], ['h', false]] as const) {
      const key = (input: HTMLInputElement, k: string) =>
        input.dispatchEvent(new KeyboardEvent('keydown', { key: k, ...(withCode ? { keyCode: codes[k] } : {}), bubbles: true, cancelable: true }));
      const f = TestBed.createComponent(ComboHost);
      await settle(f);
      const input = (f.nativeElement as HTMLElement).querySelector('input') as HTMLInputElement;
      input.focus();
      input.dispatchEvent(new Event('focus'));
      await settle(f);
      if (typed) {
        input.value = typed;
        input.dispatchEvent(new Event('input'));
        await settle(f);
      }
      key(input, 'ArrowDown');
      await settle(f);
      const active = input.getAttribute('aria-activedescendant');
      expect(active).toBeTruthy();
      key(input, 'ArrowDown');
      await settle(f);
      key(input, 'Enter');
      await settle(f);
      const want = typed ? 'Highways' : 'Health and Family Welfare';
      expect(f.componentInstance.picked.map((o) => o.value)).toEqual([want]);
      expect(f.componentInstance.text()).toBe(want);
      expect(input.value).toBe(want);
      f.destroy();
    }
  });

  it('does not clear the field on Escape while the panel is closed', async () => {
    const f = TestBed.createComponent(ComboHost);
    f.componentInstance.text.set('Typed');
    await settle(f);
    const input = (f.nativeElement as HTMLElement).querySelector('input') as HTMLInputElement;
    input.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
    await settle(f);
    expect(f.componentInstance.text()).toBe('Typed');
    expect(input.value).toBe('Typed');
  });
});

@Component({
  imports: [ConfirmDialogComponent],
  changeDetection: ChangeDetectionStrategy.Eager,
  template: `
    <ui-confirm-dialog [(open)]="open" title="Delete hospital" message="This cannot be undone." tone="danger"
      (confirmed)="log.push('confirmed')" (cancelled)="log.push('cancelled')" />
  `,
})
class ConfirmHost {
  readonly open = signal(false);
  log: string[] = [];
}

describe('ui-confirm-dialog (helm alert-dialog)', () => {
  const dlg = () => document.querySelector<HTMLElement>('[role="alertdialog"]');

  it('confirms, and reports Escape / backdrop / cancel as a cancel', async () => {
    const f = TestBed.createComponent(ConfirmHost);
    const h = f.componentInstance;
    await settle(f);
    expect(dlg()).toBeNull();

    h.open.set(true);
    await settle(f);
    expect(dlg()?.getAttribute('aria-label')).toBe('Delete hospital');
    (document.querySelector('ui-button[data-ui-confirm] button') as HTMLButtonElement).click();
    await settle(f);
    expect(h.open()).toBe(false);
    expect(dlg()).toBeNull();

    for (const dismiss of [
      () => dlg()!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true })),
      () => (document.querySelector('.cdk-overlay-backdrop') as HTMLElement).click(),
      () => (document.querySelector('ui-button:not([data-ui-confirm]) button') as HTMLButtonElement).click(),
    ]) {
      h.open.set(true);
      await settle(f);
      dismiss();
      await settle(f);
      expect(h.open()).toBe(false);
    }
    expect(h.log).toEqual(['confirmed', 'cancelled', 'cancelled', 'cancelled']);
  });
});
