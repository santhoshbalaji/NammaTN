import { ChangeDetectionStrategy, Component, computed, inject, signal } from '@angular/core';
import { takeUntilDestroyed, toObservable, toSignal } from '@angular/core/rxjs-interop';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import { LucideCalendar, LucideExternalLink, LucideMapPin, LucideUser } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { catchError, map, of, switchMap } from 'rxjs';
import { MetaService } from '../../core/meta/meta.service';
import { petitionJsonLd, petitionMeta } from '../../core/meta/page-meta';
import { Petition, PetitionService } from '../../core/petitions/petition.service';
import { PetitionXDialogComponent } from '../../shared/petitions/petition-x-dialog.component';
import { ShareButtonComponent } from '../../shared/engagement/share-button.component';
import { ReportContentButtonComponent } from '../../shared/moderation/report-content-button.component';
import { AsyncComponent, type AsyncState } from '../../ui/async.component';
import { BreadcrumbComponent, type Crumb } from '../../ui/detail/breadcrumb.component';
import { DetailPageComponent } from '../../ui/detail/detail-page.component';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';
import { SkeletonComponent } from '../../ui/skeleton.component';
import { ToastService } from '../../ui/toast.service';
import { PetitionContextComponent } from './petition-context.component';
import { PetitionIndependenceComponent } from './petition-independence.component';
import { PetitionOfficialMarksComponent } from './petition-official-marks.component';
import { PetitionPatch, PetitionSignComponent } from './petition-sign.component';
import { authorLabel, dateLabel, placeInFull, statusPill } from './petition-view';
import { injectPetitionsI18n } from './petitions.i18n';

/** Why a petition is not public, and where its author can go instead. */
/** A place problem NammaTN moved to Report an issue; the link is its report. */
const MOVED = {
  text: 'It is about a problem at a place, so NammaTN moved it to Report an issue, where the department that fixes it can see it.',
  action: 'Open the report',
};

/** Why a petition is not public, as its author reads it. */
interface HiddenWhy {
  text: string;
  /** The notice title; "Not public" when absent. */
  title?: string;
  tone?: 'warn' | 'brand';
  action?: string;
  link?: string;
}

const HIDDEN_REASONS: Record<string, HiddenWhy> = {
  vague: {
    text: 'It did not say what should change, or where. You can start a new petition with more detail.',
    action: 'Start a new petition', link: '/makkal-arangam/new',
  },
  place_problem: {
    text: 'It is about a problem at a place. Report it with a photo and location so neighbours can confirm it.',
    action: 'Report a problem', link: '/report',
  },
  personal_request: {
    text: 'It is about a personal application or benefit, which a public petition cannot decide. File it on the official CM Helpline, or call 1100.',
    action: 'CM Helpline guide', link: '/departments/mudhalvarin-mugavari',
  },
  moderation: {
    text: 'It was taken down in moderation. If you think this is a mistake, tell us.',
    action: 'Send feedback', link: '/feedback',
  },
  // Held when it was posted; only an admin publishes it. Nothing to do yet.
  review: {
    title: 'Being checked before it goes public', tone: 'brand',
    text: 'NammaTN checks some new petitions before they go public, for example a first post from a new account or one very close to an existing petition. Nobody edits your words. You will be told when it is public, or why not.',
  },
};

/**
 * /makkal-arangam/:id — one petition on `ui-detail-page`: the text and any
 * reply in the main column, the signature count and Sign button in the rail
 * (first on phones, so signing never waits behind a long petition). A merged
 * petition sends the visitor on; a hidden one, shown only to its author and
 * admins, says why and offers no signing.
 */
