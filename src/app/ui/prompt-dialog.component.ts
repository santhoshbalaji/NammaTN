import { ChangeDetectionStrategy, Component, booleanAttribute, computed, input, model, output, signal, effect } from '@angular/core';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmInput } from '@spartan-ng/helm/input';
import { HlmLabel } from '@spartan-ng/helm/label';
import { DialogComponent } from './dialog.component';

let nextId = 0;

/**
 * `ui-prompt-dialog` — a `ui-dialog` (helm dialog) holding one labelled
 * `hlmInput` and Cancel / Save buttons: the in-app replacement for
 * `window.prompt()`. Usually driven by `PromptService` through
 * `ui-feedback-outlet`; usable directly too:
 *
 *   <ui-prompt-dialog [(open)]="naming" [title]="i18n.t('Save this view')"
 *     [label]="i18n.t('View name')" (submitted)="save($event)" />
 *
 * Enter submits; Escape, the ✕ and a backdrop click cancel (`cancelled`).
 * Save is disabled while the (trimmed) value is empty unless `allowEmpty`.
 */
@Component({
  selector: 'ui-prompt-dialog',
  imports: [DialogComponent, HlmButton, HlmInput, HlmLabel],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-dialog [open]="open()" (openChange)="onOpenChange($event)" [title]="title()" [description]="message()" size="sm" [closeLabel]="cancelLabel()">
      <form class="ui-pr" (submit)="$event.preventDefault(); submit()">
        <label hlmLabel class="ui-pr-label" [for]="fieldId">{{ label() }}</label>
        <input hlmInput uiDialogAutofocus [id]="fieldId" type="text" autocomplete="off"
          [value]="value()" (input)="value.set($any($event.target).value)"
          [attr.placeholder]="placeholder() || null" [attr.maxlength]="maxLength() || null" />
        <div class="ui-pr-actions">
          <button hlmBtn variant="outline" type="button" (click)="cancel()">{{ cancelLabel() }}</button>
          <button hlmBtn type="submit" [disabled]="!canSubmit()">{{ confirmLabel() }}</button>
        </div>
      </form>
    </ui-dialog>
  `,
  styles: [`
    :host { display: contents; }
    .ui-pr { display: flex; flex-direction: column; gap: var(--ds-space-xs); }
    .ui-pr-label { font-size: var(--ds-text-label); font-weight: 600; color: var(--text-primary); }
    .ui-pr-actions { display: flex; justify-content: flex-end; gap: var(--ds-space-xs); margin-top: var(--ds-space-sm); }
  `],
})
export class PromptDialogComponent {
  readonly open = model(false);
  readonly title = input.required<string>();
  readonly message = input('');
  readonly label = input.required<string>();
  readonly placeholder = input('');
  readonly initial = input('');
  readonly confirmLabel = input('Save');
  readonly cancelLabel = input('Cancel');
  readonly maxLength = input<number | undefined>(undefined);
  readonly allowEmpty = input(false, { transform: booleanAttribute });

  /** The answer (untrimmed — `PromptService` trims). */
  readonly submitted = output<string>();
  readonly cancelled = output<void>();

  protected readonly fieldId = `ui-prompt-${nextId++}`;
  protected readonly value = signal('');
  protected readonly canSubmit = computed(() => this.allowEmpty() || this.value().trim().length > 0);
  private settled = false;

  constructor() {
    // Re-seed the field every time the dialog opens.
    effect(() => {
      if (this.open()) {
        this.value.set(this.initial());
        this.settled = false;
      }
    });
  }

  protected submit(): void {
    if (!this.canSubmit()) return;
    this.settled = true;
    this.submitted.emit(this.value());
    this.open.set(false);
  }

  protected cancel(): void {
    this.open.set(false);
    this.finishCancel();
  }

  protected onOpenChange(open: boolean): void {
    this.open.set(open);
    if (!open) this.finishCancel();
  }

  private finishCancel(): void {
    if (this.settled) return;
    this.settled = true;
    this.cancelled.emit();
  }
}
