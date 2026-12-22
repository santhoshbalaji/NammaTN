/** Shapes of /api/v1/wards (backend/internal/handler/wards.go). */

export type PlaceKind = 'corporation' | 'municipality' | 'town_panchayat' | 'panchayat_union';

/** council: the elected council; officer: officers named in a government order; ended: over, with no new order known; none: nobody elected yet. */
export type Charge = 'council' | 'officer' | 'ended' | 'none';

export interface GovOrder {
  number: string;
  date: string;
  url: string;
}

export interface WardDirectoryPlace {
  slug: string;
  name: string;
  nameLocal: string;
  kind: PlaceKind;
  /** Wards of a town, or village panchayats of a union. */
  count: number;
}

export interface WardOverview {
  today: string;
  checkedOn: string;
  urban: { charge: Charge; from: string; until: string; actUrl: string; resultsUrl: string };
  rural: { charge: Charge; from: string; until: string; order: GovOrder };
  districts: { name: string; nameLocal: string; places: WardDirectoryPlace[] }[];
}

/** A search result, or the place a position is in. */
export interface WardHit {
  kind: PlaceKind | 'village';
  slug: string;
  name: string;
  nameLocal?: string;
  district: string;
  parent?: string;
  parentLocal?: string;
  village?: number;
  ward?: number;
}

export interface WardRow {
  no: number;
  /** As the Election Commission printed it, in Tamil; '' when nobody was elected. */
  name: string;
  party: string;
  /** '' open to all, W women, SC, SCW, ST, STW. */
  reservation?: string;
  zone?: string;
  /** Slug of the assembly constituency, when the ward's outline is known. */
  assembly?: string;
  open?: number;
}

export interface WardAssembly {
  slug: string;
  name: string;
  nameLocal?: string;
  mla?: string;
  party?: string;
}

export interface VillagePanchayat {
  /** Missing for a panchayat formed in 2026. */
  lgd?: number;
  name: string;
  isNew?: boolean;
}

export interface WardPlace {
  slug: string;
  name: string;
  nameLocal: string;
  kind: PlaceKind;
  district: string;
  districtLocal: string;
  districtSlug: string;
  today: string;
  charge: Charge;
  from?: string;
  until?: string;
  lat?: number;
  lng?: number;
  openReports: number;
  assemblies: WardAssembly[];
  checkedOn: string;
  // Towns and cities
  email?: string;
  site?: string;
  officer?: { name: string; checkedOn: string; sourceUrl: string };
  wards?: WardRow[];
  actUrl?: string;
  resultsUrl?: string;
  // Panchayat unions
  division?: string;
  order?: GovOrder;
  newOrder?: GovOrder;
  newUntil?: string;
  newUnions?: string[];
  panchayats?: VillagePanchayat[];
}

/** The ward or village a reader keeps on their device. */
export interface SavedWard {
  slug: string;
  name: string;
  nameLocal: string;
  kind: PlaceKind;
  ward?: number;
  /** LGD code, or the name of a panchayat that has none yet. */
  village?: string;
  villageName?: string;
}
