import { ChangeDetectionStrategy, Component, booleanAttribute, input, output } from '@angular/core';
import { RouterLink } from '@angular/router';
import { HlmCard } from '@spartan-ng/helm/card';

/**
 * `ui-list-card` — the /issues list card on helm card: hairline card at radius
 * ds-lg with shadow ds-xs (hover: shadow ds-md + lift when it links
 * somewhere), optional media rail, badge row with a trailing note (e.g. "2d
 * ago"), title, 2-line description, meta row, optional aside.
 *
 *   <ui-list-card [title]="i.title" [description]="i.desc" [link]="['/issues', i.id]" [trailing]="ago">
 *     <img media [src]="i.photo" alt="" />
 *     <ng-container badges><span hlmBadge variant="pending">{{ i18n.t('Unverified') }}</span></ng-container>
 *     <ng-container meta>
 *       <span><svg lucideMapPin aria-hidden="true"></svg>{{ i.place }}</span>
 *     </ng-container>
 *     <div aside>…</div>
 *   </ui-list-card>
 *
 * With `link`, the title is a real router link stretched over the card (the
 * whole card is clickable, but there is one tab stop and the link text is the
 * accessible name). Interactive content inside `aside` stays clickable above
 * the stretched link. Slots: `[media]`, `[badges]`, `[meta]`, `[aside]`
 * (empty slots collapse). Meta items: any element; inline SVG icons inside
 * them are sized 14px and muted.
 *
 * The card fills its host's height, so cards in a CSS grid row line up.
 * `dense`: compact padding and a body-size title (grids of short cards).
 *
 * `asideCompact`: the aside is a small inline action (an icon button such as
 * "Show on map") — it stays at the right edge, vertically centred, with no
 * divider, at every width instead of dropping under the body.
 *
 * `highlight`: the selected surface + brand hairline — an item that needs
 * attention, e.g. an unread notification (pair it with a "New" badge, so the
 * state is not carried by colour alone).
 *
 * `pressable` (+ `press` output): the same stretched target as `link`, but
 * a button — for cards that select something in place (the revenue map's
 * district / taluk rows) instead of navigating. Pair with `highlight` +
 * `[pressed]` for the selected row.
 *
 * `asideWide`: show the aside only while the card is at least 40rem wide
 * (the /issues verify panel) instead of dropping it under the body.
 *
 * Directory-card anatomy (the directory pages, see `ui-directory-page`):
 * optional media → badge row → title → meta line with icons → stats line →
 * trailing action or chevron.
 *
 *   <ui-list-card [title]="row.name" [link]="['/assemblies', row.slug]" chevron
 *     [photo]="row.mlaPhotoUrl" [photoAlt]="row.mlaName" [initials]="'AC ' + row.acNumber">
 *     <ng-container badges>…</ng-container>
 *     <ng-container meta><span><svg lucideMapPin aria-hidden="true"></svg>{{ row.district }}</span></ng-container>
 *     <ng-container stats><span><strong>12</strong> Reports</span><span><strong>3</strong> Open</span></ng-container>
 *   </ui-list-card>
 *
 * `photo` fills the media rail with an image (lazy, cover); without one,
 * `initials` draws the brand-tint initials tile instead — so person cards
 * keep their shape when a photo is missing. `[stats]` items are joined with
 * a middle dot; put the number in `<strong>`. `chevron` adds a trailing ›
 * on a linked card (use it when the card has no aside action).
 */
