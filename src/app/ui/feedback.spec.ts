import { ChangeDetectionStrategy, Component, PLATFORM_ID } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { afterEach, describe, expect, it } from 'vitest';
import { I18nService } from '../core/i18n/i18n.service';
import { ConfirmService } from './confirm.service';
import { FeedbackOutletComponent } from './feedback-outlet.component';
import { ToastService } from './toast.service';

// jsdom gaps used by brain overlays / sonner.
globalThis.ResizeObserver ??= class {
  observe(): void {}
  unobserve(): void {}
  disconnect(): void {}
} as unknown as typeof ResizeObserver;
window.matchMedia ??= ((q: string) => ({
  matches: false, media: q, onchange: null,
  addListener() {}, removeListener() {}, addEventListener() {}, removeEventListener() {}, dispatchEvent: () => false,
})) as unknown as typeof window.matchMedia;

const settle = async (f: { detectChanges(): void; whenStable(): Promise<unknown> }) => {
  f.detectChanges();
  await f.whenStable();
  await new Promise((r) => setTimeout(r, 0));
  f.detectChanges();
};

afterEach(() => {
  TestBed.resetTestingModule();
  document.querySelectorAll('.cdk-overlay-container').forEach((n) => n.remove());
  try { localStorage.removeItem('nammatn-lang'); } catch {}
});

@Component({
  imports: [FeedbackOutletComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `<ui-feedback-outlet />`,
})
class OutletHost {}

const dlg = () => document.querySelector<HTMLElement>('[role="alertdialog"]');
const confirmBtn = () => document.querySelector('ui-button[data-ui-confirm] button') as HTMLButtonElement;
const cancelBtn = () => document.querySelector('ui-button:not([data-ui-confirm]) button') as HTMLButtonElement;

describe('ConfirmService (helm alert-dialog via ui-feedback-outlet)', () => {
  it('resolves true on confirm and false on cancel / Escape', async () => {
    const f = TestBed.createComponent(OutletHost);
    const svc = TestBed.inject(ConfirmService);
    await settle(f);

    const yes = svc.ask({ title: 'Follow this issue?' });
    await settle(f);
    expect(dlg()?.getAttribute('aria-label')).toBe('Follow this issue?');
    confirmBtn().click();
    await settle(f);
    await expect(yes).resolves.toBe(true);
    expect(dlg()).toBeNull();

    const no = svc.ask({ title: 'Follow this issue?' });
    await settle(f);
    cancelBtn().click();
    await settle(f);
    await expect(no).resolves.toBe(false);

    const esc = svc.ask({ title: 'Follow this issue?' });
    await settle(f);
    dlg()!.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
    await settle(f);
    await expect(esc).resolves.toBe(false);
    expect(svc.current()).toBeNull();
  });

  it('queues requests: the second opens after the first is answered', async () => {
    const f = TestBed.createComponent(OutletHost);
    const svc = TestBed.inject(ConfirmService);
    await settle(f);
    const a = svc.ask({ title: 'First' });
    const b = svc.ask({ title: 'Second' });
    await settle(f);
    expect(dlg()?.getAttribute('aria-label')).toBe('First');
    cancelBtn().click();
    await settle(f);
    expect(dlg()?.getAttribute('aria-label')).toBe('Second');
    confirmBtn().click();
    await settle(f);
    await expect(a).resolves.toBe(false);
    await expect(b).resolves.toBe(true);
  });

  it('uses translated default OK / Cancel labels and a destructive confirm variant', async () => {
    const f = TestBed.createComponent(OutletHost);
    const svc = TestBed.inject(ConfirmService);
    const i18n = TestBed.inject(I18nService);
    await settle(f);

    void svc.ask({ title: 'Delete', destructive: true });
    await settle(f);
    expect(confirmBtn().textContent?.trim()).toBe('OK');
    expect(cancelBtn().textContent?.trim()).toBe('Cancel');
    expect(confirmBtn().className).toContain('bg-destructive');
    cancelBtn().click();
    await settle(f);

    await i18n.loadTamil(); // the main Tamil dictionary is a lazy chunk
    if (i18n.lang() === 'en') i18n.toggle();
    void svc.ask({ title: 'நீக்கவா?' });
    await settle(f);
    expect(confirmBtn().textContent?.trim()).toBe(i18n.t('OK'));
    expect(confirmBtn().textContent?.trim()).not.toBe('OK');
    expect(cancelBtn().textContent?.trim()).toBe(i18n.t('Cancel'));
    expect(confirmBtn().className).not.toContain('bg-destructive');
    cancelBtn().click();
    await settle(f);
  });

  it('resolves false immediately on the server', async () => {
    TestBed.configureTestingModule({ providers: [{ provide: PLATFORM_ID, useValue: 'server' }] });
    const svc = TestBed.inject(ConfirmService);
    await expect(svc.ask({ title: 'x' })).resolves.toBe(false);
    expect(svc.current()).toBeNull();
  });
});

describe('ToastService (sonner via ui-feedback-outlet)', () => {
  it('shows success / error / info toasts with the passed (translated) text and dismisses them', async () => {
    const f = TestBed.createComponent(OutletHost);
    const toast = TestBed.inject(ToastService);
    await settle(f);

    expect(toast.success('Report saved', { description: 'Track it from your profile.' })).not.toBeNull();
    toast.error('Could not save the report');
    toast.info('Link copied');
    await settle(f);
    const text = document.body.textContent ?? '';
    expect(text).toContain('Report saved');
    expect(text).toContain('Track it from your profile.');
    expect(text).toContain('Could not save the report');
    expect(text).toContain('Link copied');
    const types = [...document.querySelectorAll('[data-sonner-toast]')].map((t) => t.getAttribute('data-type'));
    expect(types).toEqual(expect.arrayContaining(['success', 'error', 'info']));

    toast.dismiss();
    await settle(f);
    await new Promise((r) => setTimeout(r, 450)); // sonner's exit animation
    f.detectChanges();
    expect(document.querySelectorAll('[data-sonner-toast]:not([data-removed="true"])').length).toBe(0);
  });

  it('is a no-op on the server', () => {
    TestBed.configureTestingModule({ providers: [{ provide: PLATFORM_ID, useValue: 'server' }] });
    const toast = TestBed.inject(ToastService);
    expect(toast.success('x')).toBeNull();
    expect(toast.error('x')).toBeNull();
    expect(toast.info('x')).toBeNull();
  });
});
