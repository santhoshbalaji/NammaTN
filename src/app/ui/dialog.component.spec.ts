import { ChangeDetectionStrategy, Component, signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { afterEach, describe, expect, it } from 'vitest';
import { DialogComponent } from './dialog.component';

@Component({
  imports: [DialogComponent],
  changeDetection: ChangeDetectionStrategy.Eager,
  template: `
    <button id="opener" (click)="open.set(true)">Open</button>
    <ui-dialog
      [(open)]="open"
      title="Post on X"
      description="From your own account"
      (closed)="closedCount = closedCount + 1"
    >
      <input id="field" />
      <div uiDialogFooter><button id="ok">OK</button></div>
    </ui-dialog>
  `,
})
class HostComponent {
  readonly open = signal(false);
  closedCount = 0;
}

/** The dialog renders in the CDK overlay container (outside the fixture). */
const dialogEl = () => document.querySelector<HTMLElement>('[role="dialog"]');
const settle = async (f: { detectChanges(): void; whenStable(): Promise<unknown> }) => {
  f.detectChanges();
  await f.whenStable();
  await new Promise((r) => setTimeout(r, 0));
  f.detectChanges();
};

describe('ui-dialog (spartan helm dialog)', () => {
  afterEach(() => {
    TestBed.resetTestingModule();
    document.querySelectorAll('.cdk-overlay-container').forEach((n) => n.remove());
  });

  function setup() {
    const f = TestBed.createComponent(HostComponent);
    f.detectChanges();
    return { f, host: f.componentInstance };
  }

  it('renders an accessible, labelled modal only while open', async () => {
    const { f, host } = setup();
    expect(dialogEl()).toBeNull();
    host.open.set(true);
    await settle(f);
    const d = dialogEl()!;
    expect(d).not.toBeNull();
    expect(d.getAttribute('aria-modal')).toBe('true');
    expect(document.getElementById(d.getAttribute('aria-labelledby')!)?.textContent).toBe('Post on X');
    expect(document.getElementById(d.getAttribute('aria-describedby')!)?.textContent).toBe('From your own account');
    expect(d.querySelector('#field')).not.toBeNull();
    expect(d.querySelector('[uiDialogFooter] #ok')).not.toBeNull();
  });

  it('closes on Escape, the close button and a backdrop click', async () => {
    const { f, host } = setup();
    for (const close of [
      () => dialogEl()!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true })),
      () => (document.querySelector('.ui-dlg-close') as HTMLButtonElement).click(),
      () => (document.querySelector('.cdk-overlay-backdrop') as HTMLElement).click(),
    ]) {
      host.open.set(true);
      await settle(f);
      expect(dialogEl()).not.toBeNull();
      close();
      await settle(f);
      expect(host.open()).toBe(false);
      expect(dialogEl()).toBeNull();
    }
    expect(host.closedCount).toBe(3);
  });

  it('ignores clicks inside the panel', async () => {
    const { f, host } = setup();
    host.open.set(true);
    await settle(f);
    (document.querySelector('#field') as HTMLElement).click();
    await settle(f);
    expect(host.open()).toBe(true);
  });
});
