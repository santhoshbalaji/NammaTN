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
  updatedAt?: string;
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
