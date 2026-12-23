/** Shapes of /api/v1/dams and /api/v1/areas (backend/internal/handler/{dams,areas}.go). */
import type { JobRow } from '../jobs/jobs.models';

export interface LocalText {
  en: string;
  ta: string;
}

export interface DamLevel {
  day: string;
  levelFt: number;
  /** Missing when the report's figure is wrong. */
  fullFt?: number;
  storageMcft: number;
  capacityMcft: number;
  /** Percent of the capacity. */
  pct: number;
  /** Since the report before. */
  changeFt?: number;
  /** Percent on the same day a year ago. */
  lastYear?: number;
}

export interface DamRow {
  slug: string;
  name: LocalText;
  kind: 'dam' | 'lake' | 'reservoir';
  district: LocalText;
  districtSlug: string;
  river: string;
  riverName: LocalText;
  /** Stands in Kerala, run by Tamil Nadu. */
  kerala?: boolean;
  level: DamLevel | null;
}

export interface DamList {
  day: string;
  today: string;
  dams: DamRow[];
  total: { storageMcft: number; capacityMcft: number; pct: number; lastYear?: number } | null;
  rivers: { key: string; name: LocalText }[];
  sourceUrl: string;
}

export interface DamPoint {
  day: string;
  levelFt: number;
  storageMcft: number;
}

export interface DamDetail {
  dam: DamRow;
  today: string;
  history: DamPoint[];
  nearby: DamRow[];
  sourceUrl?: string;
}

export interface Holiday {
  date: string;
  name: string;
  nameLocal: string;
  /** Only banks are closed. */
  banks?: boolean;
  /** Can move by a day when the moon is sighted. */
  moon?: boolean;
}

export interface AreaNews {
  district: { id: number; slug: string; name: string; nameLocal: string };
  today: string;
  damDay?: string;
  damSourceUrl?: string;
  dams: DamRow[];
  holidays: Holiday[];
  holidayOrder: { name: string; url: string };
  petitions: { id: number; title: string; signatures: number; createdAt: string }[];
  petitionTotal: number;
  /** The first jobs of the district's offices one can apply for, and how many there are. */
  jobs: JobRow[];
  jobTotal: number;
  officers: { office: string; officeId?: number; post: string; name: string; day: string }[];
  officerTotal: number;
  officerDays: number;
  reports: { month: number; open: number; fixed: number };
}

/** A district someone can follow. */
export interface FollowedDistrict {
  slug: string;
  name: string;
}
