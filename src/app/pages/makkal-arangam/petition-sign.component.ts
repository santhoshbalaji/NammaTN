import { ChangeDetectionStrategy, Component, DestroyRef, booleanAttribute, computed, inject, input, output, signal } from '@angular/core';
import { RouterLink } from '@angular/router';
import { LucideCheck } from '@lucide/angular';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmProgress, HlmProgressIndicator } from '@spartan-ng/helm/progress';
import { AuthService } from '../../core/auth/auth.service';
import { Petition, PetitionService } from '../../core/petitions/petition.service';
import { ConfirmService } from '../../ui/confirm.service';
import { ToastService } from '../../ui/toast.service';
import { QUOTA_SIGN, communityGoal, quotaRetryAt, retryTimeLabel, signingOpen } from './petition-view';
import { injectPetitionsI18n } from './petitions.i18n';

/** What signing changes on a petition, applied by the host to its own copy. */
export type PetitionPatch = Pick<Petition, 'id'> &
  Partial<Pick<Petition, 'signed' | 'signatureCount' | 'displayStatus' | 'nextMilestone'>>;

/**
 * The scale of a petition as one number, one bar (towards the next NammaTN
 * community goal — never a Government threshold)
 * and one button. On a card the number reads "6 of 25 · 19 to the community
 * goal" while a goal is ahead. Signing is optimistic: the host gets the new count at once
 * and the old one back if the request fails. A guest gets a link to sign in
 * that returns to the petition. `detailed` (the petition page) adds the next
 * milestone in words and a full-width button.
 *
 * The button is never disabled while a request is out: that would drop keyboard
 * focus. A second press is ignored instead.
 */
@Component({
  selector: 'app-petition-sign',
  imports: [RouterLink, HlmButton, HlmProgress, HlmProgressIndicator, LucideCheck],
  changeDetection: ChangeDetectionStrategy.OnPush,
  host: { '[class.ps--detailed]': 'detailed()' },
  template: `
    <div class="ps-scale">
      <p class="ps-count">
        @if (goalParts(); as parts) {
          @for (part of parts; track $index) {
            @if (part.num) { <strong class="ps-num">{{ part.text }}</strong> } @else { {{ part.text }} }
          }
        } @else {
          <strong class="ps-num">{{ count() }}</strong>
          {{ petition().signatureCount === 1 ? i18n.t('signature') : i18n.t('signatures') }}
        }
      </p>
      @if (percent() !== null) {
        <hlm-progress class="ps-bar" [value]="percent()" [attr.aria-label]="progressLabel()">
          <hlm-progress-indicator />
        </hlm-progress>
      }
      @if (detailed() && open()) {
        <p class="ps-next">
          @if (petition().nextMilestone) { {{ i18n.tf('Next NammaTN community goal: {n}', { n: petition().nextMilestone! }) }} }
          @else { {{ i18n.t('All community goals reached') }} }
        </p>
      }
    </div>

    @if (!open()) {
      <button hlmBtn variant="outline" type="button" class="ps-btn" [size]="detailed() ? 'default' : 'sm'" disabled>
        {{ i18n.t('Signing closed') }}
      </button>
    } @else if (!auth.isAuthenticated()) {
      <a hlmBtn class="ps-btn" [size]="detailed() ? 'default' : 'sm'"
        routerLink="/login" [queryParams]="{ returnUrl: '/makkal-arangam/' + petition().id }">{{ i18n.t('Sign') }}</a>
    } @else {
      <button hlmBtn type="button" class="ps-btn" [variant]="petition().signed ? 'outline' : 'default'"
        [size]="detailed() ? 'default' : 'sm'" [attr.aria-pressed]="petition().signed" [attr.aria-busy]="busy() || null" (click)="toggle()">
        @if (petition().signed) { <svg lucideCheck class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Signed') }} }
        @else { {{ i18n.t('Sign') }} }
      </button>
    }
  `,
  styles: [`
    :host { display: flex; flex-wrap: wrap; align-items: center; gap: var(--ds-space-xs) var(--ds-space-md); min-width: 0; }
    .ps-scale { flex: 1 1 9rem; min-width: 0; display: flex; flex-direction: column; gap: var(--ds-space-2xs); }
    .ps-count { margin: 0; font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .ps-num { font-size: var(--ds-text-card-title); font-weight: 700; color: var(--text-primary); font-variant-numeric: tabular-nums; }
    .ps-next { margin: 0; font-size: var(--ds-text-meta); color: var(--text-secondary); }
    /* Above the card's stretched link. */
    .ps-btn { position: relative; z-index: 2; flex: 0 0 auto; min-width: 6rem; }
    :host(.ps--detailed) { flex-direction: column; align-items: stretch; gap: var(--ds-space-sm); }
    :host(.ps--detailed) .ps-scale { flex-basis: auto; }
    :host(.ps--detailed) .ps-num { font-size: var(--ds-text-stat); }
    @media (max-width: 767.98px) { .ps-btn { min-height: 2.75rem; } }
  `],
})
export class PetitionSignComponent {
  protected readonly auth = inject(AuthService);
  protected readonly i18n = injectPetitionsI18n();
  private readonly api = inject(PetitionService);
  private readonly confirm = inject(ConfirmService);
  private readonly toast = inject(ToastService);

