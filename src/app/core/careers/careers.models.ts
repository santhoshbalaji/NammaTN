import type { LocalText } from '../areas/area.models';
import type { BenefitQuestion } from '../benefits/benefits.models';
import type { JobPost } from '../jobs/jobs.models';

/** Shapes of /api/v1/careers (backend/internal/careerdata). */
export interface CareerBoard {
  key: string;
  name: LocalText;
  /** A body of the Union Government. */
  union?: boolean;
  /** Its own page of notices. */
  url: string;
}

/** A post that a government body recruits from the public, open now or not. */
export interface Career extends JobPost {
  id: string;
  board: string;
  group: string;
  department: LocalText;
  contract?: boolean;
  selection?: LocalText;
  /** The official document the rules were read in. */
  source: { title: string; url: string; day: string };
  /** The last day to apply, when a notice for it is open now. */
  until?: string;
}

export interface CareerBook {
  checked: string;
  questions: BenefitQuestion[];
  groups: { key: string; name: LocalText }[];
  boards: CareerBoard[];
  careers: Career[];
}
