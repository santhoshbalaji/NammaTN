import { ChangeDetectionStrategy, Component, computed, input, signal } from '@angular/core';
import { HlmButton } from '@spartan-ng/helm/button';
import type { JobMatch } from '../../core/jobs/job-match';
import { localText } from '../../shared/area/dam-text';
import { RuleListComponent } from '../benefits/rule-list.component';
import { applyText, payText, vacancyText } from './job-text';
import { injectJobsI18n } from './jobs.i18n';

const SHOWN = 2;

/** Who can apply: each post of a notice with its number, pay and rules; the posts that fit best first. */
@Component({
  selector: 'app-job-posts',
  imports: [HlmButton, RuleListComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    @if (match().posts.length) {
      <ul>
        @for (p of shown(); track p.post) {
          <li>
            <p class="name">@if (match().posts.length > 1) { <strong>{{ text(p.post.name) }}</strong> }@if (facts(p.post); as f) { <span>{{ f }}</span> }</p>
            <app-rule-list compact [rules]="p.rules" />
          </li>
        }
      </ul>
      @if (match().posts.length > few) {
        <button hlmBtn variant="link" size="sm" type="button" class="h-auto whitespace-normal p-0 text-left" [attr.aria-expanded]="all()" (click)="all.set(!all())">{{ all() ? i18n.t('Show fewer') : i18n.tf('Show all {n} kinds of post', { n: match().posts.length }) }}</button>
      }
      @if (match().job.read?.note; as n) { <p class="note">{{ text(n) }}</p> }
      @if (ways(); as w) { <p class="note">{{ w }}</p> }
    } @else {
      <p class="note">{{ i18n.t(match().job.read ? 'The notice does not say clearly who can apply. Open it to check.' : 'We have not read this notice yet. Open it to see who can apply.') }}</p>
    }
  `,
  styles: [`
    :host { display: block; margin-top: var(--ds-space-sm); }
    ul { list-style: none; margin: 0 0 var(--ds-space-xs); padding: 0; display: grid; gap: var(--ds-space-sm); }
    li + li { padding-top: var(--ds-space-sm); border-top: 1px solid var(--border-default); }
    .name { display: flex; flex-wrap: wrap; align-items: baseline; gap: 0 var(--ds-space-xs); margin: 0; overflow-wrap: anywhere; }
    .name span, .note { font-size: var(--ds-text-meta); color: var(--text-secondary); }
    .note { margin: var(--ds-space-xs) 0 0; }
  `],
})
export class JobPostsComponent {
  readonly i18n = injectJobsI18n();
  readonly few = SHOWN;
  readonly text = (t: { en: string; ta: string }) => localText(t, this.i18n);
  readonly facts = (p: JobMatch['posts'][number]['post']) => [vacancyText(p, this.i18n), payText(p, this.i18n)].filter(Boolean).join(' · ');

  readonly match = input.required<JobMatch>();
  readonly all = signal(false);
  readonly shown = computed(() => (this.all() ? this.match().posts : this.match().posts.slice(0, SHOWN)));
  readonly ways = computed(() => applyText(this.match().job, this.i18n));
}
