import { ChangeDetectionStrategy, Component, DestroyRef, OnInit, computed, effect, inject, signal, untracked } from '@angular/core';
import { takeUntilDestroyed, toSignal } from '@angular/core/rxjs-interop';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { LucideArrowUpRight, LucideCheck, LucideCircleHelp, LucideMessageCircle, LucideX } from '@lucide/angular';
import { HlmButton } from '@spartan-ng/helm/button';
import { map } from 'rxjs';
import { fit, match } from '../../core/benefits/benefit-match';
import type { BenefitBook } from '../../core/benefits/benefits.models';
import { BenefitsService } from '../../core/benefits/benefits.service';
import { MetaService } from '../../core/meta/meta.service';
import { benefitsMeta } from '../../core/meta/page-meta';
import { localText } from '../../shared/area/dam-text';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { SourceNoteComponent } from '../../ui/dashboard/source-note.component';
import { EmptyStateComponent } from '../../ui/empty-state.component';
import { ListCardComponent } from '../../ui/list-card.component';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PageComponent } from '../../ui/page.component';
import { PanelComponent } from '../../ui/panel.component';
import { whatsappUrl } from '../visit/visit-format';
import { injectBenefitsI18n } from './benefits.i18n';

/** `/benefits/:slug` — one scheme: what it gives, who can get it, the papers, the steps, where to apply and the official source. */
@Component({
  selector: 'app-benefit',
  imports: [
    RouterLink, HlmButton, AsyncComponent, SourceNoteComponent, EmptyStateComponent, ListCardComponent, NoticeComponent, PageHeaderComponent, PageComponent, PanelComponent,
    LucideArrowUpRight, LucideCheck, LucideCircleHelp, LucideMessageCircle, LucideX,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-page width="narrow">
      <ui-async [state]="state()" skeleton="cards" [skeletonRows]="4" [errorText]="i18n.t('The schemes could not be loaded. Please try again in a few minutes.')" (retry)="load()">
        @if (scheme(); as s) {
          <ui-page-header [eyebrow]="kind()" [title]="text(s.name)" [description]="text(s.get)">
            <div actions class="row">
              @if (s.apply; as a) { <a hlmBtn [href]="a.url" target="_blank" rel="noopener">{{ text(a.label) }}<svg lucideArrowUpRight class="h-4 w-4" aria-hidden="true"></svg><span class="sr-only"> ({{ i18n.t('opens in a new tab') }})</span></a> }
              <a hlmBtn variant="outline" [href]="share()" target="_blank" rel="noopener"><svg lucideMessageCircle class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Send on WhatsApp') }}</a>
            </div>
          </ui-page-header>

          <div class="stack">
            @if (s.more?.length) {
              <ui-panel [level]="2" [title]="i18n.t('What you get')">
                <ul class="list">@for (m of s.more; track $index) { <li>{{ text(m) }}</li> }</ul>
              </ui-panel>
            }

            <ui-panel [level]="2" [title]="i18n.t('Who can get it')">
              @if (benefits.answered()) {
                <p class="verdict" role="status">{{ verdictText() }}</p>
              }
              @if (rules().length || s.also?.length || s.unclear) {
                <ul class="rules">
                  @for (r of rules(); track $index) {
                    <li [attr.data-fit]="r.fit">
                      @switch (r.fit) {
                        @case ('yes') { <svg lucideCheck aria-hidden="true"></svg> }
                        @case ('no') { <svg lucideX aria-hidden="true"></svg> }
                        @case ('unsure') { <svg lucideCircleHelp aria-hidden="true"></svg> }
                        @default { <span class="dot" aria-hidden="true"></span> }
                      }
                      <span>@if (r.said) { <span class="sr-only">{{ r.said }}: </span> }{{ text(r.text) }}</span>
                    </li>
                  }
                  @for (x of s.also; track $index) { <li><span class="dot" aria-hidden="true"></span><span>{{ text(x) }}</span></li> }
                  @if (s.unclear; as u) { <li data-fit="unsure"><svg lucideCircleHelp aria-hidden="true"></svg><span><span class="sr-only">{{ i18n.t('To check') }}: </span>{{ text(u) }}</span></li> }
                </ul>
              }
              @if (!benefits.answered()) {
                <div class="row"><a hlmBtn variant="outline" size="sm" routerLink="/benefits">{{ i18n.t('Can I get this?') }} {{ i18n.t('Answer the questions') }}</a></div>
              }
            </ui-panel>

            @if (s.docs?.length) {
              <ui-panel [level]="2" [title]="i18n.t('Papers')" [description]="s.docsListed ? i18n.t('The office asks for these.') : i18n.t('The official page gives no list. Offices usually ask for these; check before you go.')">
                <ul class="list">@for (d of s.docs; track $index) { <li>{{ text(d) }}</li> }</ul>
                <p class="small">{{ i18n.t('Income, community, widow and other certificates are issued through e-Sevai.') }}</p>
              </ui-panel>
            }

            <ui-panel [level]="2" [title]="i18n.t('How to apply')">
              <ol class="list steps">@for (x of s.steps; track $index) { <li>{{ text(x) }}</li> }</ol>
              <p class="where"><strong>{{ i18n.t('Where to ask') }}:</strong> {{ text(s.office) }}</p>
            </ui-panel>

            <ui-notice tone="warn" [title]="i18n.t('Never pay anyone to get a benefit')">
              {{ i18n.t('Apply only at the office or website named here. If someone asks for a bribe, complain to the Directorate of Vigilance and Anti-Corruption: 1064.') }}
            </ui-notice>
            <ui-source-note [asOf]="book()!.checked" [asOfLabel]="i18n.t('Rules checked')" [sources]="sources()"
              [coverage]="i18n.t('We compare the rules with these pages. NammaTN is not a government office; the office that gives the help decides.')">
              <p class="small">{{ i18n.t('Is something missing or wrong?') }} <a routerLink="/feedback">{{ i18n.t('Tell us') }}</a></p>
            </ui-source-note>

            @if (others().length) {
              <ui-panel plain [level]="2" [title]="i18n.t('Other help of this kind')">
                <ul class="others">
                  @for (o of others(); track o.slug) { <li><ui-list-card dense chevron [title]="text(o.name)" [description]="text(o.get)" [link]="['/benefits', o.slug]" /></li> }
                </ul>
                <div class="row"><a hlmBtn variant="outline" size="sm" routerLink="/benefits">{{ i18n.t('See all schemes') }}</a></div>
              </ui-panel>
            }
          </div>
        } @else {
          <ui-empty-state [message]="i18n.t('We have no scheme at this address.')"><a actions hlmBtn variant="outline" routerLink="/benefits">{{ i18n.t('See all schemes') }}</a></ui-empty-state>
        }
      </ui-async>
    </ui-page>
  `,
  styles: [`
    :host { display: block; }
    .row { display: flex; flex-wrap: wrap; gap: var(--ds-space-xs); }
    .stack { display: grid; gap: var(--ds-space-md); margin-top: var(--ds-space-md); }
    .list { margin: 0; padding-left: 1.2rem; display: grid; gap: var(--ds-space-xs); list-style: disc; overflow-wrap: anywhere; }
    .steps { list-style: decimal; }
    .verdict { margin: 0; font-weight: 600; }
    .rules { list-style: none; margin: 0; padding: 0; display: grid; gap: var(--ds-space-xs); }
    .rules li { display: flex; align-items: flex-start; gap: var(--ds-space-xs); }
    .rules li > svg, .dot { flex: none; width: 1.1rem; height: 1.1rem; margin-top: 0.15rem; color: var(--text-muted); }
    .rules [data-fit='yes'] > svg { color: var(--status-resolved-fg); }
    .rules [data-fit='no'] > svg { color: var(--status-critical-fg); }
    .rules [data-fit='unsure'] > svg { color: var(--status-pending-fg); }
    .dot { display: grid; place-items: center; }
    .dot::before { content: ''; width: 0.35rem; height: 0.35rem; border-radius: var(--ds-radius-pill); background: currentColor; }
    .small { margin: 0; font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .small a { color: var(--text-brand); font-weight: 600; }
    .where { margin: 0; }
    .others { list-style: none; margin: 0; padding: 0; display: grid; gap: var(--ds-space-sm); grid-template-columns: repeat(auto-fill, minmax(min(100%, 22rem), 1fr)); }
    .others li { display: flex; min-width: 0; }
    .others li > * { flex: 1; min-width: 0; }
  `],
})
export class BenefitComponent implements OnInit {
  readonly benefits = inject(BenefitsService);
  private readonly meta = inject(MetaService);
  private readonly destroyRef = inject(DestroyRef);
  readonly i18n = injectBenefitsI18n();
  readonly text = (t: { en: string; ta: string }) => localText(t, this.i18n);

  readonly state = signal<AsyncState>('loading');
  readonly book = signal<BenefitBook | null>(null);
  private readonly slug = toSignal(inject(ActivatedRoute).paramMap.pipe(map((p) => p.get('slug') ?? '')), { initialValue: '' });
  readonly scheme = computed(() => this.book()?.schemes.find((s) => s.slug === this.slug()) ?? null);
  readonly kind = computed(() => { const k = this.book()?.kinds.find((x) => x.key === this.scheme()?.kind); return k ? this.text(k.name) : ''; });
  readonly sources = computed(() => (this.scheme()?.sources ?? []).map((s) => ({ label: this.text(s.label), href: s.url })));
  readonly others = computed(() => {
    const s = this.scheme();
    return s ? this.book()!.schemes.filter((x) => x.kind === s.kind && x.slug !== s.slug).slice(0, 4) : [];
  });

  readonly rules = computed(() => {
    const questions = this.book()?.questions ?? [];
    const said = { yes: this.i18n.t('Fits'), no: this.i18n.t('Does not fit'), unsure: this.i18n.t('To check') };
    return (this.scheme()?.needs ?? []).map((n) => {
      const f = this.benefits.answered() ? fit(n, this.benefits.answers(), questions) : null;
      return { text: n.text, fit: f, said: f ? said[f] : '' };
    });
  });
  readonly verdictText = computed(() => {
    const s = this.scheme();
    if (!s) return '';
    const v = match(s, this.benefits.answers(), this.book()!.questions).verdict;
    return this.i18n.t(v === 'may' ? 'By your answers, you may qualify.' : v === 'check' ? 'By your answers, some rules need checking.' : 'By your answers, this does not fit you.');
  });
  readonly share = computed(() => {
    const s = this.scheme();
    return s ? whatsappUrl([this.text(s.name), this.text(s.get)], `/benefits/${s.slug}`, this.i18n.lang()) : '';
  });

  constructor() {
    effect(() => {
      const s = this.scheme();
      if (!this.book()) return;
      const m = s ? benefitsMeta({ slug: s.slug, name: this.text(s.name), get: this.text(s.get) }, this.i18n) : null;
      untracked(() => (m ? this.meta.set(m) : this.meta.noindex()));
    });
  }

  ngOnInit(): void {
    this.load();
  }

  load(): void {
    this.state.set('loading');
    this.benefits.book().pipe(takeUntilDestroyed(this.destroyRef)).subscribe({
      next: (b) => { this.book.set(b); this.state.set('ready'); },
      error: () => this.state.set('error'),
    });
  }
}
