import { Component, ChangeDetectionStrategy, input } from '@angular/core';
import { RouterLink, RouterLinkActive } from '@angular/router';
import {
  LucideDynamicIcon,
  LucideLock,
  LucideFileText,
  LucideTriangleAlert,
} from '@lucide/angular';
import { HlmTabsLink, HlmTabsNav } from '@spartan-ng/helm/tabs';
import { BreadcrumbComponent } from '../../ui/detail/breadcrumb.component';
import { injectLayoutI18n } from '../../ui/layout/layout.i18n';
import { ProsePageComponent } from '../../ui/layout/prose-page.component';
import { TocComponent, type TocItem } from '../../ui/layout/toc.component';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';

/**
 * Shared chrome for the legal pages (Privacy, Terms, Disclaimer), on
 * `ui-prose-page`: the header on the full content column, the document in a
 * left-aligned prose column, and a sticky right rail with the legal documents
 * and an "On this page" list of the document's sections (phones: the
 * documents as a tab row and the list as a collapsed block at the top).
 *
 * These documents are deliberately written in English only and presented
 * as a good-faith civic-transparency notice — NammaTN is an independent,
 * non-commercial project run by an individual, not a government service.
 * The layout repeats the universally-true safety banner (independent / not a
 * legal-complaint channel / not emergency services) on every legal page and
 * carries the operator + governing-law footer, so each content page only has
 * to supply its own sections via <ng-content> (each `section` with the `id`
 * its `toc` entry points at).
 */
