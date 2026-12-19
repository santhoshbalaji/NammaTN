import { TestBed } from '@angular/core/testing';
import { afterEach, describe, expect, it } from 'vitest';
import { I18nService } from './i18n.service';
import { TA } from './translations';

/** The main Tamil dictionary is a lazy chunk: loaded on boot for Tamil
 *  readers (ready()) and on the EN→TA toggle — never for English. */
describe('I18nService — lazy main Tamil dictionary', () => {
  afterEach(() => TestBed.resetTestingModule());

  it('English needs no dictionary: ready() resolves without loading', async () => {
    const i18n = TestBed.inject(I18nService);
    expect(i18n.lang()).toBe('en');
    await i18n.ready();
    expect(i18n.loading()).toBe(false);
    expect(i18n.t('Cancel')).toBe('Cancel');
  });

  it('EN→TA loads the dictionary first, then switches in one step', async () => {
    const i18n = TestBed.inject(I18nService);
    i18n.toggle();
    // Still English while the chunk loads — never Tamil lang with English text.
    expect(i18n.loading()).toBe(true);
    expect(i18n.lang()).toBe('en');
    await i18n.loadTamil();
    await Promise.resolve();
    expect(i18n.lang()).toBe('ta');
    expect(i18n.loading()).toBe(false);
    expect(i18n.t('Cancel')).toBe(TA['Cancel']);
    expect(i18n.tf('{n} test', { n: 3 })).toBe('3 test');
    i18n.toggle(); // TA→EN is immediate
    expect(i18n.lang()).toBe('en');
    i18n.toggle(); // and back again without another load
    expect(i18n.lang()).toBe('ta');
    i18n.toggle();
  });

  it('a saved Tamil choice is ready (dictionary loaded) before first render', async () => {
    localStorage.setItem('nammatn-lang', 'ta');
    const i18n = TestBed.inject(I18nService);
    expect(i18n.lang()).toBe('ta');
    await i18n.ready();
    expect(i18n.t('Cancel')).toBe(TA['Cancel']);
    i18n.toggle();
  });
});
