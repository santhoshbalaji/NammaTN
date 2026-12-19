import { ChangeDetectionStrategy, Component, DestroyRef, computed, effect, inject, input, signal, untracked } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { LucideArrowUpRight, LucideBadgeCheck, LucideCheck, LucideCopy } from '@lucide/angular';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmInput } from '@spartan-ng/helm/input';
import { HlmTextarea } from '@spartan-ng/helm/textarea';
import type { Subscription } from 'rxjs';
import { I18nService } from '../../core/i18n/i18n.service';
import { Petition, PetitionService, PetitionX } from '../../core/petitions/petition.service';
import { X_LIMIT, X_LINK_WEIGHT, X_ROLE_LABELS, insertMention, removeMention, xWeightedLength } from '../../core/social/x-text';
import { DialogComponent } from '../../ui/dialog.component';
import { FilterTagComponent } from '../../ui/filter-tag.component';

interface Tag { handle: string; role: string; sourceUrl?: string; custom: boolean }

/**
 * "Post on X" for a petition that reached a NammaTN community goal: a button for signers and
 * the author (others are told to sign first) opening a dialog with the
 * pre-filled post, removable official tags and X's own composer. The citizen
 * posts from their own account; NammaTN never posts and records nothing.
 * Renders nothing while the server offers no draft.
 *
 *   <app-petition-x-dialog [petition]="p" />
 */
