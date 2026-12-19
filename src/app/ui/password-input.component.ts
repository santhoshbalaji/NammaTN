import { Component, forwardRef, inject, input, signal, ChangeDetectionStrategy } from '@angular/core';
import { ControlValueAccessor, NG_VALUE_ACCESSOR } from '@angular/forms';
import { LucideEye, LucideEyeOff } from '@lucide/angular';
import { I18nService } from '../core/i18n/i18n.service';

interface StrengthLevel { label: string; bars: number; color: string }

function measureStrength(val: string): StrengthLevel {
  if (!val) return { label: '', bars: 0, color: '' };
  let score = 0;
  if (val.length >= 8) score++;
  if (/[A-Z]/.test(val)) score++;
  if (/[0-9]/.test(val)) score++;
  if (/[^A-Za-z0-9]/.test(val)) score++;
  if (score <= 1) return { label: 'Weak',   bars: 1, color: 'bg-(--status-critical-fg)' };
  if (score <= 2) return { label: 'Medium', bars: 2, color: 'bg-(--status-pending-fg)'  };
  return            { label: 'Strong',  bars: 3, color: 'bg-(--status-resolved-fg)' };
}

@Component({
  selector: 'ui-password-input',
  imports: [LucideEye, LucideEyeOff],
  providers: [{ provide: NG_VALUE_ACCESSOR, useExisting: forwardRef(() => PasswordInputComponent), multi: true }],
  changeDetection: ChangeDetectionStrategy.Eager,
  template: `
    <div class="flex flex-col gap-1.5">
      <div class="relative">
        <input
          [id]="inputId()"
          [type]="visible() ? 'text' : 'password'"
          [value]="value()"
          [required]="required()"
          [autocomplete]="autocomplete()"
          (input)="onInput($event)"
          (blur)="onTouched()"
          class="block w-full rounded-lg border border-(--border-strong) bg-(--surface-card) py-2 pl-3 pr-10 text-sm text-(--text-primary) shadow-xs placeholder:text-(--text-muted) focus:border-(--border-focus) focus:outline-hidden focus:ring-0 focus:shadow-(--focus-ring) disabled:cursor-not-allowed disabled:bg-(--surface-muted)"
        />
        <button
          type="button"
          (click)="visible.set(!visible())"
          class="absolute right-1.5 top-1/2 grid size-7 -translate-y-1/2 place-items-center rounded-md text-(--text-muted) hover:bg-(--surface-hover) hover:text-(--text-secondary) focus-visible:outline-2 focus-visible:outline-(--border-focus)"
          [attr.aria-label]="visible() ? i18n.t('Hide password') : i18n.t('Show password')"
          [attr.aria-pressed]="visible()"
          [title]="visible() ? i18n.t('Hide password') : i18n.t('Show password')"
        >
          @if (visible()) {
            <svg lucideEyeOff class="h-4 w-4" aria-hidden="true"></svg>
          } @else {
            <svg lucideEye class="h-4 w-4" aria-hidden="true"></svg>
          }
        </button>
      </div>

      @if (feedback() && value()) {
        @let s = strength();
        <div class="flex items-center gap-2">
          <div class="flex gap-0.5">
            @for (b of [1,2,3]; track b) {
              <div class="h-1 w-8 rounded-full transition-colors {{ b <= s.bars ? s.color : 'bg-(--stone-200)' }}"></div>
            }
          </div>
          <span class="text-xs font-medium text-(--text-secondary)">{{ i18n.t(s.label) }}</span>
        </div>
      }
    </div>
  `,
})
export class PasswordInputComponent implements ControlValueAccessor {
  protected readonly i18n = inject(I18nService);
  inputId    = input('');
  feedback   = input(false);
  required   = input(false);
  autocomplete = input('current-password');

  value   = signal('');
  visible = signal(false);

  get strength(): () => StrengthLevel {
    return () => measureStrength(this.value());
  }

  private onChange: (v: string) => void = () => {};
  onTouched: () => void = () => {};

  writeValue(v: string): void { this.value.set(v ?? ''); }
  registerOnChange(fn: (v: string) => void): void { this.onChange = fn; }
  registerOnTouched(fn: () => void): void { this.onTouched = fn; }

  onInput(e: Event): void {
    const val = (e.target as HTMLInputElement).value;
    this.value.set(val);
    this.onChange(val);
  }
}
