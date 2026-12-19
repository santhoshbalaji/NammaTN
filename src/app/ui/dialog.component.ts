import {
  Component,
  ElementRef,
  Injector,
  afterNextRender,
  computed,
  effect,
  inject,
  input,
  model,
  output,
  untracked,
  viewChild,
} from '@angular/core';
import { LucideX } from '@lucide/angular';
import { BrnDialogContent } from '@spartan-ng/brain/dialog';
import {
  HlmDialog,
  HlmDialogClose,
  HlmDialogContent,
  HlmDialogDescription,
  HlmDialogTitle,
} from '@spartan-ng/helm/dialog';

/**
 * Token-styled modal dialog with projected content — the general-purpose
 * sibling of `ui-confirm-dialog`. Built on spartan's helm dialog (brain
 * `BrnDialog` over the CDK dialog): rendered in the CDK overlay, WAI-ARIA
 * `role="dialog"` + `aria-modal`, labelled/described by its title/description
 * (brain wires the ids); Escape, the close button and a backdrop click all
 * close it; focus moves into the dialog on open (the dialog itself, or an
 * element marked `uiDialogAutofocus`), is trapped inside it, and returns to
 * the opener on close; the page behind does not scroll. On phones it becomes
 * a bottom sheet.
 *
 *   <ui-dialog [(open)]="shareOpen" [title]="i18n.t('Post on X')" size="lg">
 *     …content…
 *     <div uiDialogFooter>…buttons…</div>
 *   </ui-dialog>
 */
@Component({
  selector: 'ui-dialog',
  imports: [
    LucideX,
    HlmDialog,
    HlmDialogContent,
    HlmDialogTitle,
    HlmDialogDescription,
    HlmDialogClose,
    BrnDialogContent,
  ],
  template: `
    <hlm-dialog
      [state]="state()"
      autoFocus=".ui-dlg"
      (closed)="onClosed()"
    >
      <hlm-dialog-content
        *brnDialogContent="let ctx"
        #panel
        class="ui-dlg"
        [class.sm]="size() === 'sm'"
        [class.lg]="size() === 'lg'"
        [showCloseButton]="false"
      >
        <header class="ui-dlg-head">
          <div class="ui-dlg-titles">
            <h2 hlmDialogTitle>{{ title() }}</h2>
            @if (description()) { <p hlmDialogDescription>{{ description() }}</p> }
          </div>
          <button type="button" hlmDialogClose class="ui-dlg-close" [attr.aria-label]="closeLabel()">
            <svg lucideX class="h-4 w-4"></svg>
          </button>
        </header>
        <div class="ui-dlg-body"><ng-content /></div>
        <ng-content select="[uiDialogFooter]" />
      </hlm-dialog-content>
    </hlm-dialog>
  `,
  styles: [`
    /* No box of its own: the dialog renders in the CDK overlay. */
    :host { display: contents; }
    /* The panel. Unlayered component CSS beats the helm content utilities. */
    .ui-dlg {
      position: relative; display: flex; flex-direction: column; gap: 0; padding: 0; margin: 0;
      width: min(34rem, calc(100vw - 2rem)); max-width: none; max-height: min(88vh, 52rem);
      border: 1px solid var(--border-default); border-radius: 0.9rem; background: var(--surface-card); color: var(--text-primary);
      font-size: 1rem; line-height: 1.5; box-shadow: var(--shadow-lg, 0 20px 40px rgb(0 0 0 / 0.2)); outline: none;
      animation: ui-dlg-rise 140ms ease-out;
    }
    .ui-dlg.sm { width: min(24rem, calc(100vw - 2rem)); }
    .ui-dlg.lg { width: min(44rem, calc(100vw - 2rem)); }
    .ui-dlg-head { display: flex; align-items: flex-start; gap: 0.75rem; padding: 1rem 1.1rem 0.75rem; border-bottom: 1px solid var(--border-soft); }
    .ui-dlg-titles { flex: 1; min-width: 0; }
    .ui-dlg-titles h2 { margin: 0; font-size: 1rem; font-weight: 700; line-height: inherit; }
    .ui-dlg-titles p { margin: 0.2rem 0 0; font-size: 0.8rem; line-height: 1.5; color: var(--text-secondary); }
    .ui-dlg-close {
      flex: none; display: grid; place-items: center; width: 2rem; height: 2rem; border: 0; border-radius: 0.5rem;
      background: none; color: var(--text-muted); cursor: pointer;
    }
    .ui-dlg-close:hover { background: var(--surface-hover); color: var(--text-primary); }
    .ui-dlg-close:focus-visible { outline: 2px solid var(--border-focus); outline-offset: 2px; }
    .ui-dlg-body { flex: 1; min-height: 0; overflow-y: auto; overscroll-behavior: contain; padding: 1rem 1.1rem 1.1rem; }
    .ui-dlg ::ng-deep [uiDialogFooter] {
      display: flex; flex-wrap: wrap; gap: 0.5rem; justify-content: flex-end; align-items: center;
      padding: 0.75rem 1.1rem; border-top: 1px solid var(--border-soft); background: var(--surface-card); border-radius: 0 0 0.9rem 0.9rem;
    }
    @media (max-width: 600px) {
      /* Bottom sheet: pin the CDK pane to the bottom edge, full width. */
      ::ng-deep .cdk-global-overlay-wrapper:has(.ui-dlg) { align-items: flex-end !important; }
      ::ng-deep .cdk-overlay-pane:has(> .cdk-dialog-container .ui-dlg) { margin: 0 !important; width: 100%; }
      .ui-dlg, .ui-dlg.sm, .ui-dlg.lg { width: 100vw; max-height: 92vh; border-radius: 1rem 1rem 0 0; border-bottom: 0; }
      .ui-dlg ::ng-deep [uiDialogFooter] { border-radius: 0; padding-bottom: max(0.75rem, env(safe-area-inset-bottom)); }
    }
    @keyframes ui-dlg-rise { from { opacity: 0; transform: translateY(0.5rem); } }
    @media (prefers-reduced-motion: reduce) { .ui-dlg { animation: none; } }
  `],
})
export class DialogComponent {
  /** Two-way visibility. */
  readonly open = model(false);
  readonly title = input.required<string>();
  readonly description = input('');
  readonly size = input<'sm' | 'md' | 'lg'>('md');
  readonly closeLabel = input('Close');
  /** Emitted whenever the dialog closes (Escape, backdrop, close button). */
  readonly closed = output<void>();

  protected readonly state = computed(() => (this.open() ? 'open' : 'closed'));
  private readonly panel = viewChild('panel', { read: ElementRef });
  private readonly injector = inject(Injector);

  constructor() {
    // An element marked [uiDialogAutofocus] takes focus once the content is
    // rendered; otherwise brain/CDK focus the panel itself (autoFocus=".ui-dlg").
    effect(() => {
      const panel = this.panel()?.nativeElement as HTMLElement | undefined;
      if (!this.open() || !panel) return;
      untracked(() =>
        afterNextRender(
          () => panel.querySelector<HTMLElement>('[uiDialogAutofocus]')?.focus({ preventScroll: true }),
          { injector: this.injector },
        ),
      );
    });
  }

  close(): void {
    if (!this.open()) return;
    this.open.set(false);
    this.closed.emit();
  }

  /** Brain reports every close (Escape, backdrop, close button, [open]=false). */
  protected onClosed(): void {
    const wasOpen = this.open();
    this.open.set(false);
    if (wasOpen) this.closed.emit();
  }
}
