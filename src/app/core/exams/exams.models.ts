import type { LocalText } from '../areas/area.models';
import type { BenefitLink, BenefitNeed, BenefitQuestion } from '../benefits/benefits.models';
import type { JobRow } from '../jobs/jobs.models';

/** Shapes of /api/v1/exams (backend/internal/examdata). */
export interface ExamAge {
  min?: number;
  /** The age one must not have reached, by community; missing: no limit below 60. */
  others?: number;
  bc?: number;
  sc?: number;
  /** BC, MBC, SC and ST who passed more than class 10 have no limit. */
  noLimitAbove10?: boolean;
  /** A higher limit for women of any community. */
  women?: number;
  /** Above the limit some posts are still open, up to these ages: for others, and for BC, MBC, SC and ST. */
  someOthers?: number;
  someOwn?: number;
  text: LocalText;
}

export interface Exam {
  slug: string;
  kind: string;
  name: LocalText;
  posts: LocalText;
  age: ExamAge;
  needs: BenefitNeed[];
  also?: LocalText[];
  stages: LocalText[];
  /** Why the rules may not hold any more. */
  unclear?: LocalText;
  apply: BenefitLink;
  notice: BenefitLink;
  /** Missing for a standing page of rules. */
  noticeDay?: string;
  /** Its notices on the jobs page. */
  open: JobRow[];
  ahead: JobRow[];
}

export interface ExamBook {
  today: string;
  checked: string;
  kinds: { key: string; name: LocalText }[];
  questions: BenefitQuestion[];
  exams: Exam[];
}
