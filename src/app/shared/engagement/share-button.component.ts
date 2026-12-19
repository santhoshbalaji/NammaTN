import { Component, OnDestroy, inject, input, signal, ChangeDetectionStrategy } from '@angular/core';
import { LucideShare2, LucideCheck, LucideLoaderCircle, LucideDownload, LucideLink, LucideX } from '@lucide/angular';
import { HlmButton } from '@spartan-ng/helm/button';
import { BrnDialogContent } from '@spartan-ng/brain/dialog';
import { HlmDialog, HlmDialogClose, HlmDialogContent, HlmDialogDescription, HlmDialogTitle } from '@spartan-ng/helm/dialog';
import { ShareCardService, ShareCardData } from '../../core/share/share-card.service';
import { I18nService } from '../../core/i18n/i18n.service';

/**
 * Previews the public issue image before the user shares or saves it. Link-only
 * callers keep the compact one-click copy behaviour.
 */
@Component({
  selector: 'app-share-button',
  imports: [HlmButton, HlmDialog, HlmDialogContent, HlmDialogTitle, HlmDialogDescription, HlmDialogClose, BrnDialogContent, LucideShare2, LucideCheck, LucideLoaderCircle, LucideDownload, LucideLink, LucideX],
  template: `
    <button hlmBtn variant="outline" type="button" class="share-btn" (click)="onClick()" [attr.aria-haspopup]="card() ? 'dialog' : null">
      @if (copied()) {
        <svg lucideCheck class="h-4 w-4" aria-hidden="true"></svg> <span>{{ i18n.t('Link copied') }}</span>
      } @else {
        <svg lucideShare2 class="h-4 w-4" aria-hidden="true"></svg> <span>{{ i18n.t('Share') }}</span>
      }
    </button>

    <!-- helm dialog (brain BrnDialog over the CDK dialog): focus trap, Escape,
         backdrop click, scroll lock and focus return come from brain. -->
    <hlm-dialog [state]="open() ? 'open' : 'closed'" autoFocus=".sd" (closed)="close()">
      <hlm-dialog-content *brnDialogContent="let ctx" class="sd" [showCloseButton]="false">
          <header class="sd-head">
            <div class="sd-brand-lockup">
              <img src="/assets/logo/logo-mark.svg?v=cs1" alt="" aria-hidden="true" />
              <span><strong>NammaTN</strong><small>{{ recordLabel() }}</small></span>
            </div>
            <button hlmBtn variant="ghost" size="icon" type="button" class="sd-close" hlmDialogClose [attr.aria-label]="i18n.t('Close')">
              <svg lucideX class="h-5 w-5" aria-hidden="true"></svg>
            </button>
          </header>

          <div class="sd-body">
            <div class="sd-preview-panel">
              <div class="sd-preview-meta">
                <span>{{ i18n.t('Image preview') }}</span>
                <span>1080 × 1350 · PNG</span>
              </div>
              <div class="sd-preview">
                @if (generating()) {
                  <div class="sd-loading" role="status">
                    <svg lucideLoaderCircle class="h-6 w-6 animate-spin" aria-hidden="true"></svg>
                    <span>{{ i18n.t('Building image…') }}</span>
                  </div>
                } @else if (previewUrl()) {
                  <img [src]="previewUrl()" [alt]="i18n.t('Shareable issue card')" />
                } @else {
                  <p class="sd-noimg">{{ i18n.t("Couldn't build the image — you can still copy the link below.") }}</p>
                }
              </div>
            </div>

            <div class="sd-controls">
              <p class="sd-record-label">{{ recordLabel() }}</p>
              <h2 hlmDialogTitle class="sd-title">{{ i18n.t('Share this issue') }}</h2>
              <p hlmDialogDescription class="sd-description">
                {{ i18n.t('Share the image now, save it for later, or copy the public link.') }}
              </p>

              <div class="sd-route-note">
                <span class="sd-route-dot" aria-hidden="true"></span>
                <span>
                  <strong>{{ i18n.t('Not officially routed') }}</strong>
                  <small>{{ i18n.t('NammaTN has not sent this issue to any department or representative.') }}</small>
                </span>
              </div>

              <div class="sd-actions">
                @if (nativeShareAvailable()) {
                  <button hlmBtn type="button" class="sd-btn primary" (click)="nativeShare()" [disabled]="generating()">
                    <svg lucideShare2 class="h-4 w-4" aria-hidden="true"></svg>
                    {{ i18n.t('Share image') }}
                  </button>
                }
                <button
                  hlmBtn
                  [variant]="nativeShareAvailable() ? 'outline' : 'default'"
                  type="button"
                  class="sd-btn"
                  [class.primary]="!nativeShareAvailable()"
                  (click)="downloadImage()"
                  [disabled]="generating() || !blob"
                >
                  @if (saved()) {
                    <svg lucideCheck class="h-4 w-4" aria-hidden="true"></svg> {{ i18n.t('Image saved') }}
                  } @else {
                    <svg lucideDownload class="h-4 w-4" aria-hidden="true"></svg> {{ i18n.t('Save PNG') }}
                  }
                </button>
                <button hlmBtn variant="ghost" type="button" class="sd-btn quiet" (click)="copyLink()">
                  @if (copied()) {
                    <svg lucideCheck class="h-4 w-4" aria-hidden="true"></svg> {{ i18n.t('Issue link copied') }}
                  } @else {
                    <svg lucideLink class="h-4 w-4" aria-hidden="true"></svg> {{ i18n.t('Copy issue link') }}
                  }
                </button>
              </div>

              <p class="sd-status" aria-live="polite">{{ feedback() }}</p>
            </div>
          </div>
      </hlm-dialog-content>
    </hlm-dialog>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [
    `
      /* helm outline button at the issue engagement-bar geometry (same as the
         follow / report buttons beside it). Unlayered: beats helm's sizes. */
      .share-btn {
        height: auto;
        gap: var(--ds-space-xs);
        padding: var(--ds-space-xs) var(--ds-space-md);
        border: 1px solid var(--border-strong);
        border-radius: var(--ds-radius-md);
        background: var(--surface-card);
        color: var(--text-secondary);
        font-size: var(--ds-text-label);
        font-weight: 600;
      }
      .share-btn:hover { background: var(--surface-hover); color: var(--text-primary); }
      .share-btn:focus-visible, .sd button:focus-visible { outline: 2px solid var(--border-focus); outline-offset: 3px; }


      /* The panel: unlayered component CSS beats the helm content utilities. */
      .sd {
        position: relative;
        display: block;
        gap: 0;
        width: min(58rem, calc(100vw - 2.5rem));
        max-width: none;
        max-height: min(92dvh, 52rem);
        margin: 0;
        padding: 0;
        overflow: hidden;
        border: 1px solid var(--border-default);
        border-radius: 1.35rem;
        background: var(--surface-raised);
        box-shadow: var(--shadow-xl);
        color: var(--text-primary);
      }
      .sd:focus { outline: none; }
      .sd-head {
        display: flex;
        align-items: center;
        justify-content: space-between;
        min-height: 4.25rem;
        padding: 0.75rem 1rem 0.75rem 1.25rem;
        border-bottom: 1px solid var(--border-default);
      }
      .sd-brand-lockup { display: flex; align-items: center; gap: 0.65rem; }
      .sd-brand-lockup > span:last-child { display: flex; flex-direction: column; line-height: 1.08; }
      .sd-brand-lockup strong { font-size: 0.86rem; letter-spacing: -0.01em; }
      .sd-brand-lockup small { margin-top: 0.24rem; color: var(--text-muted); font-size: 0.66rem; font-weight: 700; }
      .sd-brand-lockup img {
        display: block;
        width: 2.15rem;
        height: 2.15rem;
      }
      .sd-close {
        width: 2.65rem;
        height: 2.65rem;
        border-radius: var(--ds-radius-md);
        color: var(--text-secondary);
      }
      .sd-close:hover { background: var(--surface-hover); color: var(--text-primary); }

      .sd-body { display: grid; grid-template-columns: minmax(21rem, 0.94fr) minmax(22rem, 1fr); min-height: 0; }
      .sd-preview-panel {
        min-height: 0;
        padding: 1.25rem 1.5rem 1.5rem;
        overflow: auto;
        background:
          radial-gradient(circle at 18% 12%, color-mix(in srgb, var(--civic) 16%, transparent), transparent 32%),
          linear-gradient(145deg, var(--stone-900), var(--stone-950));
      }
      .sd-preview-meta {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: 1rem;
        margin-bottom: 0.85rem;
        color: var(--stone-300);
        font-size: 0.65rem;
        font-weight: 750;
        letter-spacing: 0.035em;
      }
      .sd-preview-meta span:last-child { color: var(--stone-400); font-variant-numeric: tabular-nums; }
      .sd-preview {
        display: grid;
        min-height: 27rem;
        place-items: center;
      }
      .sd-preview img {
        display: block;
        width: auto;
        max-width: 100%;
        max-height: calc(min(92dvh, 52rem) - 9rem);
        aspect-ratio: 4 / 5;
        border-radius: 0.55rem;
        box-shadow: 0 1.4rem 3rem rgba(0, 0, 0, 0.32);
      }
      .sd-loading { display: flex; align-items: center; gap: 0.6rem; color: var(--text-inverse); font-size: 0.9rem; font-weight: 650; }
      .sd-noimg { max-width: 18rem; color: var(--stone-200); font-size: 0.88rem; line-height: 1.55; text-align: center; }

      .sd-controls {
        display: flex;
        min-height: 0;
        flex-direction: column;
        justify-content: center;
        padding: clamp(1.75rem, 3vw, 2.65rem);
        overflow: auto;
      }
      .sd-record-label {
        width: fit-content;
        margin: 0 0 0.7rem;
        padding: 0.28rem 0.55rem;
        border-radius: 999px;
        background: var(--brand-soft);
        color: var(--brand);
        font-size: 0.66rem;
        font-weight: 800;
        letter-spacing: 0.04em;
      }
      .sd-title { margin: 0; font-size: clamp(1.45rem, 2.5vw, 2rem); font-weight: 700; line-height: 1.14; letter-spacing: -0.035em; color: var(--text-primary); }
      .sd-description { margin: 0.75rem 0 1.35rem; font-weight: 400; color: var(--text-secondary); font-size: 0.91rem; line-height: 1.55; }
      .sd-route-note {
        display: flex;
        align-items: flex-start;
        gap: 0.7rem;
        padding-top: 1rem;
        border-top: 1px solid var(--border-default);
      }
      .sd-route-dot {
        flex: 0 0 auto;
        width: 0.55rem;
        height: 0.55rem;
        margin-top: 0.28rem;
        border: 2px solid var(--civic-mid);
        border-radius: 50%;
        box-shadow: 0 0 0 3px var(--civic-soft);
      }
      .sd-route-note > span:last-child { display: flex; flex-direction: column; gap: 0.25rem; }
      .sd-route-note strong { color: var(--text-primary); font-size: 0.76rem; }
      .sd-route-note small { color: var(--text-muted); font-size: 0.72rem; line-height: 1.5; }
      .sd-actions { display: grid; grid-template-columns: 1fr 1fr; gap: 0.62rem; margin-top: 1.35rem; }
      /* helm buttons at the dialog's larger geometry. */
      .sd-btn { min-height: 2.85rem; height: auto; padding: 0.68rem 0.9rem; border-radius: 0.72rem; font-size: 0.84rem; font-weight: 750; }
      .sd-btn.primary { grid-column: 1 / -1; }
      .sd-btn.quiet { color: var(--text-brand); }
      .sd-btn:disabled { cursor: wait; }
      .sd-status { min-height: 1.2rem; margin: 0.65rem 0 0; color: var(--text-muted); font-size: 0.74rem; text-align: center; }

      @media (max-width: 760px) {
        /* Bottom sheet: pin the CDK pane to the bottom edge, full width. */
        ::ng-deep .cdk-global-overlay-wrapper:has(.sd) { align-items: flex-end !important; }
        ::ng-deep .cdk-overlay-pane:has(> .cdk-dialog-container .sd) { margin: 0 !important; width: 100%; }
        .sd { width: 100vw; max-height: 96dvh; overflow: auto; border-width: 1px 0 0; border-radius: 1.15rem 1.15rem 0 0; }
        .sd-head { position: sticky; top: 0; z-index: 2; background: var(--surface-raised); }
        .sd-body { display: block; }
        .sd-preview-panel { padding: 1rem; overflow: visible; }
        .sd-preview { min-height: 13rem; }
        .sd-preview img { max-height: 37dvh; }
        .sd-controls { padding: 1.35rem; overflow: visible; }
      }

      @media (max-width: 420px) {
        .sd-head { min-height: 3.8rem; padding-left: 0.9rem; }
        .sd-brand-lockup small { display: none; }
        .sd-preview-panel { padding: 0.75rem 0.9rem 0.9rem; }
        .sd-controls { padding: 1.15rem; }
        .sd-actions { grid-template-columns: 1fr; }
        .sd-btn.primary { grid-column: auto; }
      }

    `
  ]
})
export class ShareButtonComponent implements OnDestroy {
  private readonly cards = inject(ShareCardService);
  readonly i18n = inject(I18nService);

  readonly url = input<string>('');
  readonly title = input<string>('NammaTN');
  readonly text = input<string>('');
  readonly card = input<ShareCardData | null>(null);

  readonly open = signal(false);
  readonly generating = signal(false);
  readonly previewUrl = signal<string | null>(null);
  readonly copied = signal(false);
  readonly saved = signal(false);
  readonly feedback = signal('');
  readonly nativeShareAvailable = signal(false);
  blob: Blob | null = null;

  private generationId = 0;
  private feedbackTimer: ReturnType<typeof setTimeout> | undefined;

  private absUrl(): string {
    const value = this.url();
    if (/^https?:\/\//i.test(value)) return value;
    const origin = typeof location === 'undefined' ? '' : location.origin;
    return `${origin}${value.startsWith('/') ? value : `/${value}`}`;
  }

  onClick(): void {
    if (!this.card()) {
      void this.copyLink();
      return;
    }
    this.resetFeedback();
    this.open.set(true);
    void this.generate();
  }

  private async generate(): Promise<void> {
    const run = ++this.generationId;
    this.generating.set(true);
    this.blob = null;
    this.nativeShareAvailable.set(false);
    this.revokePreview();
    try {
      const blob = await this.cards.generate({ ...(this.card() as ShareCardData), url: this.absUrl() });
      if (run !== this.generationId || !this.open()) return;
      this.blob = blob;
      this.nativeShareAvailable.set(this.supportsFileShare(blob));
      this.previewUrl.set(blob ? URL.createObjectURL(blob) : null);
    } catch {
      if (run === this.generationId) this.previewUrl.set(null);
    } finally {
      if (run === this.generationId) this.generating.set(false);
    }
  }

  async nativeShare(): Promise<void> {
    if (!this.blob || !this.nativeShareAvailable()) return;
    const nav = navigator as Navigator & { share: (data: ShareData) => Promise<void> };
    const file = new File([this.blob], this.fileName(), { type: 'image/png' });
    const shareText = [this.text(), this.absUrl()].filter(Boolean).join('\n');
    try {
      await nav.share({ files: [file], title: this.title(), text: shareText });
      this.announce(this.i18n.t('The image was shared.'));
    } catch {
      // The share sheet may be cancelled; keep the dialog and preview intact.
    }
  }

  downloadImage(): void {
    if (!this.blob || typeof document === 'undefined') return;
    const objectUrl = URL.createObjectURL(this.blob);
    const anchor = document.createElement('a');
    anchor.href = objectUrl;
    anchor.download = this.fileName();
    document.body.appendChild(anchor);
    anchor.click();
    anchor.remove();
    setTimeout(() => URL.revokeObjectURL(objectUrl), 1000);
    this.saved.set(true);
    this.announce(this.i18n.t('The share image was saved.'));
  }

  async copyLink(): Promise<void> {
    try {
      const value = this.absUrl();
      if (typeof navigator !== 'undefined' && navigator.clipboard?.writeText) {
        await navigator.clipboard.writeText(value);
      } else if (!this.copyFallback(value)) {
        throw new Error('Clipboard unavailable');
      }
      this.copied.set(true);
      this.announce(this.i18n.t('The issue link was copied.'));
    } catch {
      this.announce(this.i18n.t("Couldn't copy the issue link. Please copy it from the address bar."));
    }
  }

  /** Brain reports every close (Escape, backdrop, the ✕). */
  close(): void {
    if (!this.open()) return;
    this.generationId++;
    this.open.set(false);
    this.generating.set(false);
    this.revokePreview();
    this.blob = null;
    this.nativeShareAvailable.set(false);
    this.resetFeedback();
  }

  ngOnDestroy(): void {
    this.generationId++;
    this.revokePreview();
    if (this.feedbackTimer) clearTimeout(this.feedbackTimer);
  }

  recordLabel(): string {
    const issueId = this.card()?.issueId;
    return issueId !== undefined && issueId !== null
      ? `${this.i18n.t('Issue')} #${issueId}`
      : this.i18n.t('Public issue');
  }

  private fileName(): string {
    const issueId = this.absUrl().match(/\/issues\/(\d+)/)?.[1];
    if (issueId) return `nammatn-issue-${issueId}.png`;
    const slug = this.title()
      .toLowerCase()
      .replace(/[^a-z0-9]+/g, '-')
      .replace(/^-|-$/g, '')
      .slice(0, 42);
    return `nammatn-${slug || 'public-issue'}.png`;
  }

  private announce(message: string): void {
    if (this.feedbackTimer) clearTimeout(this.feedbackTimer);
    this.feedback.set(message);
    this.feedbackTimer = setTimeout(() => {
      this.feedback.set('');
      this.copied.set(false);
      this.saved.set(false);
    }, 2600);
  }

  private resetFeedback(): void {
    if (this.feedbackTimer) clearTimeout(this.feedbackTimer);
    this.feedbackTimer = undefined;
    this.feedback.set('');
    this.copied.set(false);
    this.saved.set(false);
  }

  private copyFallback(value: string): boolean {
    if (typeof document === 'undefined') return false;
    const input = document.createElement('textarea');
    input.value = value;
    input.style.position = 'fixed';
    input.style.opacity = '0';
    document.body.appendChild(input);
    input.select();
    const copied = document.execCommand('copy');
    input.remove();
    return copied;
  }

  private supportsFileShare(blob: Blob | null): boolean {
    if (!blob || typeof navigator === 'undefined' || typeof File === 'undefined') return false;
    const nav = navigator as Navigator & { canShare?: (data: ShareData) => boolean; share?: (data: ShareData) => Promise<void> };
    if (!nav.share || !nav.canShare) return false;
    try {
      const file = new File([blob], this.fileName(), { type: 'image/png' });
      return nav.canShare({ files: [file] });
    } catch {
      return false;
    }
  }

  private revokePreview(): void {
    const value = this.previewUrl();
    if (value) URL.revokeObjectURL(value);
    this.previewUrl.set(null);
  }
}
