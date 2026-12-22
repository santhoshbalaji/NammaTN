import type { I18nService } from '../../core/i18n/i18n.service';
import type { Charge, PlaceKind, WardHit, WardPlace } from '../../core/wards/ward.models';

type I18n = Pick<I18nService, 't' | 'tf' | 'lang' | 'pick'>;

const KIND: Record<PlaceKind | 'village', string> = {
  corporation: 'City corporation',
  municipality: 'Municipality',
  town_panchayat: 'Town panchayat',
  panchayat_union: 'Panchayat union',
  village: 'Village panchayat',
};

export function kindLabel(kind: PlaceKind | 'village', i18n: I18n): string {
  return i18n.t(KIND[kind]);
}

/** "Ward 52, Madurai" or "Arittapatti, Melur". */
export function hitTitle(h: WardHit, i18n: I18n): string {
  const name = i18n.pick(h.name, h.nameLocal ?? '');
  if (h.ward) return i18n.tf('{place}, ward {n}', { place: name, n: h.ward });
  return name;
}

/** Where a search result leads: the place, with the ward or village picked. */
export function hitParams(h: WardHit): Record<string, string> | null {
  if (h.ward) return { ward: String(h.ward) };
  if (h.kind === 'village') return { village: h.village ? String(h.village) : h.name };
  return null;
}

/** "1 March 2027"; dates are days in India. */
export function longDate(day: string | undefined, i18n: I18n): string {
  const at = Date.parse(`${day}T00:00:00Z`);
  if (Number.isNaN(at)) return '';
  return new Intl.DateTimeFormat(i18n.lang() === 'ta' ? 'ta-IN' : 'en-IN', { day: 'numeric', month: 'long', year: 'numeric', timeZone: 'UTC' }).format(at);
}

/** Days from one YYYY-MM-DD to another. */
export function daysBetween(from: string, to: string): number {
  return Math.round((Date.parse(to) - Date.parse(from)) / 86_400_000);
}

/** "69 days left", "Last day", or '' once it is over. */
export function daysLeft(today: string, until: string | undefined, i18n: I18n): string {
  if (!until) return '';
  const n = daysBetween(today, until);
  return n > 1 ? i18n.tf('{n} days left', { n }) : n === 1 ? i18n.t('1 day left') : n === 0 ? i18n.t('Last day') : '';
}

const PARTY: Readonly<Record<string, readonly [string, string]>> = {
  DMK: ['DMK', 'திமுக'],
  AIADMK: ['AIADMK', 'அதிமுக'],
  IND: ['Independent', 'சுயேச்சை'],
  INC: ['Congress', 'காங்கிரஸ்'],
  BJP: ['BJP', 'பாஜக'],
  'CPI(M)': ['CPI(M)', 'மார்க்சிஸ்ட் கம்யூனிஸ்ட்'],
  CPI: ['CPI', 'இந்திய கம்யூனிஸ்ட்'],
  PMK: ['PMK', 'பாமக'],
  AMMK: ['AMMK', 'அமமுக'],
  VCK: ['VCK', 'விசிக'],
  MDMK: ['MDMK', 'மதிமுக'],
  IUML: ['IUML', 'முஸ்லிம் லீக்'],
  DMDK: ['DMDK', 'தேமுதிக'],
  SDPI: ['SDPI', 'எஸ்டிபிஐ'],
  MMK: ['MMK', 'மமக'],
  NTK: ['NTK', 'நாம் தமிழர்'],
  PT: ['PT', 'புதிய தமிழகம்'],
};

export function partyName(code: string, i18n: I18n): string {
  const p = PARTY[code];
  return p ? i18n.pick(p[0], p[1]) : code;
}

const RESERVED: Readonly<Record<string, string>> = {
  W: 'Women',
  SC: 'Scheduled Castes',
  SCW: 'Scheduled Caste women',
  ST: 'Scheduled Tribes',
  STW: 'Scheduled Tribe women',
};

export function reservedFor(code: string | undefined, i18n: I18n): string {
  return code && RESERVED[code] ? i18n.t(RESERVED[code]) : i18n.t('Open to all');
}

/** The officer who does a town's daily work. */
export function townOfficer(kind: PlaceKind, i18n: I18n): string {
  return i18n.t(kind === 'town_panchayat' ? 'Executive Officer' : 'Commissioner');
}

export interface Answer {
  /** One line: who is in charge. */
  who: string;
  /** What that means and what comes next. */
  text: string;
}

/** Who is in charge of a whole town or union, in words. */
export function placeAnswer(p: Pick<WardPlace, 'kind' | 'charge' | 'until' | 'from' | 'division'>, i18n: I18n): Answer {
  const until = longDate(p.until, i18n);
  const officer = townOfficer(p.kind, i18n);
  switch (p.charge) {
    case 'council':
      return {
        who: i18n.t('The elected council'),
        text: i18n.tf('The councillors took office on {from} for five years. They decide; the {officer} runs the daily work.', { from: longDate(p.from, i18n), officer }),
      };
    case 'none':
      return {
        who: i18n.tf('The {officer}', { officer }),
        text: i18n.t('This is a new town. It has not elected a council yet, so there is no councillor to approach.'),
      };
    case 'officer':
      return {
        who: i18n.tf('Special Officer: Assistant Director (Panchayats and Audit), {division}', { division: p.division ?? '' }),
        text: i18n.t('The elected members’ terms are over and no local election has been held. The Government has put officers in charge of the union and of each village.'),
      };
    default:
      return p.kind === 'panchayat_union'
        ? { who: i18n.t('Government officers'), text: i18n.tf('The order naming the officers ran until {until}. We have not found a newer order yet.', { until }) }
        : {
            who: i18n.t('The council’s term is over'),
            text: i18n.tf('The councillors’ five years ended on {until}. The law lets the Government put the {officer} or another officer in charge until a new council takes office. We have not found an order for this town yet.', { until, officer }),
          };
  }
}

/** One phrase for a group of places on the hub. */
export function chargeLine(charge: Charge, urban: boolean, i18n: I18n): string {
  if (charge === 'council') return i18n.t('Elected councillors');
  if (charge === 'officer') return i18n.t('Government officers');
  return i18n.t(urban ? 'The councils’ terms are over' : 'The last order has run out');
}
