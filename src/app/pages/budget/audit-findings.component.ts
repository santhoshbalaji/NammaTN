import { ChangeDetectionStrategy, Component, computed, input, signal } from '@angular/core';
import { LucideExternalLink } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import type { AuditFinding } from '../../core/api/generated/models';
import { SourceNoteComponent, type SourceLink } from '../../ui/dashboard/source-note.component';
import { injectDashboardI18n } from '../../ui/dashboard/dashboard.i18n';
import { displayCase } from '../../ui/display-text';
import { FilterChipsComponent, type FilterChipOption } from '../../ui/filter-chips.component';
import { ListCardComponent } from '../../ui/list-card.component';
import { pageSlice } from '../../ui/list-query';
import { PagerComponent } from '../../ui/pager.component';
import { PanelComponent } from '../../ui/panel.component';

/** "1/2025" → { no: '1', year: '2025' }. */
export function reportNumberParts(n: string): { no: string; year: string } {
  const [no = '', year = ''] = n.split('/');
  return { no, year };
}

/** The distinct reports behind a list of findings, newest first, as source links. */
export function findingSources(findings: readonly AuditFinding[], label: (no: string, year: string) => string): SourceLink[] {
  const seen = new Map<string, SourceLink>();
  for (const f of findings) {
    if (seen.has(f.reportId)) continue;
    const { no, year } = reportNumberParts(f.reportNumber);
    seen.set(f.reportId, { label: label(no, year), href: f.pageUrl.replace(/#page=\d+$/, '') });
  }
  return [...seen.values()];
}

/** The kinds of CAG text, in the order their chips are shown. */
export const FINDING_KINDS = ['paragraph', 'recommendation', 'conclusion', 'overview'] as const;

/** Findings of one kind, or all of them. */
export function filterByKind(findings: readonly AuditFinding[], kind: string): readonly AuditFinding[] {
  return kind === 'all' ? findings : findings.filter((f) => f.kind === kind);
}

/** The kinds that have items, with counts (a kind with none gets no chip). */
export function kindCounts(findings: readonly AuditFinding[]): { kind: string; count: number }[] {
  return FINDING_KINDS.map((kind) => ({ kind, count: findings.filter((f) => f.kind === kind).length })).filter((k) => k.count > 0);
}

/**
 * What CAG's audits found in a department, verbatim: compliance audit
 * paragraphs (with the summary CAG prints at their head), CAG's
 * recommendations, the conclusions that close a performance audit's chapters
 * and the Overview findings of revenue and IT audit reports, each with a link to its page
 * in the report (an Overview finding also links the paragraph it summarises).
 * A chip row filters by kind. Newest report first, five per page. A
 * recommendation is labelled "CAG recommended": the reports do not say
 * whether the Government accepted it. Renders nothing when there are none.
 *
 * Usage: `<app-audit-findings [findings]="page.auditFindings" />`
 */
@Component({
  selector: 'app-audit-findings',
  standalone: true,
  imports: [LucideExternalLink, HlmBadge, FilterChipsComponent, ListCardComponent, PagerComponent, PanelComponent, SourceNoteComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  styles: [`
    :host { display: block; min-width: 0; }
    .af-list { display: flex; flex-direction: column; gap: var(--ds-space-xs); margin: 0; padding: 0; list-style: none; }
    .af-quote { margin: var(--ds-space-2xs) 0 0; padding: var(--ds-space-2xs) 0 var(--ds-space-2xs) var(--ds-space-sm);
      border-left: 3px solid var(--border-default); color: var(--text-primary); font-size: var(--ds-text-body); line-height: 1.55; }
    .af-quote p { margin: 0; }
    .af-link { display: inline-flex; align-items: center; gap: var(--ds-space-2xs); color: var(--text-brand); font-weight: 600; text-decoration: none; }
    .af-link:hover { text-decoration: underline; }
    .af-link svg { width: 0.8rem; height: 0.8rem; flex-shrink: 0; }
  `],
  template: `
    @if (findings().length) {
      <ui-panel [level]="2" [title]="i18n.t('What CAG audits found')" [count]="shown().length"
        [description]="i18n.t('What the CAG’s audit reports say about this department, as printed: audit paragraphs with the CAG’s summary, the CAG’s recommendations, conclusions of performance audits and findings from the Overview of revenue and IT audit reports. Newest report first.')">
        @if (chips().length > 2) {
          <ui-filter-chips class="af-chips" [options]="chips()" [value]="kind()" controlled
            [ariaLabel]="i18n.t('Kind of CAG text')" (picked)="setKind($event)" />
        }
        <ul class="af-list">
          @for (f of slice().items; track $index) {
            <li>
              <ui-list-card dense [title]="cardTitle(f)" [level]="3">
                <ng-container badges>
                  <span hlmBadge variant="outline">{{ reportLabel(f.reportNumber) }}</span>
                  <span hlmBadge variant="secondary">{{ kindLabel(f.kind) }}</span>
                </ng-container>
                <ng-container meta>
                  @if (f.kind === 'paragraph') {
                    <span>{{ department(f.department) }}</span>
                    <span>{{ i18n.tf('Paragraph {para}', { para: f.para }) }}</span>
                  } @else {
                    @if (f.title && f.chapter) { <span lang="en">{{ department(f.chapter) }}</span> }
                    @if (f.section) { <span lang="en">{{ f.section }}</span> }
                  }
                  <span>{{ i18n.tf('Tabled {date}', { date: day(f.tabledDate) }) }}</span>
                  @if (f.scanned) { <span>{{ i18n.t('Scanned report, read by OCR') }}</span> }
                  <a class="af-link" [href]="f.pageUrl" target="_blank" rel="noopener noreferrer">{{ pageLinkLabel(f) }}
                    <svg lucideExternalLink aria-hidden="true"></svg></a>
                  @if (f.refPageUrl) {
                    <a class="af-link" [href]="f.refPageUrl" target="_blank" rel="noopener noreferrer">{{ i18n.tf('Paragraph {para}, PDF page {n}', { para: f.refParas.join(', '), n: refPage(f) }) }}
                      <svg lucideExternalLink aria-hidden="true"></svg></a>
                  }
                </ng-container>
                <blockquote class="af-quote" [attr.cite]="f.pageUrl" [attr.lang]="'en'"><p>{{ f.summary }}</p></blockquote>
              </ui-list-card>
            </li>
          }
        </ul>
        @if (slice().pageCount > 1) {
          <ui-pager [page]="slice().page" [hasMore]="slice().page < slice().pageCount" [lastPage]="slice().pageCount"
            [pageSize]="size()" [pageSizes]="[5, 10, 25]" [sizeLabel]="i18n.t('Findings per page')"
            (first)="page.set(1)" (prev)="page.set(slice().page - 1)" (next)="page.set(slice().page + 1)"
            (last)="page.set(slice().pageCount)" (pageSizeChange)="size.set($event); page.set(1)" />
        }
        <ui-source-note foot compact [sources]="sources()"
          [coverage]="i18n.t('Read from the reports tabled since 2020: audit paragraphs, the CAG’s recommendations, performance audit conclusions, revenue and IT audit report Overview findings and State Finances recommendations, as printed, in English; the rupee sign is restored where the PDF’s font drops it. Executive summaries are not reproduced. Scanned reports were read by OCR and each summary checked against the page image. A recommendation is what the CAG recommended; the reports do not say whether the Government accepted it.')" />
      </ui-panel>
    }
  `,
})
export class AuditFindingsComponent {
  readonly i18n = injectDashboardI18n();
  readonly findings = input<readonly AuditFinding[]>([]);
  readonly page = signal(1);
  readonly size = signal(5);
  readonly kind = signal('all');
  readonly shown = computed(() => filterByKind(this.findings(), this.kind()));
  readonly slice = computed(() => pageSlice(this.shown(), this.page(), this.size()));
  readonly chips = computed<FilterChipOption[]>(() => {
    const counts = kindCounts(this.findings());
    return [{ value: 'all', label: this.i18n.t('All'), count: this.findings().length },
      ...counts.map((k) => ({ value: k.kind, label: this.kindChipLabel(k.kind), count: k.count }))];
  });
  readonly sources = computed(() => findingSources(this.findings(), (no, year) => this.reportLabelParts(no, year)));

  reportLabel(n: string): string {
    const { no, year } = reportNumberParts(n);
    return this.reportLabelParts(no, year);
  }

  private reportLabelParts(no: string, year: string): string {
    return this.i18n.tf('CAG Report {no} of {year}', { no, year });
  }

  department(d: string): string { return displayCase(d); }

  setKind(k: string): void {
    this.kind.set(k);
    this.page.set(1);
  }

  /** Heading of a card: the printed title, else the chapter (or section) it sits in. */
  cardTitle(f: AuditFinding): string {
    return f.title || displayCase(f.chapter) || f.section;
  }

  /** Badge on a card. A recommendation implies no status. */
  kindLabel(kind: string): string {
    switch (kind) {
      case 'recommendation': return this.i18n.t('CAG recommended');
      case 'conclusion': return this.i18n.t('CAG’s conclusion');
      case 'overview': return this.i18n.t('Overview finding');
      default: return this.i18n.t('Audit paragraph');
    }
  }

  private kindChipLabel(kind: string): string {
    switch (kind) {
      case 'recommendation': return this.i18n.t('Recommendations');
      case 'conclusion': return this.i18n.t('Conclusions');
      case 'overview': return this.i18n.t('Overview findings');
      default: return this.i18n.t('Audit paragraphs');
    }
  }

  pageLinkLabel(f: AuditFinding): string {
    return f.kind === 'overview'
      ? this.i18n.tf('Overview, PDF page {n}', { n: f.pdfPage })
      : this.i18n.tf('PDF page {n}', { n: f.pdfPage });
  }

  refPage(f: AuditFinding): string {
    return /#page=(\d+)$/.exec(f.refPageUrl)?.[1] ?? '';
  }

  day(iso: string): string {
    if (!iso) return '';
    return new Intl.DateTimeFormat(this.i18n.lang() === 'ta' ? 'ta-IN' : 'en-IN', { day: 'numeric', month: 'short', year: 'numeric', timeZone: 'UTC' })
      .format(new Date(`${iso}T00:00:00Z`));
  }
}
