import { ChangeDetectionStrategy, Component, computed, input } from '@angular/core';
import type { LiveContact } from '../../core/api/generated/models';
import { LiveContactSet, normalizeKey } from '../../core/live-contacts/live-contacts.service';
import type { PoliceStationDetail } from '../../core/police/police.models';
import { CallButtonComponent } from '../../ui/call-button.component';
import { injectDetailI18n } from '../../ui/detail/detail.i18n';
import { displayCase } from '../../ui/display-text';

const TA: Readonly<Record<string, string>> = {
  'Call this station': 'இந்த நிலையத்தை அழைக்கவும்',
  'Call the police office': 'காவல் அலுவலகத்தை அழைக்கவும்',
  'Call the police control room': 'காவல் கட்டுப்பாட்டு அறையை அழைக்கவும்',
  'The official page lists no number for this station. This is the number of the office that runs it: {office}.':
    'அதிகாரப்பூர்வப் பக்கத்தில் இந்த நிலையத்துக்கு எண் இல்லை. இது இந்த நிலையத்தை நடத்தும் அலுவலகத்தின் எண்: {office}.',
};

/** The head of a police district or city, whose line is the office's own. */
const HEADS = ['superintendentofpolice', 'commissionerofpolice'];

export interface StationCall {
  kind: 'station' | 'office' | 'control';
  phone: string;
}

/**
 * The number to call about a station, from the official contact page of the
 * office that runs it: its own officer, else the line listed under exactly the
 * station's name, else the office's head, else 100 (control room).
 */
export function stationCall(d: Pick<PoliceStationDetail, 'name' | 'officers'>, set: LiveContactSet): StationCall {
  for (const o of d.officers) {
    const phone = set.find(o.name, o.designation)?.phone;
    if (phone) return { kind: 'station', phone };
  }
  const withPhone = (test: (c: LiveContact) => boolean) => set.contacts().filter((c) => c.phone && test(c));
  const name = normalizeKey(d.name);
  const named = name ? withPhone((c) => normalizeKey(c.designation) === 'stationhouseofficer' && normalizeKey(c.office) === name) : [];
  if (named.length === 1) return { kind: 'station', phone: named[0].phone! };
  const heads = withPhone((c) => HEADS.includes(normalizeKey(c.designation)));
  if (heads.length === 1) return { kind: 'office', phone: heads[0].phone! };
  return { kind: 'control', phone: '100' };
}

/** The large call button at the top of a station page. */
@Component({
  selector: 'app-station-call',
  imports: [CallButtonComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  host: { 'data-nosnippet': '' },
  template: `<ui-call-button [loading]="loading()" [label]="i18n.t(label())" [phone]="call()?.phone" [note]="note()" />`,
  styles: [`:host { display: block; }`],
})
export class StationCallComponent {
  protected readonly i18n = injectDetailI18n();
  constructor() {
    this.i18n.extend(TA);
  }
  readonly station = input.required<PoliceStationDetail>();
  readonly set = input.required<LiveContactSet | null>();

  protected readonly loading = computed(() => this.set()?.status() === 'loading');
  protected readonly call = computed(() => {
    const set = this.set();
    return set ? stationCall(this.station(), set) : null;
  });
  protected readonly label = computed(() => {
    switch (this.call()?.kind) {
      case 'station': return 'Call this station';
      case 'office': return 'Call the police office';
      default: return 'Call the police control room';
    }
  });
  protected readonly note = computed(() =>
    this.call()?.kind === 'office'
      ? this.i18n
          .t('The official page lists no number for this station. This is the number of the office that runs it: {office}.')
          .replace('{office}', displayCase(this.station().unitName))
      : '');
}