@Component({
  selector: 'app-petition-x-dialog',
  imports: [
    FormsModule, HlmButton, HlmInput, HlmTextarea, DialogComponent, FilterTagComponent,
    LucideArrowUpRight, LucideBadgeCheck, LucideCheck, LucideCopy,
  ],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    @if (draft()) {
      @if (petition().signed || petition().mine) {
        <button hlmBtn variant="outline" type="button" class="px-open" aria-haspopup="dialog" (click)="openDialog()">
          <span class="px-mark" aria-hidden="true">𝕏</span>{{ i18n.t('Post on X') }}
        </button>
      } @else {
        <p class="px-hint">{{ i18n.t('Sign to post this on X') }}</p>
      }
    }

    <ui-dialog [(open)]="open" [title]="i18n.t('Post on X')" [closeLabel]="i18n.t('Close')" size="lg"
      [description]="i18n.t('Post from your own X account. NammaTN never posts for you.')">
      @if (draft(); as d) {
        <div class="px-body">
          @if (tags().length) {
            <ul class="px-tags" [attr.aria-label]="i18n.t('Officials tagged in this post')">
              @for (r of tags(); track r.handle) {
                <li>
                  <ui-filter-tag [removeLabel]="i18n.t('Remove from this post:') + ' @' + r.handle" (remove)="removeTag(r.handle)">
                    <span class="px-role">{{ r.custom ? i18n.t('Added by you') : i18n.t(role(r.role)) }}</span>
                    <a class="px-handle" [href]="'https://x.com/' + r.handle" target="_blank" rel="noopener noreferrer">{{ '@' + r.handle }}</a>
                    @if (r.sourceUrl) {
                      <a class="px-source" [href]="r.sourceUrl" target="_blank" rel="noopener noreferrer"
                        [title]="i18n.t('Where this account is verified')" [attr.aria-label]="i18n.t('Where this account is verified')">
                        <svg lucideBadgeCheck class="h-3.5 w-3.5" aria-hidden="true"></svg>
                      </a>
                    }
                  </ui-filter-tag>
                </li>
              }
            </ul>
          }
          <form class="px-add" (ngSubmit)="addTag()">
            <label class="sr-only" for="px-add">{{ i18n.t('Add an official’s X handle') }}</label>
            <input id="px-add" hlmInput name="handle" [(ngModel)]="newHandle" [placeholder]="i18n.t('Add an official’s X handle')" autocomplete="off" maxlength="16" />
            <button hlmBtn variant="outline" type="submit">{{ i18n.t('Add') }}</button>
          </form>
          @if (tagError()) { <p class="px-error" role="alert">{{ i18n.t('An X handle has 1–15 letters, numbers or underscores.') }}</p> }
          @if (missing()) { <p class="px-fine">{{ i18n.t('No verified X account on record yet for:') }} {{ missing() }}</p> }

          <label class="sr-only" for="px-text">{{ i18n.t('Post text') }}</label>
          <textarea id="px-text" hlmTextarea rows="5" [ngModel]="text()" (ngModelChange)="text.set($event)" aria-describedby="px-count"></textarea>
          <div class="px-meta">
            <span id="px-count" [class.px-over]="over()">{{ weight() }}/{{ limit }}</span>
            <span class="px-link">+ {{ d.url }}</span>
          </div>
          @if (over()) { <p class="px-error" role="alert">{{ i18n.t('Shorten the post to 280 characters.') }}</p> }
          <p class="px-fine">{{ i18n.t('You post from your own account and are responsible for what you say. Keep it factual and leave out personal details. A post on X is not an official complaint or receipt.') }}</p>
        </div>
      }
      <div uiDialogFooter>
        <button hlmBtn variant="ghost" type="button" (click)="copy()">
          @if (copied()) { <svg lucideCheck class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Copied') }} }
          @else { <svg lucideCopy class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t('Copy text') }} }
        </button>
        @if (over()) {
          <button hlmBtn type="button" class="px-post" disabled>{{ i18n.t('Post on X') }}</button>
        } @else {
          <a hlmBtn class="px-post" [href]="intentUrl()" target="_blank" rel="noopener noreferrer">
            {{ i18n.t('Post on X') }}<svg lucideArrowUpRight class="h-4 w-4" aria-hidden="true"></svg>
          </a>
        }
      </div>
    </ui-dialog>
  `,
  styles: [`
    :host { display: contents; }
    .px-mark { font-weight: 800; }
    .px-hint { margin: 0; font-size: var(--ds-text-meta); color: var(--text-secondary); text-align: center; }
    .px-body { display: flex; flex-direction: column; gap: var(--ds-space-xs); min-width: 0; }
    .px-tags { display: flex; flex-wrap: wrap; gap: var(--ds-space-xs); margin: 0; padding: 0; list-style: none; }
    .px-tags li { display: inline-flex; min-width: 0; }
    .px-role { font-weight: 500; }
    .px-handle { color: var(--text-brand); text-decoration: none; font-weight: 700; }
    .px-source { display: inline-flex; color: var(--status-verified-fg); }
    .px-add { display: flex; gap: var(--ds-space-xs); align-items: center; }
    .px-add input { flex: 1; min-width: 0; }
    .px-meta { display: flex; justify-content: space-between; gap: var(--ds-space-xs); font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .px-link { min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
    .px-over { color: var(--status-critical-fg); font-weight: 700; }
    .px-error { margin: 0; font-size: var(--ds-text-meta); color: var(--status-critical-fg); }
    .px-fine { margin: 0; font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); color: var(--text-secondary); }
  `],
})
export class PetitionXDialogComponent {
  protected readonly i18n = inject(I18nService);
  private readonly api = inject(PetitionService);

  readonly petition = input.required<Petition>();

  readonly open = signal(false);
  readonly draft = signal<PetitionX['draft']>(null);
  readonly text = signal('');
  readonly tags = signal<Tag[]>([]);
  readonly missing = signal('');
  readonly tagError = signal(false);
  readonly copied = signal(false);
  newHandle = '';

  protected readonly limit = X_LIMIT;
  readonly weight = computed(() => xWeightedLength(this.text().trim()) + 1 + X_LINK_WEIGHT);
  protected readonly over = computed(() => this.weight() > X_LIMIT);
  /** X's composer with the text as edited; the link stays as the server wrote it. */
  readonly intentUrl = computed(() => {
    const d = this.draft();
    if (!d) return '';
    const url = new URL(d.intentUrl);
    url.searchParams.set('text', this.text().trim());
    return url.toString();
  });

  /** A new petition or language needs a new draft; signing alone does not. */
  private readonly key = computed(() => `${this.petition().id}|${this.i18n.lang()}`);
  private request?: Subscription;

  constructor() {
    effect(() => {
      this.key();
      untracked(() => {
        this.open.set(false);
        this.apply(null);
        this.load();
      });
    });
    inject(DestroyRef).onDestroy(() => this.request?.unsubscribe());
  }

  openDialog(): void {
    this.tagError.set(false);
    this.open.set(true);
    this.load(); // the signature count may have moved since the page loaded
  }

  private load(): void {
    this.request?.unsubscribe();
    this.request = this.api.xPost(this.petition().id, this.i18n.lang() === 'ta' ? 'ta' : 'en').subscribe({
      next: (x) => this.apply(x),
      error: () => undefined, // keep what is on screen, or offer nothing
    });
  }

  /** Edits survive a reload that brings back the same post. */
  private apply(x: PetitionX | null): void {
    const d = (x?.eligible && x.draft) || null;
    if (d?.text !== this.draft()?.text) {
      this.text.set(d?.text ?? '');
      this.tags.set((d?.recipients ?? []).filter((r) => !!r.handle).map((r) => ({ handle: r.handle!, role: r.role, sourceUrl: r.sourceUrl, custom: false })));
    }
    this.draft.set(d);
    this.missing.set((x?.missing ?? []).map((m) => m.label).join(' · '));
    if (!d) this.open.set(false);
  }

  protected role(role: string): string {
    return X_ROLE_LABELS[role] ?? role;
  }

  removeTag(handle: string): void {
    this.tags.update((ts) => ts.filter((t) => t.handle !== handle));
    this.text.update((t) => removeMention(t, handle));
  }

  addTag(): void {
    const handle = this.newHandle.trim().replace(/^@/, '');
    this.tagError.set(!!handle && !/^[A-Za-z0-9_]{1,15}$/.test(handle));
    if (!handle || this.tagError()) return;
    const existing = this.tags().map((t) => t.handle);
    if (!existing.some((h) => h.toLowerCase() === handle.toLowerCase())) {
      this.tags.update((ts) => [...ts, { handle, role: '', custom: true }]);
      this.text.update((t) => insertMention(t, handle, existing));
    }
    this.newHandle = '';
  }

  copy(): void {
    const d = this.draft();
    if (!d) return;
    void navigator.clipboard?.writeText(`${this.text().trim()} ${d.url}`).then(() => {
      this.copied.set(true);
      setTimeout(() => this.copied.set(false), 2000);
    });
  }
}