@Component({
  selector: 'app-petition-detail',
  imports: [
    RouterLink, LucideCalendar, LucideExternalLink, LucideMapPin, LucideUser, HlmBadge, HlmButton, AsyncComponent,
    BreadcrumbComponent, DetailPageComponent, NoticeComponent, PageHeaderComponent, PanelComponent,
    ShareButtonComponent, ReportContentButtonComponent, PetitionContextComponent, PetitionIndependenceComponent,
    PetitionOfficialMarksComponent, PetitionSignComponent, PetitionXDialogComponent, SkeletonComponent,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-detail-page [fallbackTitle]="state() === 'ready' ? '' : i18n.t('Petition')">
      <ui-breadcrumb [items]="crumbs()" />

      <ui-async class="dt-content" [state]="state()" [skeletonRows]="5"
        [emptyText]="i18n.t('Petition not found.')" [errorText]="i18n.t('Could not load this petition.')" (retry)="reload()">
        @if (petition(); as p) {
          <ui-page-header class="dt-head" [title]="p.title">
            <p meta class="dt-meta">
              <span><svg lucideUser aria-hidden="true"></svg>{{ author(p, i18n) }}</span>
              @if (where(); as w) { <span><svg lucideMapPin aria-hidden="true"></svg>{{ w }}</span> }
              <span><svg lucideCalendar aria-hidden="true"></svg>{{ date(p.createdAt, i18n) }}</span>
            </p>
            <div meta class="dt-badges">
              <span hlmBadge [variant]="pill(p.displayStatus).variant">{{ i18n.t(pill(p.displayStatus).label) }}</span>
              @if (p.departmentName) { <span hlmBadge variant="outline">{{ i18n.pick(p.departmentName, p.departmentNameLocal) }}</span> }
            </div>
          </ui-page-header>

          @if (hidden(); as why) {
            <ui-notice class="dt-notice" [tone]="why.tone ?? 'warn'" [title]="i18n.t(why.title ?? 'Not public')">
              {{ i18n.t(why.text) }} {{ i18n.t('Only its author and NammaTN staff can see this petition.') }}
              @if (why.action && why.link) {
                <a actions hlmBtn variant="outline" size="sm" [routerLink]="why.link">{{ i18n.t(why.action) }}</a>
              }
            </ui-notice>
          }
          <app-petition-independence class="dt-notice" />

          <div class="dt-body">
            @if (!hidden()) {
              <aside class="dt-rail pd-rail">
                <ui-panel [title]="i18n.t('Signatures')" [level]="2">
                  <app-petition-sign detailed [petition]="p" (changed)="apply($event)" (stale)="reload()" />
                  @if (p.displayStatus === 'response_requested') { <app-petition-x-dialog [petition]="p" /> }
                  <app-petition-official-marks class="pd-marks" [count]="p.signatureCount" />
                  <div class="pd-actions">
                    <app-share-button [url]="'/makkal-arangam/' + p.id" [title]="p.title" />
                    <app-report-content-button targetType="proposal" [targetId]="p.id" [returnUrl]="'/makkal-arangam/' + p.id" />
                  </div>
                </ui-panel>
              </aside>
            }

            <div class="dt-main">
              <ui-panel [title]="i18n.t('Details')" [level]="2">
                @if (p.body) { <p class="pd-text">{{ p.body }}</p> }
                @else { <p class="dt-muted">{{ i18n.t('No further details were added.') }}</p> }
              </ui-panel>

              @if (p.response) {
                <ui-panel [title]="i18n.t('Reply')" [level]="2">
                  <p class="pd-reply-head">
                    <strong>{{ responder() }}</strong>
                    <span hlmBadge [variant]="pill(p.displayStatus).variant">{{ i18n.t(pill(p.displayStatus).label) }}</span>
                    @if (date(p.respondedAt, i18n); as when) { <span>{{ when }}</span> }
                  </p>
                  <p class="pd-text">{{ p.response }}</p>
                  @if (source(); as href) {
                    <a hlmBtn variant="link" size="sm" class="pd-source" [href]="href" target="_blank" rel="noopener noreferrer">
                      <svg lucideExternalLink class="h-3.5 w-3.5" aria-hidden="true"></svg>{{ i18n.t('Source') }}
                    </a>
                  }
                </ui-panel>
              }

              @if (!hidden()) {
                <!-- Who decides, official records, related petitions and reports: loaded once in view. -->
                @defer (on viewport) {
                  <app-petition-context [petitionId]="p.id" />
                } @placeholder {
                  <div class="pd-context-wait" aria-hidden="true">
                    <ui-skeleton height="7rem" />
                    <ui-skeleton height="7rem" />
                  </div>
                }

                <ui-panel [title]="i18n.t('How this works')" [level]="2">
                  <ol class="pd-steps">
                    <li>{{ i18n.t('Anyone who is signed in can sign, and can withdraw the signature later.') }}</li>
                    <li>{{ i18n.t('At each NammaTN community goal the signers are told. Nothing is sent to the Government.') }}</li>
                    <li>{{ i18n.t('A department’s reply is recorded on this page.') }}</li>
                  </ol>
                </ui-panel>
              }
            </div>
          </div>
        }
        <a emptyActions hlmBtn variant="outline" size="sm" routerLink="/makkal-arangam">{{ i18n.t('All petitions') }}</a>
      </ui-async>
    </ui-detail-page>
  `,
  styles: [`
    /* The rail comes first in the page so phones reach Sign at once; on wide screens it sits on the right. */
    @media (min-width: 1024px) { .pd-rail { order: 1; position: sticky; top: var(--ds-space-md); } }
    .pd-marks { padding-top: var(--ds-space-sm); border-top: 1px solid var(--border-default); }
    .pd-actions { display: flex; flex-wrap: wrap; gap: var(--ds-space-xs); }
    .pd-text {
      margin: 0; max-width: 72ch; white-space: pre-line; overflow-wrap: anywhere;
      font-size: var(--ds-text-body); line-height: var(--ds-text-body-leading); color: var(--text-primary);
    }
    .pd-reply-head {
      display: flex; flex-wrap: wrap; align-items: center; gap: var(--ds-space-xs); margin: 0;
      font-size: var(--ds-text-meta); color: var(--text-secondary);
    }
    .pd-reply-head strong { color: var(--text-primary); }
    .pd-source { align-self: flex-start; padding-inline: 0; }
    .pd-context-wait { display: flex; flex-direction: column; gap: var(--ds-space-md); }
    .pd-steps { margin: 0; padding-left: 1.25rem; list-style: decimal; display: flex; flex-direction: column; gap: var(--ds-space-xs); }
    .pd-steps li { font-size: var(--ds-text-body); line-height: var(--ds-text-body-leading); color: var(--text-secondary); }
  `],
})
export class PetitionDetailComponent {
  protected readonly i18n = injectPetitionsI18n();
  private readonly api = inject(PetitionService);
  private readonly route = inject(ActivatedRoute);
  private readonly router = inject(Router);
  private readonly meta = inject(MetaService);
  private readonly toast = inject(ToastService);

  protected readonly pill = statusPill;
  protected readonly author = authorLabel;
  protected readonly date = dateLabel;

  /** 0 for anything that cannot be a petition id. */
  private readonly id = toSignal(this.route.paramMap.pipe(map((p) => {
    const raw = p.get('id') ?? '';
    const n = /^\d{1,10}$/.test(raw) ? Number(raw) : 0;
    return n <= 2147483647 ? n : 0;
  })), { initialValue: 0 });
  private readonly version = signal(0);

  readonly petition = signal<Petition | null>(null);
  readonly state = signal<AsyncState>('loading');

  readonly crumbs = computed<Crumb[]>(() => [
    { label: this.i18n.t('NammaTN Makkal Arangam'), link: '/makkal-arangam' },
    { label: this.petition()?.title ?? '' },
  ]);

  /** The "not public" wording; null for a public petition. */
  readonly hidden = computed<HiddenWhy | null>(() => {
    const p = this.petition();
    if (p?.displayStatus !== 'hidden') return null;
    // Moved by NammaTN: point at the report it became, not at a blank form.
    if (p.movedIssueId) return { ...MOVED, link: `/issues/${p.movedIssueId}` };
    return HIDDEN_REASONS[p.hiddenReason ?? ''] ?? HIDDEN_REASONS['moderation'];
  });

  /** Mirrored by the server's SSI body (seo_body.go seoPetitionBody). */
  readonly where = computed(() => {
    const p = this.petition();
    return p ? placeInFull(p, this.i18n) : '';
  });

  /** The server's English role label, in the reader's language. */
  readonly responder = computed(() => {
    const p = this.petition();
    if (!p) return '';
    if (p.responseSource === 'recorded') return this.i18n.t('Recorded by NammaTN');
    if (p.departmentName && p.responderName === `${p.departmentName} official`) {
      const department = this.i18n.pick(p.departmentName, p.departmentNameLocal);
      return this.i18n.tf('{department} official', { department });
    }
    return !p.responderName || p.responderName === 'Department official' ? this.i18n.t('Department official') : p.responderName;
  });

  readonly source = computed(() => {
    const url = this.petition()?.responseUrl ?? '';
    return url.startsWith('https://') ? url : '';
  });

  constructor() {
    const request = computed(() => ({ id: this.id(), version: this.version() }));
    toObservable(request).pipe(
      switchMap(({ id }) => {
        // A reload of the same petition keeps it on screen; a new one does not.
        if (this.petition()?.id !== id) {
          this.petition.set(null);
          this.state.set('loading');
        }
        if (!id) return of({ petition: null, status: 404 });
        return this.api.get(id).pipe(
          map((petition) => ({ petition, status: 200 })),
          catchError((e) => of({ petition: null, status: Number(e?.status) || 0 })),
        );
      }),
      takeUntilDestroyed(),
    ).subscribe(({ petition, status }) => this.show(petition, status));
  }

  private show(p: Petition | null, status: number): void {
    if (p?.displayStatus === 'merged' && p.mergedIntoId) {
      this.toast.info(this.i18n.t('This petition was combined with a matching one.'));
      void this.router.navigate(['/makkal-arangam', p.mergedIntoId], { replaceUrl: true, queryParamsHandling: 'preserve' });
      return;
    }
    if (!p || p.displayStatus === 'merged') {
      this.petition.set(null);
      const missing = status === 404 || status === 200;
      this.state.set(missing ? 'empty' : 'error');
      if (missing) this.meta.noindex();
      return;
    }
    this.petition.set(p);
    this.state.set('ready');
    this.meta.set(petitionMeta(p, this.i18n));
    if (p.indexable) this.meta.setJsonLd(petitionJsonLd(p, this.i18n, this.meta.canonicalOrigin()));
    else this.meta.noindex();
  }

  reload(): void {
    if (this.state() === 'error') this.state.set('loading');
    this.version.update((v) => v + 1);
  }

  apply(patch: PetitionPatch): void {
    this.petition.update((p) => (p && p.id === patch.id ? { ...p, ...patch } : p));
  }
}
