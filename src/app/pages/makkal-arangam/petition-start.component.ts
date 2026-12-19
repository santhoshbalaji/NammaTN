import { NgTemplateOutlet } from '@angular/common';
import {
  ChangeDetectionStrategy, Component, DestroyRef, ElementRef, Injector, afterNextRender, computed, inject, signal,
} from '@angular/core';
import { toSignal } from '@angular/core/rxjs-interop';
import { FormsModule } from '@angular/forms';
import { Router, RouterLink } from '@angular/router';
import { LucideExternalLink, LucidePhone } from '@lucide/angular';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmCard } from '@spartan-ng/helm/card';
import { HlmLabel } from '@spartan-ng/helm/label';
import { HlmRadio, HlmRadioGroup, HlmRadioIndicator } from '@spartan-ng/helm/radio-group';
import { catchError, of } from 'rxjs';
import { AuthService } from '../../core/auth/auth.service';
import { CM_HELPLINE_DEPARTMENT, CM_HELPLINE_PORTAL } from '../../core/departments/cm-helpline';
import { DepartmentService } from '../../core/departments/department.service';
import { JurisdictionService } from '../../core/jurisdiction/jurisdiction.service';
import {
  PetitionCheckRequest, PetitionCheckResult, PetitionProblem, PetitionService, SimilarPetition,
} from '../../core/petitions/petition.service';
import { InputDirective } from '../../ui/input.directive';
import { FormPageComponent } from '../../ui/layout/form-page.component';
import { ListCardComponent } from '../../ui/list-card.component';
import { NoticeComponent } from '../../ui/notice.component';
import { PageHeaderComponent } from '../../ui/page-header.component';
import { PanelComponent } from '../../ui/panel.component';
import { SelectDirective } from '../../ui/select.directive';
import { ToastService } from '../../ui/toast.service';
import {
  PROBLEM_TEXT, bodyMinimum, PetitionDraft, TriageChoice, bodyCounts, clearDraft, readDraft, writeDraft,
} from './petition-draft';
import { PetitionIndependenceComponent } from './petition-independence.component';
import { PetitionOfficialMarksComponent } from './petition-official-marks.component';
import { QUOTA_CREATE, QUOTA_SIGN, districtCountLabel, quotaRetryAt, retryTimeLabel } from './petition-view';
import { injectPetitionsI18n } from './petitions.i18n';

const CHOICES: readonly { value: TriageChoice; label: string; hint: string }[] = [
  { value: 'place', label: 'A problem at a place', hint: 'A road, water supply, streetlight or garbage' },
  { value: 'personal', label: 'My own application, certificate, scheme or benefit', hint: 'Something only you are waiting for' },
  { value: 'change', label: 'A change many people want', hint: 'A rule, a service or a facility that would help many' },
];

/** The soft warnings the check can answer with, and the card each shows. */
type WarningCard = 'personal' | 'place' | 'thin' | 'privacy';
const WARNING_CARDS: Record<string, WarningCard> = {
  looks_personal: 'personal', looks_like_place_problem: 'place', thin_details: 'thin', personal_details: 'privacy',
};
/** The button that answers each card: it is for many people, or the writer has checked it. */
const PASS_LABELS: Record<WarningCard, string> = {
  personal: 'This is for many people — continue',
  place: 'This is for many people — continue',
  thin: 'Publish as it is',
  privacy: 'Nothing personal in it — continue',
};

/** Problem fields in page order, with the control each belongs to. */
const FIELD_CONTROLS: Record<string, string> = { title: 'ps-title', body: 'ps-body', place: 'ps-place', area: 'ps-area' };

const LOGIN_RETURN = { returnUrl: '/makkal-arangam/new' };

/**
 * /makkal-arangam/new — start a petition on `ui-form-page`, in three steps:
 * what it is about (a place problem goes to /report and a personal request to
 * the CM Helpline), the petition itself, then the server's check before
 * publishing. The draft is kept in `sessionStorage`, so signing in on the way
 * does not lose it. Nothing typed here is ever logged.
 */
