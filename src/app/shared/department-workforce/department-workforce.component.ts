import { ChangeDetectionStrategy, Component, inject, input } from '@angular/core';
import { LucideExternalLink } from '@lucide/angular';
import { PanelComponent } from '../../ui/panel.component';
import { I18nService } from '../../core/i18n/i18n.service';
import { CadrePost, CadreStrengthRow, DepartmentWorkforce } from '../../core/departments/department.models';

const AIS_SERVICES = ['IAS', 'IPS', 'IFS'] as const;

/**
 * Shared "staff strength + key-post eligibility" block (X2/X3), rendered
 * identically wherever a department's DepartmentWorkforce is shown — today
 * that's the public /workforce transparency page and the department detail
 * page. Pure input-driven presentation, no fetching: callers own the
 * DepartmentService.workforce(slug) call and pass the result in.
 *
 * (a) Staff strength: AIS pills (IAS/IPS/IFS, "as mapped from postings"),
 *     per-cadre sanctioned/filled bars, the honest empty state when there's
 *     nothing to show yet, and the optional honesty `note`.
 * (b) Key-post eligibility cards from `keyPosts` — recruitment method,
 *     feeder post, qualifying service, eligibility text and source — shown
 *     only when there are posts to show.
 */
@Component({
  selector: 'app-department-workforce',
  imports: [LucideExternalLink, PanelComponent],
  template: `
    <ui-panel [level]="2" [title]="i18n.t('Staff strength')">
      @if (workforce(); as wf) {
        @if (wf.aisTotal === 0 && !wf.stateCadre?.length) {
          <p class="dwf-muted">{{ i18n.t('Workforce data is being compiled for this department.') }}</p>
        } @else {
          <div class="dwf-ais">
            @for (svc of aisServiceOrder; track svc) {
              <div class="dwf-pill" [class]="svcClass(svc)">
                <span class="dwf-pill-count">{{ wf.ais[svc] }}</span>
                <span class="dwf-pill-label">{{ svc }}</span>
              </div>
            }
            <span class="dwf-total">{{ wf.aisTotal }} {{ i18n.t('AIS officers, total') }}</span>
          </div>
          <p class="dwf-sublabel">{{ i18n.t('as mapped from postings') }}</p>

          @if (wf.stateCadre?.length) {
            <div class="dwf-cadre">
              @for (row of wf.stateCadre ?? []; track row.cadreType + row.service) {
                <div class="dwf-cadre-row">
                  <div class="dwf-cadre-top">
                    <span class="dwf-cadre-service">{{ row.service }}</span>
                    <span class="dwf-cadre-type">{{ cadreTypeLabel(row.cadreType) }}</span>
                    <span class="dwf-cadre-nums">{{ row.filled }} / {{ row.sanctioned }}</span>
                  </div>
                  <div class="bar"><span class="bar-fill" [style.width.%]="cadrePct(row)"></span></div>
                  @if (row.source) {
                    <span class="dwf-cadre-source">{{ i18n.t('Source') }}: {{ row.source }}@if (row.asOf) { &nbsp;·&nbsp; {{ row.asOf }} }</span>
                  }
                </div>
              }
            </div>
          } @else {
            <p class="dwf-muted">{{ i18n.t('State & subordinate cadre strength is not yet available for this department.') }}</p>
          }

          @if (wf.note) {
            <p class="dwf-note">{{ wf.note }}</p>
          }
        }
      } @else {
        <p class="dwf-muted">{{ i18n.t('Workforce data is not available right now.') }}</p>
      }
    </ui-panel>

    @if (workforce()?.keyPosts?.length) {
      <ui-panel [level]="2" [title]="i18n.t('What it takes to hold key posts')">
        <div class="dwf-elig-grid">
          @for (post of workforce()!.keyPosts; track post.id) {
            <article class="dwf-elig-card">
              <div class="dwf-elig-top">
                <span class="dwf-elig-designation">{{ post.designation }}</span>
                <span class="dwf-elig-tag">{{ cadreTypeLabel(post.cadreType) }}@if (post.service) { &nbsp;·&nbsp; {{ post.service }} }</span>
              </div>
              <dl class="dwf-elig-facts">
                @if (post.recruitmentMethod) {
                  <div class="dwf-elig-fact"><dt>{{ i18n.t('Recruitment') }}</dt><dd>{{ recruitmentLabel(post.recruitmentMethod) }}</dd></div>
                }
                @if (post.feederCategory) {
                  <div class="dwf-elig-fact"><dt>{{ i18n.t('Feeder post') }}</dt><dd>{{ post.feederCategory }}</dd></div>
                }
                @if (post.qualifyingService) {
                  <div class="dwf-elig-fact"><dt>{{ i18n.t('Qualifying service') }}</dt><dd>{{ post.qualifyingService }}</dd></div>
                }
                @if (post.eligibility) {
                  <div class="dwf-elig-fact"><dt>{{ i18n.t('Eligibility') }}</dt><dd>{{ post.eligibility }}</dd></div>
                }
              </dl>
              @if (post.source) {
                <div class="dwf-elig-source">
                  <span>{{ i18n.t('Source') }}: {{ post.source }}</span>
                  @if (post.sourceUrl) {
                    <a [href]="post.sourceUrl" target="_blank" rel="noopener noreferrer"><svg lucideExternalLink class="h-3.5 w-3.5"></svg> {{ i18n.t('View source') }}</a>
                  }
                </div>
              }
            </article>
          }
        </div>
      </ui-panel>
    }
  `,
  styles: [
    `
      :host { display: flex; flex-direction: column; gap: var(--ds-space-md); min-width: 0; }
      .dwf-muted { color: var(--text-muted); font-size: 0.88rem; margin: 0; }
      .dwf-note { margin: 0; color: var(--text-muted); font-size: 0.76rem; font-style: italic; }

      .dwf-ais { display: flex; flex-wrap: wrap; align-items: center; gap: 0.6rem; }
      .dwf-pill { display: flex; align-items: baseline; gap: 0.35rem; border-radius: var(--radius-lg); padding: 0.45rem 0.8rem;
        --svc: var(--text-secondary); --svc-soft: var(--surface-muted); --svc-strong: var(--text-secondary);
        background: var(--svc-soft); border: 1px solid color-mix(in srgb, var(--svc) 28%, transparent); }
      .dwf-pill.svc--ias { --svc: var(--brand); --svc-soft: var(--brand-soft); --svc-strong: var(--brand-hover); }
      .dwf-pill.svc--ips { --svc: var(--civic); --svc-soft: var(--civic-soft); --svc-strong: var(--text-civic); }
      .dwf-pill.svc--ifs { --svc: var(--brand-mid); --svc-soft: var(--brand-soft); --svc-strong: var(--brand-hover); }
      .dwf-pill-count { font-size: 1.15rem; font-weight: 800; color: var(--svc-strong); }
      .dwf-pill-label { font-size: 0.72rem; font-weight: 700; letter-spacing: 0.04em; color: var(--svc-strong); }
      .dwf-total { font-size: 0.82rem; color: var(--text-muted); margin-left: 0.25rem; }
      .dwf-sublabel { margin: -0.4rem 0 0; font-size: 0.75rem; color: var(--text-muted); font-style: italic; }

      .dwf-cadre { display: flex; flex-direction: column; gap: 0.75rem; }
      .dwf-cadre-row { display: flex; flex-direction: column; gap: 0.3rem; }
      .dwf-cadre-top { display: flex; align-items: center; gap: 0.5rem; flex-wrap: wrap; }
      .dwf-cadre-service { font-weight: 700; color: var(--text-primary); font-size: 0.9rem; }
      .dwf-cadre-type { font-size: 0.68rem; font-weight: 600; color: var(--text-secondary); background: var(--surface-muted); border-radius: 999px; padding: 0.05rem 0.5rem; }
      .dwf-cadre-nums { margin-left: auto; font-size: 0.85rem; font-weight: 600; color: var(--text-secondary); }
      .dwf-cadre-source { font-size: 0.72rem; color: var(--text-muted); }
      .bar { height: 0.5rem; background: var(--surface-hover); border-radius: 999px; overflow: hidden; }
      .bar-fill { display: block; height: 100%; background: var(--brand); border-radius: 999px; }

      .dwf-elig-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(260px, 1fr)); gap: 0.9rem; }
      .dwf-elig-card { display: flex; flex-direction: column; gap: 0.6rem; background: var(--surface-muted); border: 1px solid var(--border-soft); border-radius: var(--radius-lg); padding: 0.9rem 1rem; }
      .dwf-elig-top { display: flex; flex-direction: column; gap: 0.2rem; }
      .dwf-elig-designation { font-weight: 700; color: var(--text-primary); font-size: 0.92rem; }
      .dwf-elig-tag { font-size: 0.72rem; font-weight: 600; color: var(--text-secondary); }
      .dwf-elig-facts { display: flex; flex-direction: column; gap: 0.4rem; margin: 0; }
      .dwf-elig-fact { display: flex; flex-direction: column; gap: 0.1rem; }
      .dwf-elig-fact dt { font-size: 0.68rem; font-weight: 700; text-transform: uppercase; letter-spacing: 0.04em; color: var(--text-muted); margin: 0; }
      .dwf-elig-fact dd { font-size: 0.82rem; color: var(--text-secondary); margin: 0; line-height: 1.4; }
      .dwf-elig-source { display: flex; align-items: center; justify-content: space-between; gap: 0.5rem; flex-wrap: wrap; font-size: 0.72rem; color: var(--text-muted); border-top: 1px dashed var(--border-soft); padding-top: 0.5rem; }
      .dwf-elig-source a { display: inline-flex; align-items: center; gap: 0.25rem; color: var(--brand); font-weight: 600; text-decoration: none; }
      .dwf-elig-source a:hover { text-decoration: underline; }
    `,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class DepartmentWorkforceComponent {
  readonly i18n = inject(I18nService);

  readonly workforce = input.required<DepartmentWorkforce | null>();

  readonly aisServiceOrder: readonly string[] = AIS_SERVICES;

  svcClass(service: string): string {
    return 'svc--' + service.toLowerCase();
  }

  cadrePct(row: CadreStrengthRow): number {
    return row.sanctioned > 0 ? Math.round((row.filled / row.sanctioned) * 100) : 0;
  }

  cadreTypeLabel(cadreType: string): string {
    switch (cadreType) {
      case 'ais': return this.i18n.t('All-India Service');
      case 'state': return this.i18n.t('State cadre');
      case 'subordinate': return this.i18n.t('Subordinate cadre');
      default: return cadreType;
    }
  }

  recruitmentLabel(method: CadrePost['recruitmentMethod']): string {
    switch (method) {
      case 'direct': return this.i18n.t('Direct recruitment');
      case 'promotion': return this.i18n.t('By promotion');
      case 'both': return this.i18n.t('Direct recruitment & promotion');
      default: return method ?? '';
    }
  }
}