@Component({
  selector: 'ui-list-card',
  imports: [HlmCard, RouterLink],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <article hlmCard class="ui-lc" [class.ui-lc--dense]="dense()" [class.ui-lc--link]="!!link() || pressable()" [class.ui-lc--aside-wide]="asideWide()" [class.ui-lc--aside-compact]="asideCompact()" [class.ui-lc--highlight]="highlight()" [class.ui-lc--portrait]="portrait()" [class.ui-lc--stats-grid]="statsGrid()" [class.ui-lc--full-desc]="fullDescription()">
      <div class="ui-lc-media">
        @if (photo()) {
          <img [src]="photo()" [alt]="photoAlt()" loading="lazy" decoding="async" width="76" height="76" (error)="photoFailed($event)" />
        }
        @if (initials()) { <span class="ui-lc-initials" aria-hidden="true">{{ initials() }}</span> }
        <ng-content select="[media]" />
      </div>
      <div class="ui-lc-body">
        <div class="ui-lc-top">
          <div class="ui-lc-badges"><ng-content select="[badges]" /></div>
          @if (trailing()) { <span class="ui-lc-trailing">{{ trailing() }}</span> }
        </div>
        <div class="ui-lc-title" role="heading" [attr.aria-level]="level()">
          @if (link()) {
            <a class="ui-lc-link" [routerLink]="link()" [queryParams]="queryParams()">{{ title() }}</a>
          } @else if (pressable()) {
            <button type="button" class="ui-lc-link ui-lc-press" [attr.aria-pressed]="pressed() ? 'true' : null" (click)="press.emit()">{{ title() }}</button>
          } @else {
            {{ title() }}
          }
        </div>
        @if (subtitle()) { <p class="ui-lc-sub">{{ subtitle() }}</p> }
        @if (description()) { <p class="ui-lc-desc">{{ description() }}</p> }
        <div class="ui-lc-meta"><ng-content select="[meta]" /></div>
        <div class="ui-lc-stats"><ng-content select="[stats]" /></div>
        <ng-content />
      </div>
      <div class="ui-lc-aside"><ng-content select="[aside]" /></div>
      @if (chevron()) {
        <svg class="ui-lc-chev" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="m9 18 6-6-6-6" /></svg>
      }
    </article>
  `,
  styles: [`
    :host { display: block; container-type: inline-size; }
    /* Unlayered: beats the helm card's flex-col / --card-spacing utilities. */
    .ui-lc {
      position: relative; display: flex; flex-direction: row; align-items: flex-start; flex-wrap: wrap;
      gap: 0.85rem; padding: var(--ds-space-md); overflow: visible;
      background: var(--surface-card); border: 1px solid var(--border-default);
      border-radius: var(--ds-radius-lg); box-shadow: var(--ds-shadow-xs);
      font-size: var(--ds-text-body); line-height: 1.5; color: inherit; height: 100%;
      transition: border-color 0.12s, box-shadow 0.12s, transform 0.1s;
    }
    /* dense: compact cards in a tight grid (police office tiles). */
    .ui-lc--dense { padding: var(--ds-space-sm) var(--ds-space-md); }
    .ui-lc--dense .ui-lc-title { font-size: var(--ds-text-body); margin-bottom: 0.1rem; }
    /* highlight: an item that needs attention (an unread notification). */
    .ui-lc--highlight { background: var(--surface-selected); border-color: var(--border-brand); }
    .ui-lc--link:hover { border-color: var(--border-strong); box-shadow: var(--ds-shadow-md); transform: translateY(-1px); }
    .ui-lc--link:has(.ui-lc-link:focus-visible) { border-color: var(--brand); box-shadow: var(--focus-ring); }
    .ui-lc-media:empty, .ui-lc-badges:empty, .ui-lc-meta:empty, .ui-lc-stats:empty, .ui-lc-aside:empty { display: none; }
    .ui-lc-media {
      position: relative; flex: 0 0 auto; width: 4.75rem; align-self: stretch; min-height: 4.75rem;
      border-radius: var(--ds-radius-md); overflow: hidden; background: var(--surface-muted);
      border: 1px solid var(--border-soft);
    }
    .ui-lc-media img, .ui-lc-media ::ng-deep img { position: absolute; inset: 0; width: 100%; height: 100%; object-fit: cover; object-position: top center; z-index: 1; }
    /* Initials tile: under the photo (shows when there is none, or it fails). */
    .ui-lc-initials {
      position: absolute; inset: 0; display: grid; place-items: center; padding: 0.25rem; text-align: center;
      background: var(--brand-soft); color: var(--text-brand); font-size: var(--ds-text-section-title); font-weight: 700; line-height: 1.1;
    }
    .ui-lc--dense .ui-lc-media { width: 3.25rem; min-height: 3.25rem; }
    /* portrait: person cards (Ministers, MLAs). A fixed 4:5 head-and-shoulders
       frame pinned to the top of the card — never stretched to the card's
       height, so tall cards don't turn the photo into a thin cropped strip. */
    .ui-lc--portrait .ui-lc-media { align-self: flex-start; width: 4.5rem; height: 5.625rem; min-height: 0; }
    .ui-lc--portrait .ui-lc-media img { object-position: 50% 18%; }
    .ui-lc--dense .ui-lc-initials { font-size: var(--ds-text-body); }
    .ui-lc-body { flex: 1 1 14rem; min-width: 0; display: flex; flex-direction: column; }
    .ui-lc-top { display: flex; align-items: center; gap: 0.4rem; }
    .ui-lc-top:has(.ui-lc-badges:empty):not(:has(.ui-lc-trailing)) { display: none; }
    .ui-lc-top { margin-bottom: 0.35rem; }
    /* Badges and the trailing note share one wrapping row (the /issues card):
       when badges wrap, the note stays at the end of the last line. */
    .ui-lc-top { flex-wrap: wrap; }
    .ui-lc-badges { display: contents; }
    .ui-lc-trailing { margin-left: auto; padding-left: 0.4rem; font-size: var(--ds-text-tagline); color: var(--text-muted); white-space: nowrap; }
    .ui-lc-title {
      margin: 0 0 0.25rem; font-size: var(--ds-text-card-title); font-weight: var(--ds-text-card-title-weight);
      line-height: var(--ds-text-card-title-leading); color: var(--text-primary);
    }
    .ui-lc-link { color: inherit; text-decoration: none; outline: none; }
    .ui-lc-link::after { content: ''; position: absolute; inset: 0; border-radius: inherit; z-index: 1; }
    .ui-lc-press { appearance: none; background: none; border: 0; padding: 0; margin: 0; font: inherit; text-align: left; cursor: pointer; }
    /* Subtitle: the record's role/position, right under the title. */
    .ui-lc-sub {
      margin: -0.1rem 0 0.35rem; color: var(--text-primary); font-size: var(--ds-text-meta); font-weight: 600; line-height: 1.35;
      display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden;
    }
    .ui-lc-desc {
      margin: 0 0 0.5rem; color: var(--text-secondary); font-size: var(--ds-text-body); line-height: var(--ds-text-body-leading);
      display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden;
    }
    /* fullDescription: the text is the message itself, so it is never clamped. */
    .ui-lc--full-desc .ui-lc-desc { display: block; -webkit-line-clamp: unset; overflow: visible; overflow-wrap: anywhere; }
    .ui-lc-meta {
      display: flex; flex-wrap: wrap; align-items: center; gap: 0.5rem 0.85rem; margin-top: auto;
      font-size: var(--ds-text-meta); color: var(--text-secondary);
    }
    .ui-lc-meta ::ng-deep > * { display: inline-flex; align-items: center; gap: 0.3rem; min-width: 0; }
    .ui-lc-meta ::ng-deep svg { width: 0.875rem; height: 0.875rem; flex-shrink: 0; color: var(--text-muted); }
    /* Stats line: "12 Reports · 3 Open" — numbers bold, items joined by a dot. */
    .ui-lc-stats {
      display: flex; flex-wrap: wrap; align-items: baseline; gap: 0.15rem 0; margin-top: 0.45rem;
      font-size: var(--ds-text-meta); color: var(--text-secondary);
    }
    .ui-lc-meta + .ui-lc-stats { margin-top: 0.4rem; }
    .ui-lc-stats ::ng-deep > * { white-space: nowrap; }
    .ui-lc-stats ::ng-deep > * + *::before { content: '·'; padding: 0 0.45rem; color: var(--text-muted); }
    .ui-lc-stats ::ng-deep strong { color: var(--text-primary); font-weight: 700; }
    /* statsGrid: the stats as equal cells under a rule — number above label —
       so a card's figures line up with its neighbours' instead of wrapping. */
    .ui-lc--stats-grid .ui-lc-stats {
      display: grid; grid-auto-flow: column; grid-auto-columns: minmax(0, auto); justify-content: space-between; gap: 0.5rem 0.75rem;
      margin-top: 0.7rem; padding-top: 0.6rem; border-top: 1px solid var(--border-soft);
    }
    .ui-lc--stats-grid .ui-lc-stats ::ng-deep > * { display: flex; flex-direction: column; white-space: normal; line-height: 1.25; font-size: var(--ds-text-tagline); min-width: 0; overflow-wrap: break-word; }
    .ui-lc--stats-grid .ui-lc-stats ::ng-deep > * + *::before { content: none; }
    .ui-lc--stats-grid .ui-lc-stats ::ng-deep strong { font-size: var(--ds-text-card-title); line-height: 1.2; }
    /* Trailing chevron (a linked card with no aside action). */
    .ui-lc-chev { flex: 0 0 auto; align-self: center; width: 1.1rem; height: 1.1rem; color: var(--text-muted); transition: color 0.12s, transform 0.12s; }
    .ui-lc--link:hover .ui-lc-chev { color: var(--brand); transform: translateX(2px); }
    .ui-lc:has(.ui-lc-chev) { flex-wrap: nowrap; }
    .ui-lc:has(.ui-lc-chev) .ui-lc-body { flex: 1 1 auto; }
    .ui-lc-aside {
      position: relative; z-index: 2; flex: 0 0 auto; width: 10.5rem;
      display: flex; flex-direction: column; align-items: flex-end; gap: 0.3rem; text-align: right;
      padding-left: 0.9rem; border-left: 1px solid var(--border-soft);
    }
    /* Informational aside content clicks through to the stretched card link;
       real controls inside it stay interactive. */
    .ui-lc--link .ui-lc-aside { pointer-events: none; }
    .ui-lc--link .ui-lc-aside ::ng-deep :is(a, button, input, select, textarea, label, [tabindex]) { pointer-events: auto; }
    /* Narrow cards: the aside drops under the body, left-aligned. */
    @container (max-width: 34rem) {
      .ui-lc-aside {
        width: 100%; flex-basis: 100%; align-items: flex-start; text-align: left;
        padding: 0.6rem 0 0; border-left: 0; border-top: 1px solid var(--border-soft);
      }
      .ui-lc-media { width: 3.75rem; min-height: 3.75rem; }
      .ui-lc--portrait .ui-lc-media { width: 3.75rem; height: 4.69rem; min-height: 0; }
    }
    @container (max-width: 39.99rem) { .ui-lc--aside-wide .ui-lc-aside { display: none; } }
    /* asideCompact: a small inline action, never stacked (after the container rule so it wins). */
    .ui-lc--aside-compact { flex-wrap: nowrap; }
    .ui-lc--aside-compact .ui-lc-body { flex: 1 1 auto; }
    .ui-lc--aside-compact .ui-lc-aside { width: auto; flex: 0 0 auto; align-self: center; padding: 0; border: 0; }
  `],
})
export class ListCardComponent {
  readonly title = input.required<string>();
  readonly description = input('');
  /** Show the whole description instead of clamping it to 2 lines. */
  readonly fullDescription = input(false, { transform: booleanAttribute });
  /** Small trailing note in the badge row, e.g. "9h ago" (translated). */
  readonly trailing = input('');
  /** Router link — makes the whole card clickable via a stretched title link. */
  readonly link = input<string | readonly unknown[] | null>(null);
  readonly queryParams = input<Record<string, unknown> | null>(null);
  /** Heading level of the title within the page outline. */
  readonly level = input<2 | 3 | 4>(3);
  /** Compact padding + body-size title (tight grids of short cards). */
  readonly dense = input(false, { transform: booleanAttribute });
  /** Aside is a small inline action: right-aligned, centred, never stacked. */
  readonly asideCompact = input(false, { transform: booleanAttribute });
  /** Aside only on wide (≥40rem) cards; hidden, not stacked, below that. */
  readonly asideWide = input(false, { transform: booleanAttribute });
  readonly highlight = input(false, { transform: booleanAttribute });
  /** Title is a stretched button (emits `press`) instead of a router link. */
  readonly pressable = input(false, { transform: booleanAttribute });
  /** aria-pressed on the pressable title (the selected row). */
  readonly pressed = input(false, { transform: booleanAttribute });
  readonly press = output<void>();
  /** Media photo URL (fills the media rail; lazy). */
  readonly photo = input<string | null | undefined>(null);
  readonly photoAlt = input<string | null | undefined>('');
  /** Initials (or a short code like "AC 28") shown when there is no photo. */
  readonly initials = input<string | null | undefined>('');
  /** Role/position line under the title (2-line clamp). */
  readonly subtitle = input('');
  /** Person card: fixed 4:5 portrait photo frame, top-aligned (never stretched). */
  readonly portrait = input(false, { transform: booleanAttribute });
  /** Stats as an aligned grid of number-over-label cells under a rule. */
  readonly statsGrid = input(false, { transform: booleanAttribute });
  /** Trailing › on a linked card (no aside action). */
  readonly chevron = input(false, { transform: booleanAttribute });

  /** A broken photo URL falls back to the initials tile underneath. */
  protected photoFailed(ev: Event): void {
    (ev.target as HTMLElement | null)?.remove();
  }
}
