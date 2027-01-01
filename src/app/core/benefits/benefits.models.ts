import type { LocalText } from '../areas/area.models';

/** Shapes of /api/v1/benefits (backend/internal/benefitdata). */
export interface BenefitNeed {
  /** The question this rule is about. */
  q: string;
  /** Answers that meet it. */
  any?: string[];
  min?: number;
  max?: number;
  /** Answers the official page leaves open. */
  maybe?: string[];
  text: LocalText;
}

export interface BenefitLink {
  label: LocalText;
  url: string;
}

export interface BenefitScheme {
  slug: string;
  kind: string;
  name: LocalText;
  get: LocalText;
  more?: LocalText[];
  needs: BenefitNeed[];
  /** Rules the finder does not ask about. */
  also?: LocalText[];
  /** What the official page leaves open. */
  unclear?: LocalText;
  docs?: LocalText[];
  /** The official page itself lists the papers. */
  docsListed?: boolean;
  steps: LocalText[];
  office: LocalText;
  apply?: BenefitLink;
  sources: BenefitLink[];
  /** The day the rules were last compared with all the sources. */
  checked: string;
}

export interface BenefitOption {
  value: string;
  label: LocalText;
  /** Offered only to these, or to anyone who skipped the question. */
  genders?: string[];
  /** Heading in a long list. */
  group?: LocalText;
  /** Courses that someone with this degree also has: answers to the question `training`. */
  gives?: string[];
}

export interface BenefitQuestion {
  key: string;
  label: LocalText;
  help?: LocalText;
  type: 'number' | 'one' | 'many';
  options?: BenefitOption[];
  /** Asked only if the answer to `q` is one of `any`. */
  when?: { q: string; any: string[] };
}

export interface BenefitBook {
  /** The day of the last comparison with the official sources. */
  checked: string;
  kinds: { key: string; name: LocalText }[];
  questions: BenefitQuestion[];
  schemes: BenefitScheme[];
}
