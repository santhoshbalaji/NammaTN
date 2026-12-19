import { ChangeDetectionStrategy, Component, OnInit, inject, signal } from '@angular/core';
import { LucideLoaderCircle, LucideUserX, LucideShieldOff } from '@lucide/angular';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmSpinner } from '@spartan-ng/helm/spinner';
import { I18nService } from '../../core/i18n/i18n.service';
import { ModerationService } from '../../core/moderation/moderation.service';

/**
 * "Blocked accounts" management card (Apple Guideline 1.2 / Google Play UGC
 * policy). Lists the ids the signed-in user has blocked and lets them undo any
 * block. Embedded in the Profile page beside the DPDP data-rights controls.
 *
 * Because reports on NammaTN are anonymous by design, most content surfaces
 * never expose an author id — so this screen is the primary, always-available
 * place a user manages the block feature, keeping it reviewable end-to-end.
 *
 * Feedback is announced through an `aria-live` status region; the destructive
 * nature here is mild (unblock), so no extra confirm step is needed.
 */
@Component({
  selector: 'app-blocked-accounts',
  imports: [HlmButton, HlmSpinner, LucideLoaderCircle, LucideUserX, LucideShieldOff],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <section class="ba-card" aria-labelledby="ba-heading">
      <h2 id="ba-heading" class="ba-title">
        <svg lucideShieldOff class="h-5 w-5" aria-hidden="true"></svg>
        {{ i18n.t('Blocked accounts') }}
      </h2>
      <p class="ba-intro">
        {{ i18n.t('People you block can no longer appear in your feeds. You can unblock them any time.') }}
      </p>

      @if (loading()) {
        <div class="ba-loading">
          <svg lucideLoaderCircle class="h-4 w-4 animate-spin" aria-hidden="true"></svg>
          {{ i18n.t('Loading…') }}
        </div>
      } @else if (loadError()) {
        <p class="ba-empty ba-empty--error">
          {{ i18n.t('Could not load your blocked accounts. Please try again.') }}
        </p>
      } @else if (blocked().length === 0) {
        <p class="ba-empty">{{ i18n.t("You haven't blocked anyone.") }}</p>
      } @else {
        <ul class="ba-list">
          @for (id of blocked(); track id) {
            <li class="ba-row">
              <span class="ba-id">
                <svg lucideUserX class="h-4 w-4" aria-hidden="true"></svg>
                {{ id }}
              </span>
              <button
                hlmBtn
                variant="outline"
                size="sm"
                type="button"
                class="ba-unblock"
                (click)="unblock(id)"
                [disabled]="pending().has(id)"
              >
                @if (pending().has(id)) {
                  <hlm-spinner class="h-4 w-4" aria-hidden="true" />
                  {{ i18n.t('Unblocking…') }}
                } @else {
                  {{ i18n.t('Unblock') }}
                }
              </button>
            </li>
          }
        </ul>
      }

      <p class="ba-status" [class.ba-status--error]="isError()" role="status" aria-live="polite">
        {{ status() }}
      </p>
    </section>
  `,
  styles: [
    `
      /* Tokens only: the /profile card look (helm card radius/shadow scale). */
      .ba-card {
        background: var(--surface-card); border: 1px solid var(--border-default);
        border-radius: var(--ds-radius-lg); padding: var(--ds-space-lg); box-shadow: var(--ds-shadow-xs);
      }
      .ba-title {
        display: flex; align-items: center; gap: var(--ds-space-xs); margin: 0 0 var(--ds-space-xs);
        font-size: var(--ds-text-section-title); font-weight: var(--ds-text-section-title-weight);
        line-height: var(--ds-text-section-title-leading); color: var(--text-primary);
      }
      .ba-title svg { color: var(--text-brand); }
      .ba-intro { margin: 0 0 var(--ds-space-md); font-size: var(--ds-text-body); line-height: var(--ds-text-body-leading); color: var(--text-secondary); }
      .ba-loading { display: flex; align-items: center; gap: var(--ds-space-xs); font-size: var(--ds-text-body); color: var(--text-secondary); }
      .ba-empty { margin: 0; font-size: var(--ds-text-body); color: var(--text-secondary); }
      .ba-empty--error { color: var(--status-critical-fg); }
      .ba-list { list-style: none; margin: 0; padding: 0; display: flex; flex-direction: column; gap: var(--ds-space-xs); }
      .ba-row {
        display: flex; align-items: center; justify-content: space-between; gap: var(--ds-space-md);
        padding: var(--ds-space-xs) var(--ds-space-sm); border: 1px solid var(--border-soft);
        border-radius: var(--ds-radius-md); background: var(--surface-muted);
      }
      .ba-id {
        display: inline-flex; align-items: center; gap: var(--ds-space-xs); overflow-wrap: anywhere;
        font-size: var(--ds-text-body); font-weight: 600; color: var(--text-primary);
      }
      .ba-id svg { color: var(--text-secondary); flex-shrink: 0; }
      .ba-unblock { flex-shrink: 0; }
      .ba-status { margin: var(--ds-space-sm) 0 0; font-size: var(--ds-text-meta); font-weight: 600; color: var(--status-resolved-fg); }
      .ba-status:empty { margin: 0; }
      .ba-status--error { color: var(--status-critical-fg); }
    `,
  ],
})
export class BlockedAccountsComponent implements OnInit {
  private readonly moderation = inject(ModerationService);
  readonly i18n = inject(I18nService);

  readonly loading = signal(true);
  readonly loadError = signal(false);
  readonly blocked = signal<string[]>([]);
  readonly pending = signal<Set<string>>(new Set());
  readonly status = signal('');
  readonly isError = signal(false);

  ngOnInit(): void {
    this.load();
  }

  load(): void {
    this.loading.set(true);
    this.loadError.set(false);
    this.moderation.listMyBlocks().subscribe({
      next: (res) => {
        this.blocked.set(res.blockedUserIds ?? []);
        this.loading.set(false);
      },
      error: () => {
        this.loadError.set(true);
        this.loading.set(false);
      },
    });
  }

  unblock(id: string): void {
    if (this.pending().has(id)) return;
    this.pending.update((s) => new Set(s).add(id));
    this.setStatus('', false);
    this.moderation.unblockUser(id).subscribe({
      next: () => {
        this.blocked.update((ids) => ids.filter((x) => x !== id));
        this.clearPending(id);
        this.setStatus(this.i18n.t('Account unblocked.'), false);
      },
      error: () => {
        this.clearPending(id);
        this.setStatus(this.i18n.t('Could not unblock. Please try again.'), true);
      },
    });
  }

  private clearPending(id: string): void {
    this.pending.update((s) => {
      const next = new Set(s);
      next.delete(id);
      return next;
    });
  }

  private setStatus(msg: string, error: boolean): void {
    this.isError.set(error);
    this.status.set(msg);
  }
}
