/** Lean map marker for the heritage GIS layer. */
export interface HeritagePoint {
  id: number;
  slug: string;
  name: string;
  nameLocal?: string;
  category: string;
  era: string;
  protection?: string;
  districtId?: number;
  district?: string;
  latitude: number;
  longitude: number;
  flagship?: boolean;
}

/** Full heritage-site detail. */
export interface HeritageSite extends HeritagePoint {
  dynasty?: string;
  builtLabel?: string;
  location?: string;
  summary: string;
  summaryLocal?: string;
  sourceUrl?: string;
  referenceSourceUrl?: string;
  referenceCheckedOn?: string;
  referenceScope?: string;
  /** "Plan your visit" strip — empty fields are simply hidden. */
  visitHours?: string;
  visitEntry?: string;
  visitAccess?: string;
  visitHoursLocal?: string;
  visitEntryLocal?: string;
  /** What to know beside the hours: a weekly holiday, festival hours. */
  visitNote?: string;
  visitNoteLocal?: string;
  /** Official page the hours were read from, and when (YYYY-MM-DD). */
  visitSourceUrl?: string;
  visitCheckedOn?: string;
  updatedAt?: string;
}

/** A railway station or airport; `km` is a straight line, absent where hills make it misleading. */
export interface PlaceStop {
  code: string;
  name: string;
  nameLocal: string;
  km?: number;
}

/** The nearest government hospital or police station on record. */
export interface PlaceHelp {
  id: number;
  name: string;
  nameLocal?: string;
  km: number;
}

export type ConditionItem = 'toilets' | 'water' | 'clean' | 'access' | 'lights';

/** Visitors' answers about one facility in the last `conditionDays` days. */
export interface PlaceCondition {
  item: ConditionItem;
  good: number;
  poor: number;
  last?: string;
}

/** Travel, help and condition facts of one place. */
export interface PlaceVisit {
  station: PlaceStop;
  airport: PlaceStop;
  hospital?: PlaceHelp;
  police?: PlaceHelp;
  conditionDays: number;
  condition: PlaceCondition[];
  openReports: number;
  fixedReports: number;
}

/** One line in English and Tamil. */
export interface LocalText {
  en: string;
  ta: string;
}

/** What a trip or tour is for; mirrors heritagedata.Interests. */
export type Interest = 'pilgrim' | 'hills' | 'sea' | 'heritage' | 'city' | 'trek';

export interface TripSummary {
  slug: string;
  kind: 'pilgrim' | 'day';
  days: number;
  for: Interest[];
  title: LocalText;
  summary: LocalText;
  stops: number;
  /** [latitude, longitude] of the stops that have a place page. */
  points: [number, number][];
}

export type TourOperator = 'ttdc' | 'tnstc' | 'irctc';

/** A tour sold by a government operator; its fare comes from `TourFares`. */
export interface GovTour {
  id: string;
  operator: TourOperator;
  title: LocalText;
  route: LocalText;
  when: LocalText;
  /** Starting cities. */
  from: (LocalText & { id: string })[];
  days: number;
  for: Interest[];
  /** Our own guide for the same route. */
  trip?: string;
  /** The operator's page for this tour. */
  url: string;
}

export interface TourList {
  tours: GovTour[];
  /** When we last read the operators' lists, YYYY-MM-DD. */
  checkedOn: string;
}

/** Fares read from the operators' sites today; an operator that did not answer is absent. */
export interface TourFares {
  fares: Record<string, number>;
  /** Tours the operator no longer offers. */
  gone: string[];
  checkedAt: Partial<Record<TourOperator, string>>;
}

/** A festival or holiday; dates are YYYY-MM-DD. */
export interface CalendarDay {
  from: string;
  to: string;
  name: LocalText;
  note: LocalText;
  trip?: string;
  place?: string;
}

/** A Pournami window, YYYY-MM-DDTHH:MM in Indian time. */
export interface FullMoon {
  start: string;
  end: string;
}

/** The /visit hub: trips, coming festival days and coming full moons. */
export interface VisitGuide {
  trips: TripSummary[];
  calendar: CalendarDay[];
  fullMoons: FullMoon[];
}

export interface TripStop {
  /** Absent for a named stop without a page of its own. */
  slug?: string;
  name: LocalText;
  district?: string;
  note: LocalText;
  hours: LocalText;
  station?: LocalText;
  latitude?: number;
  longitude?: number;
  /** Straight line from the stop before. */
  kmFromPrevious?: number;
}

export interface Trip extends Omit<TripSummary, 'stops' | 'points'> {
  stops: TripStop[];
  tips: LocalText[];
  /** Government tours on the same route. */
  tours: GovTour[];
  fullMoons?: FullMoon[];
}

export interface HeritageEraCount {
  era: string;
  count: number;
}

export interface HeritageSummary {
  total: number;
  unesco: number;
  asi: number;
  districts: number;
  byEra: HeritageEraCount[];
}

/** One district's heritage identity: site count + GI-registered products. */
export interface HeritageDistrictIdentity {
  districtId?: number;
  district: string;
  siteCount: number;
  giProducts?: string[];
}

export interface HeritageFilter {
  era?: string;
  category?: string;
  protection?: string;
  district?: number;
  q?: string;
  flagship?: boolean;
}

/** Era metadata — id order is chronological display order. `color` is a CSS
 *  token reference (`var(--heritage-era-<id>)`, design-tokens/tokens.json →
 *  `heritage`) usable in any style binding; canvas/Leaflet paths that need a
 *  literal resolve `token` with `tokenColor()`. Colours are data hues, stable
 *  across light/dark. */
export interface EraMeta {
  id: string;
  label: string;
  labelTa: string;
  range: string;
  /** `var(--heritage-era-<id>)` — for CSS (style bindings, inline HTML). */
  color: string;
  /** The custom-property name, e.g. `--heritage-era-chola` (for `tokenColor()`). */
  token: string;
}

const era = (id: string, label: string, labelTa: string, range: string, tokenId = id): EraMeta => ({
  id, label, labelTa, range, token: `--heritage-era-${tokenId}`, color: `var(--heritage-era-${tokenId})`,
});

export const HERITAGE_ERAS: EraMeta[] = [
  era('sangam',   'Sangam',   'சங்கம்',      'c. 300 BCE – 300 CE'),
  era('pallava',  'Pallava',  'பல்லவர்',     'c. 600 – 900 CE'),
  era('chola',    'Chola',    'சோழர்',       'c. 848 – 1279 CE'),
  era('pandya',   'Pandya',   'பாண்டியர்',   'c. 700 – 1345 CE'),
  era('nayak',    'Nayak',    'நாயக்கர்',    'c. 1336 – 1800 CE'),
  era('colonial', 'Colonial', 'காலனியம்',    'c. 1600 – 1947 CE'),
  era('modern',   'Modern',   'நவீனம்',      '1947 – today'),
  era('natural',  'Natural',  'இயற்கை',      'timeless'),
];

export function eraMeta(id: string): EraMeta {
  return HERITAGE_ERAS.find((e) => e.id === id) ?? era(id, id, id, '', 'unknown');
}
