import type { LocalText } from '../areas/area.models';

/** Shapes of /api/v1/jobs (backend/internal/handler/jobs.go). */
export interface JobRow {
  id: string;
  source: string;
  office: LocalText;
  group: string;
  /** The office's own words. */
  title: string;
  /** Exams only. */
  titleLocal?: string;
  /** Posts recognised in the notice, in both languages. */
  posts: LocalText[];
  number?: string;
  /** Missing for jobs open to the whole State or country. */
  district?: LocalText;
  districtSlug?: string;
  /** YYYY-MM-DD; for a planned exam, the day the notice is planned. */
  posted?: string;
  lastDate?: string;
  /** "17:45", India. */
  lastTime?: string;
  exam?: string;
  contract?: boolean;
  url: string;
  urlLocal?: string;
  formUrl?: string;
  new?: boolean;
  planned?: boolean;
}

export interface JobSource {
  key: string;
  name: LocalText;
  districtSlug?: string;
  url: string;
  /** When the page could last be read; missing when never. */
  readAt?: string;
}

export interface JobSite {
  name: LocalText;
  about: LocalText;
  url: string;
}

export interface JobBoard {
  /** "2026-12-23T20:15", India. */
  now: string;
  /** Open now, the soonest last day first. */
  open: JobRow[];
  /** Exams to come. */
  ahead: JobRow[];
  groups: { key: string; name: LocalText }[];
  sources: JobSource[];
  sites: JobSite[];
}
