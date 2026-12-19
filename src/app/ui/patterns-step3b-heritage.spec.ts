import { ChangeDetectionStrategy, Component, signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { HlmBreadcrumbImports } from '@spartan-ng/helm/breadcrumb';
import { FilterChipsComponent, type FilterChipOption } from './filter-chips.component';
import { ListCardComponent } from './list-card.component';

// Step 3b (heritage + Tamil Nadu map): filter-chip colour swatch, compact
// list-card aside, breadcrumb button step.

@Component({ template: '' })
class Blank {}

@Component({
  imports: [FilterChipsComponent, ListCardComponent, HlmBreadcrumbImports],
  changeDetection: ChangeDetectionStrategy.Eager,
  template: `
    <ui-filter-chips [options]="eras" />
    <ui-list-card id="compact" dense asideCompact title="Brihadisvara Temple" [link]="['/x']">
      <button aside id="locate" type="button" aria-label="Show on map">•</button>
    </ui-list-card>
    <ui-list-card id="plain" title="Plain" />
    <nav hlmBreadcrumb aria-label="Selection path">
      <ol hlmBreadcrumbList>
        <li hlmBreadcrumbItem><button hlmBreadcrumbButton id="crumb" (click)="resets.set(resets() + 1)">Tamil Nadu</button></li>
      </ol>
    </nav>
  `,
})
class Host {
  readonly resets = signal(0);
  readonly eras: FilterChipOption[] = [
    { value: 'all', label: 'All eras' },
    { value: 'chola', label: 'Chola', swatch: 'var(--heritage-era-chola)', count: 14 },
  ];
}

const settle = async (f: { detectChanges(): void; whenStable(): Promise<unknown> }) => {
  f.detectChanges();
  await f.whenStable();
  f.detectChanges();
};

beforeEach(() => TestBed.configureTestingModule({ providers: [provideRouter([{ path: 'x', component: Blank }])] }));
afterEach(() => TestBed.resetTestingModule());

describe('step 3b patterns (heritage · TN map)', () => {
  it('filter chips draw a decorative swatch only for options that set one', async () => {
    const f = TestBed.createComponent(Host);
    await settle(f);
    const chips = (f.nativeElement as HTMLElement).querySelectorAll('.ui-fc-chip');
    expect(chips.length).toBe(2);
    expect(chips[0].querySelector('.ui-fc-swatch')).toBeNull();
    const sw = chips[1].querySelector<HTMLElement>('.ui-fc-swatch')!;
    expect(sw).not.toBeNull();
    expect(sw.getAttribute('aria-hidden')).toBe('true');
    expect(sw.style.background).toContain('--heritage-era-chola');
    // The accessible name stays the label (+ count), not the colour.
    expect(chips[1].textContent?.replace(/\s+/g, '')).toBe('Chola14');
  });

  it('asideCompact marks the card and keeps the aside action clickable', async () => {
    const f = TestBed.createComponent(Host);
    await settle(f);
    const el = f.nativeElement as HTMLElement;
    expect(el.querySelector('#compact .ui-lc')?.classList.contains('ui-lc--aside-compact')).toBe(true);
    expect(el.querySelector('#plain .ui-lc')?.classList.contains('ui-lc--aside-compact')).toBe(false);
    expect(el.querySelector('#compact .ui-lc-aside #locate')).not.toBeNull();
  });

  it('hlmBreadcrumbButton is a type=button step on the breadcrumb-link slot', async () => {
    const f = TestBed.createComponent(Host);
    await settle(f);
    const btn = (f.nativeElement as HTMLElement).querySelector<HTMLButtonElement>('#crumb')!;
    expect(btn.getAttribute('type')).toBe('button');
    expect(btn.getAttribute('data-slot')).toBe('breadcrumb-link');
    expect(btn.className).toContain('hover:text-foreground');
    btn.click();
    expect(f.componentInstance.resets()).toBe(1);
  });
});