@Component({
  selector: 'app-legal-layout',
  imports: [
    RouterLink, RouterLinkActive, LucideDynamicIcon, HlmTabsNav, HlmTabsLink,
    ProsePageComponent, PageHeaderComponent, NoticeComponent, PanelComponent, BreadcrumbComponent, TocComponent,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-prose-page class="legal">
      <ui-breadcrumb [items]="[{ label: i18n.t('Home'), link: '/' }, { label: docTitle() }]" />

      <ui-page-header class="pp-head" [title]="docTitle()" [description]="summary()">
        <p meta class="legal-meta">
          <span>Effective {{ effective() }}</span>
          <span aria-hidden="true">·</span>
          <span>Last updated {{ updated() }}</span>
        </p>
      </ui-page-header>

      <!-- Phones / tablets: the documents as a tab row (the rail drops below the text). -->
      <nav hlmTabsNav variant="line" class="legal-tabs" [attr.aria-label]="i18n.t('Legal documents')">
        @for (d of docs; track d.link) {
          <a hlmTabsLink class="legal-tab" [routerLink]="d.link" routerLinkActive #a="routerLinkActive" [active]="a.isActive" ariaCurrentWhenActive="page">
            <svg [lucideIcon]="d.icon" class="h-4 w-4" aria-hidden="true"></svg>
            {{ d.label }}
          </a>
        }
      </nav>

      <div class="pp-body">
        <div class="pp-main">
          @if (toc().length) { <ui-toc class="pp-toc-narrow" collapsible [items]="toc()" /> }

          <ui-notice tone="warn" [icon]="icons.alert">
            <strong>NammaTN is an independent civic platform — not a government website.</strong>
            It is not affiliated with, endorsed by, funded by, or operated by the Government of
            Tamil Nadu, the Government of India, or any department, officer, or public body. It is
            <strong>not</strong> a channel for legal complaints, official grievance redressal, or
            emergencies. In an emergency, contact the authorities directly — dial
            <strong>112</strong> (Police 100 · Ambulance 108 · Fire 101 · Women 1091 · Child 1098).
          </ui-notice>

          <article class="legal-body">
            <ng-content></ng-content>
          </article>

          <footer class="legal-foot">
            <p>
              NammaTN (நம்ம தமிழ்நாடு) is an independent, non-commercial civic-transparency project
              built and maintained by <strong>Santhosh Balaji S</strong> (“we”, “us”, the
              “Maintainer”). These documents are governed by the laws of India; the courts at
              Chennai, Tamil Nadu shall have exclusive jurisdiction.
            </p>
            <p>
              Questions, privacy requests, or content concerns:
              <a href="mailto:contact@santhoshbalaji.cloud">contact&#64;santhoshbalaji.cloud</a>
            </p>
            <p class="legal-foot-note">
              Provided in good faith for transparency. This is not legal advice and does not create
              any professional or contractual relationship beyond the Terms of Use.
            </p>
            <p class="legal-foot-links">
              <a routerLink="/about">About</a>
              <span aria-hidden="true">·</span>
              <a routerLink="/privacy">Privacy</a>
              <span aria-hidden="true">·</span>
              <a routerLink="/terms">Terms</a>
              <span aria-hidden="true">·</span>
              <a routerLink="/disclaimer">Disclaimer</a>
            </p>
          </footer>
        </div>

        <aside class="pp-rail legal-rail">
          <ui-panel class="legal-docs" [level]="2" [title]="i18n.t('Legal documents')">
            <ul class="legal-doc-list">
              @for (d of docs; track d.link) {
                <li>
                  <a class="legal-doc" [routerLink]="d.link" routerLinkActive="is-active" ariaCurrentWhenActive="page">
                    <svg [lucideIcon]="d.icon" class="h-4 w-4" aria-hidden="true"></svg>{{ d.label }}
                  </a>
                </li>
              }
            </ul>
          </ui-panel>
          @if (toc().length) { <ui-toc class="pp-toc" [items]="toc()" /> }
        </aside>
      </div>
    </ui-prose-page>
  `,
  styles: [`
    :host { display: block; }
    .legal { padding-bottom: var(--ds-space-2xl); color: var(--text-primary); }
    .legal-meta { display: flex; flex-wrap: wrap; align-items: center; gap: var(--ds-space-2xs) var(--ds-space-xs); margin: var(--ds-space-xs) 0 0; font-size: var(--ds-text-meta); color: var(--text-muted); }
    .legal-tabs {
      width: 100%; flex-wrap: nowrap; overflow-x: auto; scrollbar-width: none; border-bottom: 1px solid var(--border-default); border-radius: 0;
      gap: 0.4rem; padding-bottom: 0.75rem;
    }
    /* Desktop: the documents live in the rail instead. */
    @media (min-width: 1024px) { .legal-tabs { display: none; } }
    @media (max-width: 1023.98px) { .legal-rail { display: none; } }
    .legal-tab { min-height: 2.75rem; }
    .legal-tabs::-webkit-scrollbar { display: none; }
    .legal-tab {
      flex-shrink: 0; gap: var(--ds-space-xs); padding: var(--ds-space-xs) var(--ds-space-md);
      font-size: 0.85rem; color: var(--text-secondary); transition: var(--transition-colors);
    }
    .legal-tab:hover { color: var(--text-primary); background: var(--surface-hover); }
    .legal-tab::after { bottom: 0; }

    /* The documents are projected content: style their plain HTML here. */
    .legal-body { display: flex; flex-direction: column; gap: var(--ds-space-xl); color: var(--text-secondary); }
    .legal-body ::ng-deep .legal-section { display: flex; flex-direction: column; gap: var(--ds-space-sm); margin-bottom: 1.75rem; }
    .legal-body ::ng-deep h2 {
      margin: 0; font-size: var(--ds-text-section-title); font-weight: var(--ds-text-section-title-weight);
      line-height: var(--ds-text-section-title-leading); letter-spacing: -0.01em; color: var(--text-primary);
    }
    .legal-body ::ng-deep h3 {
      margin: var(--ds-space-xs) 0 0; font-size: var(--ds-text-card-title); font-weight: var(--ds-text-card-title-weight);
      line-height: var(--ds-text-card-title-leading); color: var(--text-primary);
    }
    .legal-body ::ng-deep p,
    .legal-body ::ng-deep li { margin: 0; font-size: var(--ds-text-body); line-height: 1.7; color: var(--text-secondary); }
    .legal-body ::ng-deep strong { color: var(--text-primary); }
    .legal-body ::ng-deep ul { margin: 0; padding-left: 1.25rem; display: flex; flex-direction: column; gap: var(--ds-space-2xs); list-style: disc; }
    .legal-body ::ng-deep li::marker { color: var(--civic); }
    .legal-body ::ng-deep a, .legal-foot a { color: var(--text-brand); font-weight: 600; text-decoration: underline; text-underline-offset: 2px; }
    /* Callouts are ui-notice; their copy is a <p> at body size. */
    .legal-body ::ng-deep .legal-callout {
      margin: 0 0 0.8rem; padding: 0.8rem 1rem; background: var(--surface-muted);
      border-left: 3px solid var(--brand); border-radius: var(--radius-md);
    }
    .legal-body ::ng-deep .legal-callout p { font-size: var(--ds-text-body); color: inherit; }

    /* Rail: the three documents, the current one marked. */
    .legal-doc-list { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: 2px; }
    .legal-doc {
      display: flex; align-items: center; gap: var(--ds-space-xs); padding: 0.45rem var(--ds-space-xs);
      border-radius: var(--ds-radius-sm); font-size: var(--ds-text-label); font-weight: 600; color: var(--text-secondary);
      text-decoration: none; transition: var(--transition-colors);
    }
    .legal-doc svg { flex: none; color: var(--text-muted); }
    .legal-doc:hover { color: var(--text-primary); background: var(--surface-hover); }
    .legal-doc:focus-visible { outline: none; box-shadow: var(--focus-ring); }
    .legal-doc.is-active { color: var(--text-brand); background: var(--brand-soft); }
    .legal-doc.is-active svg { color: inherit; }

    .legal-foot {
      display: flex; flex-direction: column; gap: var(--ds-space-xs); margin-top: 2.5rem; padding-top: var(--ds-space-md);
      border-top: 1px solid var(--border-default);
    }
    .legal-foot p { margin: 0; font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); color: var(--text-secondary); }
    .legal-foot strong { color: var(--text-primary); }
    .legal-foot-note { font-style: italic; color: var(--text-muted); }
    .legal-foot-links { display: flex; flex-wrap: wrap; align-items: center; gap: var(--ds-space-2xs) var(--ds-space-xs); }
  `],
})
export class LegalLayoutComponent {
  readonly docTitle = input('');
  readonly summary = input('');
  readonly effective = input('8 June 2026');
  readonly updated = input('8 June 2026');

  /** The document's sections for "On this page". */
  readonly toc = input<readonly TocItem[]>([]);

  protected readonly i18n = injectLayoutI18n();
  readonly icons = { alert: LucideTriangleAlert };
  /** The legal documents are English-only by design (labels stay English). */
  readonly docs = [
    { link: '/privacy', label: 'Privacy Policy', icon: LucideLock },
    { link: '/terms', label: 'Terms of Use', icon: LucideFileText },
    { link: '/disclaimer', label: 'Disclaimer', icon: LucideTriangleAlert },
  ];
}
