import { ChangeDetectionStrategy, Component, signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { I18nService } from '../core/i18n/i18n.service';
import { DirectoryPageComponent, DirectoryToolbarComponent, ResultCountComponent } from './directory-page.component';
import { DIRECTORY_TA } from './directory/directory.i18n';
import { DisplayCasePipe, displayCase, distinctParts, isShouting, sameText } from './display-text';
import { ListCardComponent } from './list-card.component';

// Consistent directory pages: the display-case helper, the directory layout,
// its toolbar and results count, and the directory-card anatomy on ui-list-card.

describe('displayCase (ALL-CAPS source data, display only)', () => {
  it('title-cases shouting text, keeping initials, codes, acronyms and joining words', () => {
    expect(displayCase('SUPERINTENDENT OF POLICE')).toBe('Superintendent of Police');
    expect(displayCase('M.HARISH')).toBe('M.Harish');
    expect(displayCase('A P MAHABHARATHI')).toBe('A P Mahabharathi');
    expect(displayCase('APC AND PRINCIPAL SECRETARY TO GOVERNMENT')).toBe('APC and Principal Secretary to Government');
    expect(displayCase('SECRETARY-III TO CHIEF MINISTER')).toBe('Secretary-III to Chief Minister');
    expect(displayCase("AGRICULTURE AND FARMER'S WELFARE")).toBe("Agriculture and Farmer's Welfare");
    expect(displayCase('TNPDCL / TANTRANSCO')).toBe('TNPDCL / TANTRANSCO');
    expect(displayCase('AJAY YADAV JR')).toBe('Ajay Yadav Jr');
    expect(displayCase('THE NILGIRIS')).toBe('The Nilgiris');
  });

  it('leaves mixed-case text, short codes and Tamil untouched', () => {
    expect(displayCase('Government of Tamil Nadu Chennai')).toBe('Government of Tamil Nadu Chennai');
    expect(displayCase('N4 PS')).toBe('N4 PS');
    expect(displayCase('HVF')).toBe('HVF');
    expect(displayCase('சென்னை')).toBe('சென்னை');
    expect(displayCase(null)).toBe('');
    expect(isShouting('Chennai')).toBe(false);
    expect(isShouting('CHENNAI')).toBe(true);
  });

  it('distinctParts drops case-insensitive repeats ("Chennai · CHENNAI")', () => {
    expect(distinctParts(['Chennai', 'CHENNAI'])).toEqual(['Chennai']);
    expect(distinctParts(['Pudukkottai', 'Pudukkottai', '', null])).toEqual(['Pudukkottai']);
    expect(distinctParts(['Kamuthi', 'RAMANATHAPURAM'])).toEqual(['Kamuthi', 'Ramanathapuram']);
    expect(sameText(' chennai ', 'CHENNAI')).toBe(true);
    expect(sameText('', '')).toBe(false);
    expect(new DisplayCasePipe().transform('ARIYALUR')).toBe('Ariyalur');
  });
});

@Component({
  imports: [DirectoryPageComponent, DirectoryToolbarComponent, ResultCountComponent, ListCardComponent],
  changeDetection: ChangeDetectionStrategy.Eager,
  template: `
    <ui-directory-page id="page" inHub>
      <ui-directory-toolbar id="tb" class="dp-toolbar" [query]="q()" (queryChange)="changes.push($event); q.set($event)" placeholder="Search stations">
        <select id="sel"></select>
      </ui-directory-toolbar>
      <ui-result-count id="count" class="dp-count" [start]="25" [end]="48" [total]="1602" noun="stations" />
      <ui-result-count id="near" nearest [total]="12" noun="nearest stations" />
      <ul class="dp-grid" data-grid="places">
        <li>
          <ui-list-card id="photo" title="Alandur" link="/assemblies/alandur" chevron photo="/mla-photos/28.jpg" photoAlt="M. Harish" initials="AC 28">
            <ng-container stats><span><strong>12</strong> Reports</span><span><strong>3</strong> Open</span></ng-container>
          </ui-list-card>
        </li>
        <li><ui-list-card id="plain" title="Chennai" initials="CH" /></li>
      </ul>
    </ui-directory-page>
  `,
})
class Host {
  readonly q = signal('');
  readonly changes: string[] = [];
}

const settle = async (f: { detectChanges(): void; whenStable(): Promise<unknown> }) => {
  f.detectChanges();
  await f.whenStable();
  f.detectChanges();
};

beforeEach(() => TestBed.configureTestingModule({ providers: [provideRouter([])] }));
afterEach(() => {
  vi.useRealTimers();
  TestBed.resetTestingModule();
});

describe('directory patterns', () => {
  it('ui-directory-page marks hub tabs and keeps the slot content in order', async () => {
    const f = TestBed.createComponent(Host);
    await settle(f);
    const page = (f.nativeElement as HTMLElement).querySelector('#page')!;
    expect(page.classList.contains('dp-in-hub')).toBe(true);
    expect([...page.children].map((c) => c.id || c.tagName.toLowerCase())).toEqual(['tb', 'count', 'near', 'ul']);
  });

  it('ui-directory-toolbar: search box first, projected selects after; input is debounced, Enter flushes', async () => {
    vi.useFakeTimers();
    const f = TestBed.createComponent(Host);
    f.detectChanges();
    const tb = (f.nativeElement as HTMLElement).querySelector('#tb')!;
    expect(tb.firstElementChild?.getAttribute('role')).toBe('search');
    expect(tb.lastElementChild?.id).toBe('sel');
    const input = tb.querySelector('input')!;
    expect(input.getAttribute('aria-label')).toBe('Search stations');
    input.value = 'adyar';
    input.dispatchEvent(new Event('input'));
    input.value = 'adyar j2';
    input.dispatchEvent(new Event('input'));
    expect(f.componentInstance.changes).toEqual([]);
    vi.advanceTimersByTime(300);
    expect(f.componentInstance.changes).toEqual(['adyar j2']);
    input.value = 'tambaram';
    input.dispatchEvent(new Event('input'));
    input.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter' }));
    expect(f.componentInstance.changes).toEqual(['adyar j2', 'tambaram']);
    vi.advanceTimersByTime(300);
    expect(f.componentInstance.changes).toEqual(['adyar j2', 'tambaram']);
  });

  it('ui-result-count reads "25–48 of 1,602 stations" (and the Tamil order), or "12 nearest stations"', async () => {
    const f = TestBed.createComponent(Host);
    await settle(f);
    const el = f.nativeElement as HTMLElement;
    const text = (sel: string) => el.querySelector(sel)!.textContent!.replace(/\s+/g, ' ').trim();
    expect(text('#count')).toBe('25–48 of 1,602 stations');
    expect(el.querySelectorAll('#count strong').length).toBe(2);
    expect(el.querySelector('#count')!.getAttribute('aria-live')).toBe('polite');
    expect(text('#near')).toBe('12 nearest stations');
    await TestBed.inject(I18nService).loadTamil(); // the main Tamil dictionary is a lazy chunk
    TestBed.inject(I18nService).toggle();
    await settle(f);
    expect(text('#count')).toBe('மொத்தம் 1,602 stations · 25–48');
  });

  it('directory card: photo over an initials fallback, a dotted stats line and a trailing chevron', async () => {
    const f = TestBed.createComponent(Host);
    await settle(f);
    const el = f.nativeElement as HTMLElement;
    const card = el.querySelector('#photo')!;
    const img = card.querySelector('.ui-lc-media img') as HTMLImageElement;
    expect(img.getAttribute('src')).toBe('/mla-photos/28.jpg');
    expect(img.getAttribute('alt')).toBe('M. Harish');
    expect(img.getAttribute('loading')).toBe('lazy');
    expect(card.querySelector('.ui-lc-initials')?.textContent?.trim()).toBe('AC 28');
    expect(card.querySelectorAll('.ui-lc-stats > span').length).toBe(2);
    expect(card.querySelector('.ui-lc-chev')).not.toBeNull();
    // A broken photo is removed so the initials tile shows.
    img.dispatchEvent(new Event('error'));
    expect(card.querySelector('.ui-lc-media img')).toBeNull();
    const plain = el.querySelector('#plain')!;
    expect(plain.querySelector('.ui-lc-media img')).toBeNull();
    expect(plain.querySelector('.ui-lc-initials')?.textContent?.trim()).toBe('CH');
    expect(plain.querySelector('.ui-lc-chev')).toBeNull();
  });

  it('the directory Tamil dictionary is lazy and carries the count template', () => {
    expect(DIRECTORY_TA['{range} of {total} {noun}']).toContain('{range}');
    expect(DIRECTORY_TA['{range} of {total} {noun}']).toContain('{total}');
  });
});