@Component({
  selector: 'app-petition-start',
  imports: [
    FormsModule, NgTemplateOutlet, RouterLink, LucideExternalLink, LucidePhone, HlmButton, HlmCard, HlmLabel, HlmRadio,
    HlmRadioGroup, HlmRadioIndicator, InputDirective, SelectDirective, FormPageComponent, PageHeaderComponent,
    PanelComponent, NoticeComponent, ListCardComponent, PetitionIndependenceComponent, PetitionOfficialMarksComponent,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-form-page>
      <ui-page-header class="fp-head" [title]="i18n.t('Start a petition')"
        [subtitle]="i18n.lang() === 'ta' ? '' : 'மனுவைத் தொடங்குங்கள்'"
        [description]="i18n.t('Ask for a change that many people want. Others can sign it.')">
        <a actions hlmBtn variant="outline" size="sm" routerLink="/makkal-arangam">{{ i18n.t('All petitions') }}</a>
      </ui-page-header>

      <app-petition-independence class="fp-notice" />

      <div class="fp-body">
        <div class="fp-main">
          <p class="ps-count" aria-live="polite">{{ i18n.tf('Step {n} of {total}', { n: step(), total: 3 }) }}</p>

          @switch (step()) {
            @case (1) {
              <section hlmCard class="fp-card" aria-labelledby="ps-h1">
                <h2 class="ps-h" id="ps-h1" tabindex="-1">{{ i18n.t('What is this about?') }}</h2>
                <hlm-radio-group class="ps-choices fp-wide" [value]="draft().choice || null" (valueChange)="choose($any($event))"
                  aria-labelledby="ps-h1">
                  @for (o of choices; track o.value) {
                    <label class="ps-choice" [class.is-selected]="draft().choice === o.value">
                      <hlm-radio [value]="o.value"><hlm-radio-indicator indicator /></hlm-radio>
                      <span class="ps-choice-text"><strong>{{ i18n.t(o.label) }}</strong><small>{{ i18n.t(o.hint) }}</small></span>
                    </label>
                  }
                </hlm-radio-group>

                <div class="ps-answer" aria-live="polite">
                  @switch (draft().choice) {
                    @case ('place') { <ng-container [ngTemplateOutlet]="placeCard" /> }
                    @case ('personal') { <ng-container [ngTemplateOutlet]="personalCard" /> }
                    @case ('change') {
                      <button hlmBtn class="fp-submit" type="button" (click)="go(2)">{{ i18n.t('Continue') }}</button>
                    }
                  }
                </div>
              </section>
            }

            @case (2) {
              <form hlmCard class="fp-card" aria-labelledby="ps-h2" (ngSubmit)="check()" novalidate>
                <h2 class="ps-h" id="ps-h2" tabindex="-1">{{ i18n.t('Write your petition') }}</h2>

                <div class="ps-field fp-field">
                  <label hlmLabel for="ps-title">{{ i18n.t('Your petition in one line') }}</label>
                  <input hlmInput id="ps-title" name="title" maxlength="160" autocomplete="off" [ngModel]="draft().title"
                    (ngModelChange)="patch({ title: $event }, 'title')" [attr.aria-invalid]="has('title') || null"
                    aria-describedby="ps-title-hint ps-title-errors" />
                  <p class="ps-hint" id="ps-title-hint">{{ i18n.t('Say what should change, in at least 3 words.') }} {{ draft().title.length }} / 160</p>
                  <div class="ps-errors" id="ps-title-errors">
                    @for (p of on('title'); track p.code) {
                      <p class="ps-error">{{ problemText(p) }}</p>
                      @if (p.petitionId) {
                        <div class="ps-row">
                          <a hlmBtn variant="outline" size="sm" [routerLink]="['/makkal-arangam', p.petitionId]">{{ i18n.t('Open that petition') }}</a>
                          <button hlmBtn size="sm" type="button" [disabled]="!!busy()" (click)="signInstead(p.petitionId)">{{ i18n.t('Sign this one') }}</button>
                        </div>
                      }
                    }
                  </div>
                </div>

                <div class="ps-field fp-field">
                  <label hlmLabel for="ps-body">{{ i18n.t('Details') }}</label>
                  <textarea hlmInput id="ps-body" name="body" rows="8" maxlength="5000" [ngModel]="draft().body"
                    (ngModelChange)="patch({ body: $event }, 'body')" [attr.aria-invalid]="has('body') || null"
                    aria-describedby="ps-body-hint ps-body-errors"></textarea>
                  <p class="ps-hint" id="ps-body-hint">
                    @if (longEnough()) {
                      {{ draft().body.length }} / 5,000
                    } @else {
                      {{ i18n.tf('Say what should change and why: at least {minWords} words and {minLetters} letters. So far {words} words, {letters} letters.', counts()) }}
                    }
                  </p>
                  <div class="ps-errors" id="ps-body-errors">
                    @for (p of on('body'); track p.code) { <p class="ps-error">{{ problemText(p) }}</p> }
                  </div>
                </div>

                <div class="ps-field fp-field">
                  <label hlmLabel for="ps-place">{{ i18n.t('Where does it apply?') }}</label>
                  <select hlmSelect id="ps-place" name="district" (change)="patch({ district: $any($event.target).value }, 'place')"
                    [attr.aria-invalid]="has('place') || null" aria-describedby="ps-place-errors">
                    <option value="" [selected]="!draft().district">{{ i18n.t('Choose a district') }}</option>
                    <option value="statewide" [selected]="draft().district === 'statewide'">{{ i18n.t('Statewide') }}</option>
                    @for (d of districts(); track d.id) {
                      <option [value]="'' + d.id" [selected]="draft().district === '' + d.id">{{ i18n.pick(d.name, d.nameLocal) }}</option>
                    }
                  </select>
                  <div class="ps-errors" id="ps-place-errors">
                    @for (p of on('place'); track p.code) { <p class="ps-error">{{ problemText(p) }}</p> }
                  </div>
                </div>

                @if (districtChosen()) {
                  <div class="ps-field fp-field">
                    <label hlmLabel for="ps-area">{{ i18n.t('Area or locality (optional)') }}</label>
                    <input hlmInput id="ps-area" name="area" maxlength="80" autocomplete="off" [ngModel]="draft().area"
                      (ngModelChange)="patch({ area: $event }, 'area')" [attr.aria-invalid]="has('area') || null"
                      aria-describedby="ps-area-errors" />
                    <div class="ps-errors" id="ps-area-errors">
                      @for (p of on('area'); track p.code) { <p class="ps-error">{{ problemText(p) }}</p> }
                    </div>
                  </div>
                }

                <div class="ps-field fp-field">
                  <label hlmLabel for="ps-dept">{{ i18n.t('Department (optional)') }}</label>
                  <select hlmSelect id="ps-dept" name="department" (change)="patch({ department: $any($event.target).value })">
                    <option value="" [selected]="!draft().department">{{ i18n.t('Any department') }}</option>
                    @for (d of departments(); track d.id) {
                      <option [value]="d.id" [selected]="draft().department === d.id">{{ i18n.pick(d.name, d.nameLocal) }}</option>
                    }
                  </select>
                </div>

                <ui-notice tone="muted" class="fp-field">{{ i18n.t(publicName) }}</ui-notice>
                @if (error()) { <ui-notice tone="critical" boxed live class="fp-field">{{ error() }}</ui-notice> }

                <div class="ps-row">
                  <button hlmBtn variant="outline" type="button" (click)="go(1)">{{ i18n.t('Back') }}</button>
                  <button hlmBtn class="fp-submit" type="submit" [disabled]="!!busy()">
                    {{ busy() === 'check' ? i18n.t('Checking…') : auth.isAuthenticated() ? i18n.t('Check my petition') : i18n.t('Sign in to continue') }}
                  </button>
                </div>
              </form>
            }

            @case (3) {
              <section hlmCard class="fp-card" aria-labelledby="ps-h3">
                <h2 class="ps-h" id="ps-h3" tabindex="-1">{{ i18n.t('Check and publish') }}</h2>

                <div class="ps-preview fp-field">
                  <h3 class="ps-preview-title">{{ draft().title }}</h3>
                  <p class="ps-hint">{{ place() }}</p>
                  <p class="ps-preview-body">{{ draft().body }}</p>
                  <button hlmBtn variant="outline" size="sm" type="button" (click)="go(2)">{{ i18n.t('Edit') }}</button>
                </div>

                @if (similar().length) {
                  <section class="ps-suggest fp-wide" aria-labelledby="ps-similar-h">
                    <h3 class="ps-sub" id="ps-similar-h">{{ i18n.t('A petition like this may already exist') }}</h3>
                    <p class="ps-hint">{{ i18n.t('One petition with many signatures is heard better than several small ones.') }}</p>
                    <ul class="ps-similar">
                      @for (p of similar(); track p.id) {
                        <li>
                          <ui-list-card dense [title]="p.title" [link]="['/makkal-arangam', p.id]" [level]="4">
                            <ng-container meta>
                              <span>{{ similarPlace(p) }}</span>
                              <span>{{ p.signatureCount }} {{ i18n.t(p.signatureCount === 1 ? 'signature' : 'signatures') }}</span>
                            </ng-container>
                            <div aside>
                              <button hlmBtn size="sm" variant="outline" type="button" [disabled]="!!busy()" (click)="signInstead(p.id)">{{ i18n.t('Sign this one') }}</button>
                            </div>
                          </ui-list-card>
                        </li>
                      }
                    </ul>
                    @if (pending().includes('similar')) {
                      <button hlmBtn variant="secondary" size="sm" type="button" (click)="pass('similar')">{{ i18n.t('Mine is different') }}</button>
                    }
                  </section>
                }

                @for (w of warnings(); track w) {
                  <div class="ps-suggest fp-wide">
                    @switch (w) {
                      @case ('personal') { <ng-container [ngTemplateOutlet]="personalCard" /> }
                      @case ('place') { <ng-container [ngTemplateOutlet]="placeCard" /> }
                      @case ('thin') {
                        <ui-notice tone="brand" [title]="i18n.t('Say why it matters')">
                          {{ i18n.t('A reason helps people decide to sign: who it would help, and what happens now without it.') }}
                          <button actions hlmBtn variant="outline" size="sm" type="button" (click)="go(2)">{{ i18n.t('Add a reason') }}</button>
                        </ui-notice>
                      }
                      @case ('privacy') {
                        <ui-notice tone="warn" [title]="i18n.t('Remove personal details')">
                          {{ i18n.t('Your petition is public. It seems to have a home address, a family member’s details or someone’s age. Remove them unless the petition needs them.') }}
                          <button actions hlmBtn variant="outline" size="sm" type="button" (click)="go(2)">{{ i18n.t('Edit the petition') }}</button>
                        </ui-notice>
                      }
                    }
                    @if (pending().includes(w)) {
                      <button hlmBtn variant="secondary" size="sm" type="button" (click)="pass(w)">{{ i18n.t(passLabels[w]) }}</button>
                    }
                  </div>
                }

                <ui-notice tone="muted" class="fp-field">{{ i18n.t(publicName) }}</ui-notice>
                @if (error()) { <ui-notice tone="critical" boxed live class="fp-field">{{ error() }}</ui-notice> }

                @if (pending().length) {
                  <p class="ps-hint" id="ps-pending">{{ i18n.t('Answer each suggestion above to publish.') }}</p>
                }
                <div class="ps-row">
                  <button hlmBtn class="fp-submit" type="button" [disabled]="!!busy() || pending().length > 0"
                    [attr.aria-describedby]="pending().length ? 'ps-pending' : null" (click)="publish()">
                    {{ busy() === 'publish' ? i18n.t('Posting…') : i18n.t('Publish petition') }}
                  </button>
                </div>
              </section>
            }
          }
        </div>

        <aside class="fp-rail">
          <ui-panel [title]="i18n.t('How this works')" [level]="2">
            <ol class="ps-how">
              <li>{{ i18n.t('Anyone who is signed in can sign, and can withdraw the signature later.') }}</li>
              <li>{{ i18n.t('At each NammaTN community goal the signers are told. Nothing is sent to the Government.') }}</li>
              <li>{{ i18n.t('A department’s reply is recorded on this page.') }}</li>
            </ol>
            <app-petition-official-marks />
          </ui-panel>
        </aside>
      </div>
    </ui-form-page>

    <ng-template #placeCard>
      <ui-notice tone="brand" [title]="i18n.t('Report it with a photo and location')">
        {{ i18n.t('A problem at one place is fixed faster as a report: neighbours can confirm it, and everyone can see when it is done.') }}
        <a actions hlmBtn size="sm" routerLink="/report">{{ i18n.t('Report an issue') }}</a>
      </ui-notice>
    </ng-template>

    <ng-template #personalCard>
      <ui-notice tone="brand" [title]="i18n.t('Use the official CM Helpline')">
        {{ i18n.t('A public petition cannot decide one person’s application. File it with the Government’s CM Helpline, or call 1100.') }}
        <a actions hlmBtn size="sm" class="ps-act" [href]="portal" target="_blank" rel="noopener noreferrer">
          {{ i18n.t('Open the CM Helpline portal') }} <svg lucideExternalLink class="h-3.5 w-3.5" aria-hidden="true"></svg>
        </a>
        <a actions hlmBtn variant="outline" size="sm" class="ps-act" href="tel:1100">
          <svg lucidePhone class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Call 1100') }}
        </a>
        <a actions hlmBtn variant="link" size="sm" class="ps-act" [routerLink]="['/departments', helplineDepartment]">{{ i18n.t('CM Helpline guide') }}</a>
      </ui-notice>
    </ng-template>
  `,
  styles: [`
    .ps-count { margin: 0; font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .ps-h { margin: 0; font-size: var(--ds-text-section-title); font-weight: var(--ds-text-section-title-weight); color: var(--text-primary); }
    .ps-h:focus:not(:focus-visible) { outline: none; }
    .ps-choices { display: flex; flex-direction: column; gap: var(--ds-space-xs); }
    .ps-choice {
      display: flex; align-items: flex-start; gap: var(--ds-space-xs); padding: var(--ds-space-sm); cursor: pointer;
      border: 1px solid var(--border-default); border-radius: var(--ds-radius-md);
    }
    .ps-choice:hover { background: var(--surface-hover); }
    .ps-choice.is-selected { border-color: var(--border-brand); background: var(--surface-selected); }
    .ps-choice hlm-radio { margin-top: 0.15rem; }
    .ps-choice-text { display: flex; flex-direction: column; gap: 0.1rem; min-width: 0; overflow-wrap: anywhere; }
    .ps-choice-text strong { font-size: var(--ds-text-label); font-weight: 650; line-height: var(--ds-text-label-leading); color: var(--text-primary); }
    .ps-choice-text small { font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); color: var(--text-secondary); }
    .ps-answer:empty { display: none; }
    .ps-field, .ps-preview, .ps-suggest { display: flex; flex-direction: column; gap: var(--ds-space-2xs); min-width: 0; }
    .ps-preview, .ps-suggest { gap: var(--ds-space-xs); align-items: flex-start; }
    .ps-suggest > * { max-width: 100%; }
    .ps-suggest > ui-notice, .ps-similar { align-self: stretch; }
    .ps-hint { margin: 0; font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); color: var(--text-secondary); }
    .ps-errors:empty { display: none; }
    .ps-errors { display: flex; flex-direction: column; gap: var(--ds-space-2xs); }
    .ps-error { margin: 0; font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); color: var(--status-critical-fg); }
    .ps-row { display: flex; flex-wrap: wrap; align-items: center; gap: var(--ds-space-xs); }
    /* Long Tamil button labels wrap rather than push the page sideways. */
    .ps-row > [hlmBtn], .ps-suggest > [hlmBtn], .ps-act { height: auto; min-height: 2.25rem; max-width: 100%; white-space: normal; }
    .ps-preview-title, .ps-sub { margin: 0; font-size: var(--ds-text-card-title); font-weight: var(--ds-text-card-title-weight); color: var(--text-primary); overflow-wrap: anywhere; }
    .ps-preview-body {
      margin: 0; max-width: 72ch; white-space: pre-line; overflow-wrap: anywhere;
      font-size: var(--ds-text-body); line-height: var(--ds-text-body-leading); color: var(--text-primary);
    }
    .ps-similar { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: var(--ds-space-xs); }
    .ps-how { margin: 0; padding-left: 1.25rem; list-style: decimal; display: flex; flex-direction: column; gap: var(--ds-space-xs); }
    .ps-how li { font-size: var(--ds-text-body); line-height: var(--ds-text-body-leading); color: var(--text-secondary); }
  `],
})
export class PetitionStartComponent {
  protected readonly auth = inject(AuthService);
  protected readonly i18n = injectPetitionsI18n();
  private readonly api = inject(PetitionService);
  private readonly router = inject(Router);
  private readonly toast = inject(ToastService);
  private readonly host = inject<ElementRef<HTMLElement>>(ElementRef);
  private readonly injector = inject(Injector);
  private readonly destroyRef = inject(DestroyRef);

  protected readonly choices = CHOICES;
  protected readonly publicName = 'Your first name and district will be public with this petition.';
  protected readonly portal = CM_HELPLINE_PORTAL;
  protected readonly helplineDepartment = CM_HELPLINE_DEPARTMENT;

  readonly districts = toSignal(inject(JurisdictionService).districts().pipe(catchError(() => of([]))), { initialValue: [] });
  readonly departments = toSignal(inject(DepartmentService).catalog().pipe(catchError(() => of([]))), { initialValue: [] });

  readonly draft = signal<PetitionDraft>(readDraft());
  readonly step = signal<1 | 2 | 3>(this.draft().step);
  readonly busy = signal<'' | 'check' | 'publish' | 'sign'>('');
  readonly error = signal('');
  readonly problems = signal<PetitionProblem[]>([]);
  private readonly result = signal<PetitionCheckResult | null>(null);
  private readonly passed = signal<readonly string[]>([]);
  /** The server's sentence for the first problem, for a code this page does not know. */
  private serverSentence = '';

  readonly similar = computed(() => this.result()?.similar ?? []);
  /** The step 1 cards the check asks for. */
  readonly warnings = computed(() => (this.result()?.warnings ?? []).flatMap((w) => WARNING_CARDS[w] ?? []));
  /** Suggestions the writer has not passed yet; publishing waits for them. */
  readonly pending = computed(() =>
    [...(this.similar().length ? ['similar'] : []), ...this.warnings()].filter((w) => !this.passed().includes(w)));

  readonly passLabels = PASS_LABELS;
  readonly counts = computed(() => ({ ...bodyCounts(this.draft().body), ...bodyMinimum(this.draft()) }));
  readonly longEnough = computed(() => this.counts().words >= this.counts().minWords && this.counts().letters >= this.counts().minLetters);
  readonly districtChosen = computed(() => /^\d+$/.test(this.draft().district));

  readonly place = computed(() => {
    const d = this.draft();
    if (d.district === 'statewide') return this.i18n.t('Statewide');
    const district = this.districts().find((x) => String(x.id) === d.district);
    return [d.area.trim(), district ? this.i18n.pick(district.name, district.nameLocal) : ''].filter(Boolean).join(', ');
  });

  choose(choice: TriageChoice): void {
    this.patch({ choice });
  }

  /** Change the draft, keep it, and drop the problems of the edited field. */
  patch(change: Partial<PetitionDraft>, field?: string): void {
    this.draft.update((d) => ({ ...d, ...change }));
    writeDraft(this.draft());
    if (field) this.problems.update((list) => list.filter((p) => p.field !== field));
    this.error.set('');
  }

  go(step: 1 | 2 | 3): void {
    this.step.set(step);
    // The check's answer belongs to the text it read.
    if (step !== 3) this.passed.set([]);
    this.draft.update((d) => ({ ...d, step: step === 1 ? 1 : 2 }));
    writeDraft(this.draft());
    this.focus(`ps-h${step}`);
  }

  on(field: string): PetitionProblem[] {
    return this.problems().filter((p) => p.field === field);
  }

  has(field: string): boolean {
    return this.problems().some((p) => p.field === field);
  }

  problemText(problem: PetitionProblem): string {
    const key = PROBLEM_TEXT[problem.code];
    if (key) return this.i18n.t(key);
    return this.serverSentence || this.i18n.t('This petition cannot be published as written.');
  }

  similarPlace(p: SimilarPetition): string {
    if (p.districtCount) return districtCountLabel(p.districtCount, this.i18n);
    return p.statewide ? this.i18n.t('Statewide') : this.i18n.pick(p.districtName, p.districtNameLocal);
  }

  pass(suggestion: string): void {
    this.passed.update((list) => [...list, suggestion]);
  }

  private request(): PetitionCheckRequest {
    const d = this.draft();
    const statewide = d.district === 'statewide';
    return {
      title: d.title.trim(), body: d.body.trim(), statewide,
      districtId: this.districtChosen() ? Number(d.district) : undefined,
      area: this.districtChosen() ? d.area.trim() : '',
    };
  }

  private signIn(): void {
    writeDraft(this.draft());
    void this.router.navigate(['/login'], { queryParams: LOGIN_RETURN });
  }

  check(): void {
    if (this.busy()) return;
    if (!this.auth.isAuthenticated()) return this.signIn();
    this.busy.set('check');
    this.error.set('');
    this.problems.set([]);
    this.api.check(this.request()).subscribe({
      next: (result) => {
        this.busy.set('');
        if (this.destroyRef.destroyed) return;
        if (result.problems.length) return this.showProblems(result.problems, '');
        this.result.set(result);
        this.passed.set([]);
        this.go(3);
      },
      error: (e) => this.fail(e, 'Could not check your petition.', 'You have checked many times. Please try again later.'),
    });
  }

  publish(): void {
    if (this.busy() || this.pending().length) return;
    this.busy.set('publish');
    this.error.set('');
    const department = this.draft().department;
    this.api.create({ ...this.request(), departmentSlug: department || undefined }).subscribe({
      next: (petition) => {
        this.busy.set('');
        clearDraft();
        // A risky post is held for review: say so, so the author is not
        // surprised that it is not on the list yet.
        if (petition.displayStatus === 'hidden' && petition.hiddenReason === 'review') {
          this.toast.info(this.i18n.t('Petition saved. NammaTN will check it before it goes public; you will be told.'));
        } else {
          this.toast.success(this.i18n.t('Petition posted'));
        }
        if (!this.destroyRef.destroyed) void this.router.navigate(['/makkal-arangam', petition.id]);
      },
      // The draft stays saved: clearDraft runs only on success.
      error: (e) => this.fail(e, 'Could not post your petition.', 'You have started several petitions. Please try again in an hour.', QUOTA_CREATE),
    });
  }

  /** Sign the matching petition instead of starting another. */
  signInstead(id: number): void {
    if (this.busy()) return;
    if (!this.auth.isAuthenticated()) return this.signIn();
    this.busy.set('sign');
    this.error.set('');
    this.api.sign(id).subscribe({
      next: () => {
        this.busy.set('');
        clearDraft();
        this.toast.success(this.i18n.t('Your signature was added.'));
        if (!this.destroyRef.destroyed) void this.router.navigate(['/makkal-arangam', id]);
      },
      error: (e) => {
        const closed = e?.status === 409;
        this.fail(e, closed ? 'This petition is closed for signatures.' : 'Could not update your signature.',
          'Too many requests. Please try again later.', QUOTA_SIGN);
      },
    });
  }

  private showProblems(problems: PetitionProblem[], sentence: string): void {
    this.serverSentence = sentence;
    this.result.set(null);
    this.step.set(2);
    this.passed.set([]);
    this.problems.set(problems);
    const first = Object.keys(FIELD_CONTROLS).find((field) => problems.some((p) => p.field === field));
    if (first) this.focus(FIELD_CONTROLS[first]);
    else this.error.set(this.problemText(problems[0]));
  }

  /**
   * `limited` is the notice for a per-network 429; `quota`, a message with a
   * {time}, is the toast for this account's own limit (429 petition_quota).
   */
  private fail(
    e: { status?: number; error?: { error?: string; problems?: PetitionProblem[] } },
    fallback: string, limited: string, quota?: string,
  ): void {
    this.busy.set('');
    if (this.destroyRef.destroyed) return;
    if (e?.status === 401) return this.signIn();
    const retryAt = quota ? quotaRetryAt(e) : null;
    if (quota && retryAt) {
      this.toast.error(this.i18n.tf(quota, { time: retryTimeLabel(retryAt, this.i18n) }));
      return;
    }
    const problems = e?.status === 422 ? e.error?.problems : undefined;
    if (problems?.length) return this.showProblems(problems, e.error?.error ?? '');
    if (e?.status === 429) this.error.set(this.i18n.t(limited));
    else if (e?.status === 400 && e.error?.error) this.error.set(e.error.error);
    else this.error.set(this.i18n.t(fallback));
  }

  private focus(id: string): void {
    afterNextRender(() => this.host.nativeElement.querySelector<HTMLElement>(`#${id}`)?.focus(), { injector: this.injector });
  }
}
