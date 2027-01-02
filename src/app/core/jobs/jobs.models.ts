import type { LocalText } from '../areas/area.models';
import type { BenefitQuestion } from '../benefits/benefits.models';
import type { ExamAge } from '../exams/exams.models';

/** Shapes of /api/v1/jobs (backend/internal/handler/jobs.go). */

/** One way to qualify; all its parts are needed. Codes are answers to the questions. */
export interface JobRoute {
  /** Least level passed. */
  level?: string;
  /** Highest level allowed: some helper posts are closed to people with a degree. */
  most?: string;
  /** First degree, postgraduate degree, doctorate, course: any of each list. */
  ug?: string[];
  pg?: string[];
  phd?: string[];
  training?: string[];
  /** Courses needed besides, all of them. */
  with?: string[];
  /** Of a doctor: any of these. */
  speciality?: string[];
  /** Needs something that the finder does not ask. */
  check?: boolean;
  /** The notice also takes an equal or related subject or course. */
  similar?: boolean;
  /** Of experience. */
  years?: number;
  text: LocalText;
}

export interface JobPost {
  name: LocalText;
  vacancies?: number;
  /** Rupees; no `max` for a fixed amount. */
  pay?: { min: number; max?: number; per: 'month' | 'day' | 'case' };
  /** Missing when the notice gives no limit. */
  age?: ExamAge;
  gender?: 'woman' | 'man';
  /** Any one is enough. */
  routes: JobRoute[] | null;
  /** Rules the questions do not cover. */
  also?: LocalText[];
}

/** What the notice says about who can apply. */
export interface JobRead {
  /** Empty when the notice could not be read. */
  posts: JobPost[];
  apply?: string[];
  note?: LocalText;
}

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
  /** Missing until someone has read the notice. */
  read?: JobRead;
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
  questions: BenefitQuestion[];
  /** Open now, the soonest last day first. */
  open: JobRow[];
  /** Exams to come. */
  ahead: JobRow[];
  groups: { key: string; name: LocalText }[];
  sources: JobSource[];
  sites: JobSite[];
}
