import { ChangeDetectionStrategy, Component, computed, input } from '@angular/core';
import { SourceNoteComponent, type SourceLink } from '../../ui/dashboard/source-note.component';
import { GO_31, OFFICIAL_MARKS, OFFICIAL_MARKS_NOTE } from './petition-view';
import { injectPetitionsI18n } from './petitions.i18n';

/**
 * The second of a petition's two scales: the signature counts in G.O.(Ms)
 * No.31 for the Government's own Makkal Arangam portal (10,000 and 5,00,000),
 * as text beside NammaTN's community goals (the bar in `app-petition-sign`).
 * They are a reference only — the note says signing here files nothing with the
 * Government — and are cited to the G.O. with a `ui-source-note`.
 *
 * With `count` each mark says how far the petition is from it (the live count,
 * so a signature updates it at once); without one (the start page) only the
 * note and the source show.
 *
 *   <app-petition-official-marks [count]="p.signatureCount" />
 */
@Component({
  selector: 'app-petition-official-marks',
  imports: [SourceNoteComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <h3 class="pom-h">{{ i18n.t('Numbers in the Government order') }}</h3>
    @if (rows(); as list) {
      <ul class="pom-list">
        @for (m of list; track m.signatures) {
          <li class="pom-row">
            <!-- The spaces keep the words apart for screen readers; flex drops them visually. -->
            <strong class="pom-n">{{ m.number }}</strong>{{ ' ' }}<span class="pom-what">{{ i18n.t(m.label) }}</span>{{ ' ' }}<span class="pom-state">{{ m.reached ? i18n.t('Reached on NammaTN') : i18n.tf('{n} to go', { n: m.remaining }) }}</span>
          </li>
        }
      </ul>
    }
    <p class="pom-note">{{ i18n.t(note) }}</p>
    <ui-source-note compact [sources]="sources()" />
  `,
  styles: [`
    :host { display: flex; flex-direction: column; gap: var(--ds-space-xs); min-width: 0; }
    .pom-h { margin: 0; font-size: var(--ds-text-label); font-weight: 600; color: var(--text-primary); }
    .pom-list { margin: 0; padding: 0; list-style: none; display: flex; flex-direction: column; gap: var(--ds-space-2xs); }
    .pom-row {
      display: flex; flex-wrap: wrap; align-items: baseline; gap: 0 var(--ds-space-xs);
      font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); color: var(--text-secondary);
    }
    .pom-n { color: var(--text-primary); font-variant-numeric: tabular-nums; }
    .pom-what { flex: 1 1 8rem; min-width: 0; }
    .pom-state { color: var(--text-muted); font-variant-numeric: tabular-nums; }
    .pom-note { margin: 0; font-size: var(--ds-text-meta); line-height: var(--ds-text-meta-leading); color: var(--text-secondary); }
  `],
})
export class PetitionOfficialMarksComponent {
  protected readonly i18n = injectPetitionsI18n();

  /** The petition's live signature count; null shows only the note and the source. */
  readonly count = input<number | null>(null);

  protected readonly note = OFFICIAL_MARKS_NOTE;

  readonly rows = computed(() => {
    const count = this.count();
    if (count === null) return null;
    return OFFICIAL_MARKS.map((m) => ({
      ...m,
      number: m.signatures.toLocaleString('en-IN'),
      reached: count >= m.signatures,
      remaining: Math.max(0, m.signatures - count).toLocaleString('en-IN'),
    }));
  });

  protected readonly sources = computed<SourceLink[]>(() => [{ label: this.i18n.t(GO_31.label), href: GO_31.href }]);
}
