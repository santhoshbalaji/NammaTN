import { Component } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { describe, expect, it } from 'vitest';
import { I18nService } from '../../core/i18n/i18n.service';
import { TA } from '../../core/i18n/translations';
import { AdminNavComponent } from './admin-nav.component';
import { ADMIN_TA, injectAdminI18n } from './admin.i18n';

@Component({ template: `{{ i18n.t('Make this user an admin?') }}` })
class AdminProbe { readonly i18n = injectAdminI18n(); }

describe('Step 4b — admin console', () => {
  it('registers the lazy admin dictionary without touching the main one', async () => {
    TestBed.configureTestingModule({ providers: [provideRouter([])] });
    const i18n = TestBed.inject(I18nService);
    await i18n.loadTamil();
    if (i18n.lang() === 'en') i18n.toggle();
    expect(TA['Make this user an admin?']).toBeUndefined();
    const f = TestBed.createComponent(AdminProbe);
    f.detectChanges();
    expect(f.nativeElement.textContent).toBe(ADMIN_TA['Make this user an admin?']);
    i18n.toggle();
  });

  it('the main dictionary wins over a feature dictionary on overlap', async () => {
    TestBed.configureTestingModule({ providers: [provideRouter([])] });
    const i18n = TestBed.inject(I18nService);
    await i18n.loadTamil();
    if (i18n.lang() === 'en') i18n.toggle();
    i18n.extend({ Cancel: 'override' });
    expect(i18n.t('Cancel')).toBe(TA['Cancel']);
    i18n.toggle();
  });

  it('admin nav: real links, one aria-current, console tabs carry ?tab=', () => {
    TestBed.configureTestingModule({ imports: [AdminNavComponent], providers: [provideRouter([])] });
    const f = TestBed.createComponent(AdminNavComponent);
    f.componentRef.setInput('active', 'police');
    f.detectChanges();
    const links = [...(f.nativeElement as HTMLElement).querySelectorAll('a')];
    expect(links.length).toBe(20);
    const current = links.filter((a) => a.getAttribute('aria-current') === 'page');
    expect(current).toHaveLength(1);
    expect(current[0].getAttribute('href')).toBe('/admin?tab=police');
    expect(links[0].getAttribute('href')).toBe('/admin');
  });
});
