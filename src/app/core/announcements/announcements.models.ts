/** Commitment counts for one scope. There is no letter grade: a stage only says what an official document proves. */
export interface GradeSummary {
  total: number;
  achieved: number;
  inProgress: number;
  promised: number;
  stalled: number;
  dropped: number;
  achievements: number;
  /** Commitments by furthest delivery stage (every stage present). */
  stages: Record<DeliveryStage, number>;
  /** Commitments past "pledged". */
  withOfficialStep: number;
}

export interface DepartmentGrade extends GradeSummary {
  slug: string;
  name: string;
}

export interface GovernmentScorecard {
  overall: GradeSummary;
  departments: DepartmentGrade[];
  byYear: { year: number; achieved: number }[];
  /** Newest official document across commitments (YYYY-MM-DD). */
  latestEvidenceDate?: string;
}

export type DeliveryStage = 'pledged' | 'announced' | 'funded' | 'ordered' | 'launched' | 'delivering';

/** One dated official document supporting a delivery stage. */
export interface CommitmentEvidence {
  id: number;
  commitmentId: number;
  stage: Exclude<DeliveryStage, 'pledged'>;
  date: string;
  summary: string;
  publisher: string;
  url: string;
  /** "partial" = covers only part of the pledge (one component, area or phase). */
  coverage: 'full' | 'partial';
}

export interface Commitment {
  id: number;
  departmentSlug: string;
  title: string;
  description?: string;
  kind?: string;
  status: string;
  target?: string;
  sourceUrl?: string;
  districtId?: number | null;
  departmentName?: string;
  stage?: DeliveryStage;
  stagePartial?: boolean;
  /** Official terms where they differ from the pledge, with their source. */
  govVersion?: string;
  govVersionUrl?: string;
  latestEvidenceDate?: string;
  evidence?: CommitmentEvidence[];
}

export interface Achievement {
  id: number;
  departmentSlug: string;
  title: string;
  description?: string;
  achievedOn?: string;
  sourceUrl?: string;
  achievedDate?: string | null;
}

export interface DepartmentAnnouncements {
  slug: string;
  name: string;
  summary: GradeSummary;
  commitments: Commitment[];
  achievements: Achievement[];
}

export type DeliveryRecordType = 'commitment' | 'budget_announcement' | 'scheme';
export type DeliveryRelationshipType = 'funds' | 'implements' | 'continues' | 'supersedes' | 'related';
export type DeliveryRelationshipConfidence = 'high' | 'medium';

/**
 * An editorially reviewed cross-register link. Related records keep their own
 * source and financial meaning; this link is never an instruction to add money.
 */
export interface DeliveryRecordRelationship {
  id: number;
  fiscalYear: string;
  sourceType: DeliveryRecordType;
  sourceId: string;
  sourceLabel?: string;
  targetType: DeliveryRecordType;
  targetId: string;
  targetLabel?: string;
  relationshipType: DeliveryRelationshipType;
  confidence: DeliveryRelationshipConfidence;
  matchBasis: string;
  sourceUrl: string;
  sourceReference?: string;
  note?: string;
  reviewedBy?: string;
  reviewedAt?: string;
  createdAt: string;
  updatedAt: string;
}
