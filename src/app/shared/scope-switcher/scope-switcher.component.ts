import { Component, ElementRef, OnInit, PLATFORM_ID, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { isPlatformBrowser } from '@angular/common';
import { LucideChevronDown, LucideGlobe, LucideCheck, LucideMapPin } from '@lucide/angular';

import { I18nService } from '../../core/i18n/i18n.service';
import { PlaceContextService } from '../../core/place/place-context.service';
import { PortalDirectoryItem, TenantService } from '../../core/tenant/tenant.service';
import { InputDirective } from '../../ui/input.directive';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmPopoverImports } from '@spartan-ng/helm/popover';

/**
 * Scope switcher — jump between the statewide app and any live constituency
 * portal. Shown in the portal header (and, for signed-in users on the apex, as a
 * "go to my constituency" affordance). Cross-subdomain, so navigation is a
 * full-page load via TenantService's URL helpers (which also handle the local
 * `?portal=` dev override).
 */
@Component({
  selector: 'app-scope-switcher',
  standalone: true,
  imports: [LucideChevronDown, LucideGlobe, LucideCheck, LucideMapPin, InputDirective, HlmButton, HlmPopoverImports],
  // A helm popover (not a dropdown-menu: the panel holds a search field, which
  // a role="menu" may not). CDK overlay: escapes the header's overflow clip,
  // repositions on scroll, closes on Escape / outside click, returns focus.
  template: `
    <hlm-popover [state]="state()" (stateChanged)="onState($event)" align="start" sideOffset="6">
      <button
        hlmBtn variant="outline" size="sm"
        hlmPopoverTrigger
        type="button"
        class="ss__btn"
        [attr.aria-label]="i18n.t('Switch portal') + ': ' + currentLabel()"
      >
        <svg lucideGlobe class="h-4 w-4" aria-hidden="true"></svg>
        <span class="ss__cur">{{ currentLabel() }}</span>
        <svg lucideChevronDown class="h-3.5 w-3.5" aria-hidden="true"></svg>
      </button>

      <hlm-popover-content *hlmPopoverPortal="let ctx" class="ss__menu">
        <nav [attr.aria-label]="i18n.t('Switch portal')">
          <button hlmBtn variant="ghost" size="sm" type="button" class="ss__item" (click)="goStatewide()" [attr.aria-current]="onPortal() ? null : 'page'">
            <svg lucideGlobe class="h-4 w-4" aria-hidden="true"></svg>
            <span>{{ i18n.t('Statewide (all Tamil Nadu)') }}</span>
            @if (!onPortal()) { <svg lucideCheck class="ss__tick" aria-hidden="true"></svg> }
          </button>

          @if (onPortal()) {
            <div class="ss__cur-row" aria-current="page">
              <svg lucideMapPin class="h-4 w-4" aria-hidden="true"></svg>
              <span>{{ currentLabel() }}</span>
              <svg lucideCheck class="ss__tick" aria-hidden="true"></svg>
            </div>
          }

          @if (mine(); as m) {
            <button hlmBtn variant="ghost" size="sm" type="button" class="ss__item ss__item--mine" (click)="go(m.slug)">
              <svg lucideMapPin class="h-4 w-4" aria-hidden="true"></svg>
              <span>{{ i18n.t('My constituency') }}: <b>{{ m.name }}</b></span>
            </button>
          }

          <div class="ss__search">
            <input hlmInput type="search" [value]="query()" (input)="query.set($any($event.target).value)"
              [placeholder]="i18n.t('Find a constituency…')" [attr.aria-label]="i18n.t('Find a constituency')" />
          </div>
          <ul class="ss__list">
            @for (p of filtered(); track p.slug) {
              <li>
                <button hlmBtn variant="ghost" size="sm" type="button" class="ss__item" (click)="go(p.slug)">
                  <span class="ss__name">{{ p.name }}</span>
                  @if (p.district) { <span class="ss__dist">{{ p.district }}</span> }
                </button>
              </li>
            } @empty {
              <li class="ss__empty">{{ portals().length ? i18n.t('No match') : i18n.t('No live constituency portals yet') }}</li>
            }
          </ul>
        </nav>
      </hlm-popover-content>
    </hlm-popover>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [
    `
      :host { display: inline-flex; }
      .ss__btn { gap: var(--ds-space-2xs); border-radius: var(--ds-radius-pill); color: var(--text-primary); }
      .ss__cur { max-width: 12rem; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
      @media (max-width: 640px) { .ss__cur { max-width: 7rem; } }
      .ss__menu {
        width: 18rem; max-width: calc(100vw - 1rem); gap: 0; padding: var(--ds-space-2xs);
        border: 1px solid var(--border-default); border-radius: var(--ds-radius-lg);
        background: var(--surface-raised); box-shadow: var(--shadow-dropdown); color: var(--text-primary);
      }
      /* Rows are helm ghost buttons, laid out full-width and left-aligned. */
      .ss__item { display: flex; justify-content: flex-start; width: 100%; height: auto; gap: var(--ds-space-xs); padding: var(--ds-space-xs); text-align: left; white-space: normal; color: var(--text-primary); font-weight: 400; font-size: var(--ds-text-label); }
      .ss__item--mine { color: var(--text-brand); font-weight: 600; }
      .ss__cur-row { display: flex; align-items: center; gap: var(--ds-space-xs); padding: var(--ds-space-xs); font-size: var(--ds-text-label); font-weight: 600; color: var(--text-secondary); }
      .ss__tick { margin-left: auto; width: 0.9rem; height: 0.9rem; color: var(--text-brand); }
      .ss__search { padding: var(--ds-space-2xs); }
      .ss__search input { width: 100%; }
      .ss__list { list-style: none; margin: 0; padding: 0; max-height: 15rem; overflow-y: auto; }
      .ss__name { font-weight: 500; }
      .ss__dist { margin-left: auto; font-size: var(--ds-text-meta); color: var(--text-muted); }
      .ss__empty { padding: var(--ds-space-xs); font-size: var(--ds-text-label); color: var(--text-secondary); }
    `,
  ],
})
export class ScopeSwitcherComponent implements OnInit {
  readonly i18n = inject(I18nService);
  private readonly tenant = inject(TenantService);
  private readonly place = inject(PlaceContextService);
  private readonly host = inject(ElementRef<HTMLElement>);
  private readonly isBrowser = isPlatformBrowser(inject(PLATFORM_ID));

  readonly state = signal<'open' | 'closed'>('closed');
  readonly query = signal('');
  readonly portals = signal<PortalDirectoryItem[]>([]);

  readonly onPortal = computed(() => !!this.tenant.constituency());
  readonly currentLabel = computed(() => this.tenant.constituency()?.name ?? this.i18n.t('Statewide'));

  /** The signed-in user's home constituency, IF it has a live portal to jump to. */
  readonly mine = computed<PortalDirectoryItem | null>(() => {
    const acNumber = this.place.place()?.acNumber;
    if (!acNumber) return null;
    const found = this.portals().find((p) => p.acNumber === acNumber);
    // Don't offer "my constituency" when it's already the one we're viewing.
    return found && found.acNumber !== this.tenant.constituency()?.acNumber ? found : null;
  });

  readonly filtered = computed(() => {
    const q = this.query().trim().toLowerCase();
    const cur = this.tenant.constituency()?.acNumber;
    const list = this.portals().filter((p) => p.acNumber !== cur);
    if (!q) return list.slice(0, 40);
    return list.filter((p) => p.name.toLowerCase().includes(q) || (p.district ?? '').toLowerCase().includes(q)).slice(0, 40);
  });

  ngOnInit(): void {
    if (!this.isBrowser) return;
    this.tenant.listEnabledPortals().subscribe((list) => this.portals.set(list));
    this.place.ensureLoaded();
  }

  /** A fresh search every time it opens. */
  onState(state: 'open' | 'closed'): void {
    if (state === 'open') this.query.set('');
    this.state.set(state);
  }

  goStatewide(): void {
    this.navigate(this.tenant.statewideUrl());
  }
  go(slug: string): void {
    this.navigate(this.tenant.portalUrl(slug));
  }
  private navigate(url: string): void {
    this.state.set('closed');
    this.host.nativeElement.ownerDocument.defaultView?.location.assign(url);
  }
}
