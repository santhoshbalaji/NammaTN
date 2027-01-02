import { isPlatformBrowser } from '@angular/common';
import { ChangeDetectionStrategy, Component, ElementRef, Injector, PLATFORM_ID, afterNextRender, computed, inject, input, output, signal, viewChild, type OnInit } from '@angular/core';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmCard } from '@spartan-ng/helm/card';
import { HlmCheckbox } from '@spartan-ng/helm/checkbox';
import { HlmLabel } from '@spartan-ng/helm/label';
import { HlmProgressImports } from '@spartan-ng/helm/progress';
import { HlmRadio, HlmRadioGroup, HlmRadioIndicator } from '@spartan-ng/helm/radio-group';
import { LucideChevronDown } from '@lucide/angular';
import { type Answers, NONE, asked, offered, tidy } from '../../core/benefits/benefit-match';
import type { BenefitOption, BenefitQuestion } from '../../core/benefits/benefits.models';
import { BenefitsService } from '../../core/benefits/benefits.service';
import { localText } from '../../shared/area/dam-text';
import { InputDirective } from '../../ui/input.directive';
import { injectBenefitsI18n } from './benefits.i18n';

/** The finder's questions, one at a time. Each can be skipped; the answers go to `BenefitsService` only. */
@Component({
  selector: 'app-benefit-questions',
  imports: [HlmButton, HlmCard, HlmCheckbox, HlmLabel, HlmProgressImports, HlmRadio, HlmRadioGroup, HlmRadioIndicator, InputDirective, LucideChevronDown],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    @if (question(); as q) {
      <form hlmCard class="quiz" (submit)="$event.preventDefault(); next()">
        <p class="count" id="bq-count">{{ i18n.tf('Question {n} of {total}', { n: at() + 1, total: shown().length }) }}</p>
        <hlm-progress [value]="(100 * (at() + 1)) / shown().length" aria-labelledby="bq-count"><hlm-progress-indicator /></hlm-progress>
        <h2 class="ask" id="bq-ask" tabindex="-1" #heading>{{ text(q.label) }}</h2>
        @if (q.help) { <p class="help" id="bq-help">{{ text(q.help) }}</p> }
        @switch (q.type) {
          @case ('number') {
            <label hlmLabel for="bq-age">{{ i18n.t('Age in years') }}</label>
            <input hlmInput id="bq-age" class="age" type="text" inputmode="numeric" maxlength="3" autocomplete="off" [value]="picked()[0] ?? ''"
              [attr.aria-invalid]="bad() || null" [attr.aria-describedby]="bad() ? 'bq-bad' : null" (input)="type($any($event.target).value)" />
            @if (bad()) { <p class="bad" id="bq-bad" role="alert">{{ i18n.t('Enter an age from 0 to 120.') }}</p> }
          }
          @case ('one') {
            <hlm-radio-group class="opts" [value]="picked()[0] ?? null" (valueChange)="choose($any($event))" aria-labelledby="bq-ask" [attr.aria-describedby]="q.help ? 'bq-help' : null">
              @for (o of options(); track o) {
                <label class="opt" [class.is-on]="picked().includes(o.value)"><hlm-radio [value]="o.value"><hlm-radio-indicator indicator /></hlm-radio><span>{{ text(o.label) }}</span></label>
              }
            </hlm-radio-group>
          }
          @default {
            @if (long()) {
              <input hlmInput type="search" class="find" autocomplete="off" [value]="word()" [placeholder]="i18n.t('Find in this list')" [attr.aria-label]="i18n.t('Find in this list')"
                (input)="word.set($any($event.target).value)" (keydown.enter)="$event.preventDefault()" />
            }
            <div class="groups" role="group" aria-labelledby="bq-ask" [attr.aria-describedby]="q.help ? 'bq-help' : null">
              @for (g of groups(); track g.name) {
                <div class="group" [attr.role]="g.name ? 'group' : null" [attr.aria-label]="g.name || null">
                  @if (g.name) {
                    <button hlmBtn variant="ghost" type="button" class="gname h-auto min-h-11 w-full justify-between whitespace-normal px-0 py-1 text-left" [attr.aria-expanded]="g.open" (click)="fold(g)">
                      <span>{{ g.name }} <span class="n">({{ g.options.length }})</span></span><svg lucideChevronDown class="h-4 w-4" [class.up]="g.open" aria-hidden="true"></svg>
                    </button>
                  }
                  @if (g.open) { <div class="opts">
                    @for (o of g.options; track o.value) {
                      <div class="opt" [class.is-on]="picked().includes(o.value)">
                        <hlm-checkbox [inputId]="'bq-' + o.value" [checked]="picked().includes(o.value)" (checkedChange)="toggle(o.value, $event)" />
                        <label [attr.for]="'bq-' + o.value">{{ text(o.label) }}</label>
                      </div>
                    }
                  </div> }
                </div>
              } @empty { <p class="help" role="status">{{ i18n.t('Nothing found. Try another word, or choose “Another …” near the end of a group.') }}</p> }
            </div>
          }
        }
        <div class="acts" [class.stay]="long()">
          @if (at()) { <button hlmBtn variant="outline" type="button" (click)="go(at() - 1)">{{ i18n.t('Previous') }}</button> }
          @if (picked().length) {
            <button hlmBtn type="submit">{{ last() ? i18n.t('See my results') : i18n.t('Next') }}</button>
          } @else {
            <button hlmBtn variant="outline" type="submit">{{ last() ? i18n.t('See my results') : i18n.t('Skip') }}</button>
          }
        </div>
      </form>
    }
  `,
  styles: [`
    :host { display: block; }
    .quiz { gap: var(--ds-space-sm); padding: var(--ds-space-lg); overflow: clip; }
    .count { margin: 0; font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .ask { margin: var(--ds-space-xs) 0 0; font-size: var(--ds-text-section-title); font-weight: var(--ds-text-section-title-weight); line-height: 1.35; }
    .ask:focus { outline: none; }
    .help { margin: 0; color: var(--text-secondary); }
    .age { max-width: 8rem; }
    .bad { margin: 0; font-size: var(--ds-text-label); color: var(--status-critical-fg); }
    .find { max-width: 24rem; }
    .groups, .group { display: grid; gap: var(--ds-space-xs); }
    .groups { gap: 0; }
    .group + .group { border-top: 1px solid var(--border-default); }
    .group .opts { padding-bottom: var(--ds-space-sm); }
    .n { font-weight: 400; color: var(--text-secondary); }
    .gname svg { flex: none; transition: transform 0.15s; }
    .gname .up { transform: rotate(180deg); }
    .opts { display: grid; gap: var(--ds-space-xs); grid-template-columns: repeat(auto-fill, minmax(min(100%, 19rem), 1fr)); }
    .opt { display: flex; align-items: center; gap: var(--ds-space-xs); min-height: 2.75rem; padding: 0 var(--ds-space-sm); border: 1px solid var(--border-default); border-radius: var(--ds-radius-md); background: var(--surface-card); cursor: pointer; line-height: 1.4; }
    .opt > label, label.opt > span { flex: 1; min-width: 0; padding: var(--ds-space-xs) 0; overflow-wrap: anywhere; cursor: pointer; }
    .opt:hover { background: var(--surface-hover); }
    .opt.is-on { border-color: var(--border-brand); background: var(--surface-selected); }
    .acts { display: flex; flex-wrap: wrap; gap: var(--ds-space-xs); margin-top: var(--ds-space-xs); }
    .acts.stay { position: sticky; bottom: 0; z-index: 1; margin-bottom: calc(-1 * var(--ds-space-lg)); padding: var(--ds-space-sm) 0; border-top: 1px solid var(--border-default); background: var(--surface-card); }
  `],
})
export class BenefitQuestionsComponent implements OnInit {
  private readonly benefits = inject(BenefitsService);
  private readonly injector = inject(Injector);
  private readonly isBrowser = isPlatformBrowser(inject(PLATFORM_ID));
  readonly i18n = injectBenefitsI18n();
  readonly text = (t: { en: string; ta: string }) => localText(t, this.i18n);

  readonly questions = input.required<readonly BenefitQuestion[]>();
  /** The question to open first (changing one answer). */
  readonly first = input('');
  readonly done = output<void>();

  private readonly heading = viewChild<ElementRef<HTMLElement>>('heading');
  private readonly moved = signal<string | null>(null);
  readonly bad = signal(false);

  readonly shown = computed(() => this.questions().filter((q) => asked(q, this.benefits.answers())));
  readonly at = computed(() => Math.max(0, this.shown().findIndex((q) => q.key === (this.moved() ?? this.first()))));
  readonly question = computed(() => this.shown()[this.at()]);
  readonly options = computed(() => offered(this.question(), this.benefits.answers()));
  readonly picked = computed(() => this.benefits.answers()[this.question().key] ?? []);
  /** Long enough to need a search. */
  readonly long = computed(() => this.question().type === 'many' && this.options().length > 15);
  readonly word = signal('');
  /** The options found, under their headings; those already chosen always show. */
  readonly groups = computed(() => {
    const words = this.word().trim().toLowerCase().replaceAll('.', '').split(/\s+/).filter(Boolean);
    const near = this.near();
    const folded = this.folded();
    const out: { name: string; near: boolean; open: boolean; options: BenefitOption[] }[] = [];
    for (const o of this.options()) {
      const text = `${o.label.en} ${o.label.ta} ${o.group?.en ?? ''} ${o.group?.ta ?? ''}`.toLowerCase().replaceAll('.', '');
      if (!this.picked().includes(o.value) && !words.every((w) => text.includes(w))) continue;
      const name = o.group ? this.text(o.group) : '';
      const last = out.at(-1);
      if (last?.name === name) last.options.push(o);
      else out.push({ name, near: !!o.group && near.has(o.group.en), open: true, options: [o] });
    }
    for (const g of out) {
      g.near ||= g.options.some((o) => this.opened().has(o.value));
      g.open = !g.name || !!words.length || (folded.get(g.name) ?? g.near);
    }
    // The groups near what was answered before come first; "None of these" stays last.
    return [...out.filter((g) => g.near), ...out.filter((g) => !g.near)];
  });
  /** The fields of the degrees chosen in the questions before this one. */
  private readonly near = computed(() => {
    const a = this.benefits.answers();
    const before = this.questions().slice(0, this.questions().findIndex((q) => q.key === this.question().key));
    const fields = new Set(before.filter((q) => q.type === 'many').flatMap((q) => (q.options ?? []).filter((o) => o.group && a[q.key]?.includes(o.value)).map((o) => o.group!.en)));
    // Someone with an ITI certificate or a diploma is asked which one: those lists are open.
    const kind = { iti: 'iti-', diploma: 'dip-' }[a['passed']?.[0] ?? ''];
    if (kind) this.options().filter((o) => o.group && o.value.startsWith(kind)).forEach((o) => fields.add(o.group!.en));
    return fields;
  });
  /** What was chosen when the question opened: its groups start open. */
  private readonly opened = signal<ReadonlySet<string>>(new Set());
  /** Groups opened or closed by hand. */
  private readonly folded = signal<ReadonlyMap<string, boolean>>(new Map());
  readonly last = computed(() => this.at() === this.shown().length - 1);

  ngOnInit(): void {
    this.opened.set(new Set(this.picked()));
  }

  type(value: string): void {
    const n = value.trim();
    this.bad.set(!!n && !(/^\d{1,3}$/.test(n) && Number(n) <= 120));
    this.keep(this.bad() || !n ? [] : [String(Number(n))]);
  }

  choose(value: string): void {
    this.keep([value]);
  }

  /** "None of these" clears the others, and the others clear it. */
  toggle(value: string, on: boolean): void {
    const rest = this.picked().filter((v) => v !== value && on && (value === NONE ? false : v !== NONE));
    this.keep(on ? [...rest, value] : this.picked().filter((v) => v !== value));
  }

  fold(g: { name: string; open: boolean }): void {
    this.folded.update((m) => new Map(m).set(g.name, !g.open));
  }

  next(): void {
    if (this.bad()) return;
    if (this.last()) this.done.emit();
    else this.go(this.at() + 1);
  }

  go(i: number): void {
    this.bad.set(false);
    this.word.set('');
    this.folded.set(new Map());
    this.moved.set(this.shown()[i].key);
    this.opened.set(new Set(this.picked()));
    if (this.isBrowser) afterNextRender(() => this.heading()?.nativeElement.focus(), { injector: this.injector });
  }

  private keep(values: readonly string[]): void {
    const next: Answers = { ...this.benefits.answers(), [this.question().key]: values };
    this.benefits.set(tidy(this.questions(), next));
  }
}