  readonly petition = input.required<Petition>();
  readonly detailed = input(false, { transform: booleanAttribute });
  readonly changed = output<PetitionPatch>();
  /** The server disagreed (closed or gone): the host should reload. */
  readonly stale = output<void>();

  protected readonly busy = signal(false);
  private destroyed = false;

  protected readonly open = computed(() => signingOpen(this.petition().displayStatus));
  protected readonly count = computed(() => this.petition().signatureCount.toLocaleString('en-IN'));

  /**
   * "6 of 25 · 19 to the community goal" in runs, the count marked: on a card
   * (not the petition page, which says it in its own line) while signing is
   * open and a goal is ahead.
   */
  protected readonly goalParts = computed<{ text: string; num: boolean }[] | null>(() => {
    const p = this.petition();
    const goal = communityGoal(p);
    if (this.detailed() || !this.open() || !goal) return null;
    const fmt = (n: number) => n.toLocaleString('en-IN');
    const vals: Record<string, { text: string; num: boolean }> = {
      count: { text: this.count(), num: true },
      target: { text: fmt(goal.target), num: false },
      remaining: { text: fmt(goal.remaining), num: false },
    };
    const template = p.milestoneAt
      ? '{count} of {target} · {remaining} to the next community goal'
      : '{count} of {target} · {remaining} to the community goal';
    return this.i18n.t(template).split(/(\{\w+\})/).filter(Boolean)
      .map((part) => vals[part.slice(1, -1)] ?? { text: part, num: false });
  });

  /** Share of the way to the next milestone; full once all are reached, no bar when closed. */
  protected readonly percent = computed<number | null>(() => {
    if (!this.open()) return null;
    const { signatureCount, nextMilestone } = this.petition();
    return nextMilestone ? Math.min(100, (signatureCount / nextMilestone) * 100) : 100;
  });

  protected readonly progressLabel = computed(() => {
    const { signatureCount, nextMilestone } = this.petition();
    return nextMilestone
      ? this.i18n.tf('{count} of {next} signatures to the next community goal', { count: signatureCount, next: nextMilestone })
      : this.i18n.t('All community goals reached');
  });

  constructor() {
    inject(DestroyRef).onDestroy(() => (this.destroyed = true));
  }

  async toggle(): Promise<void> {
    if (this.busy()) return;
    const p = this.petition();
    this.busy.set(true);
    if (p.signed) {
      const ok = await this.confirm.ask({
        title: this.i18n.t('Withdraw your signature?'),
        message: p.title,
        confirmLabel: this.i18n.t('Withdraw'),
        destructive: true,
      });
      if (!ok) {
        this.busy.set(false);
        return;
      }
    }
    const signed = !p.signed;
    const before: PetitionPatch = { id: p.id, signed: p.signed, signatureCount: p.signatureCount };
    this.emit({ id: p.id, signed, signatureCount: p.signatureCount + (signed ? 1 : -1) });
    // Not cancelled with the component: a signature on its way still counts.
    (signed ? this.api.sign(p.id) : this.api.withdraw(p.id)).subscribe({
      next: (r) => {
        this.busy.set(false);
        this.emit({
          id: p.id, signed: r.signed, signatureCount: r.signatureCount,
          displayStatus: r.displayStatus, nextMilestone: r.nextMilestone ?? null,
        });
        if (r.milestoneReached) this.toast.success(this.i18n.t('Your signature reached a community goal.'));
      },
      error: (err) => {
        this.busy.set(false);
        this.emit(before);
        const closed = err?.status === 409;
        const retryAt = quotaRetryAt(err);
        if (retryAt) this.toast.error(this.i18n.tf(QUOTA_SIGN, { time: retryTimeLabel(retryAt, this.i18n) }));
        else if (err?.status === 429) this.toast.error(this.i18n.t('Too many requests. Please try again later.'));
        else this.toast.error(this.i18n.t(closed ? 'This petition is closed for signatures.' : 'Could not update your signature.'));
        if ((closed || err?.status === 404) && !this.destroyed) this.stale.emit();
      },
    });
  }

  private emit(patch: PetitionPatch): void {
    if (!this.destroyed) this.changed.emit(patch);
  }
}
