import { AISService } from './ais-officer.models';

/** The kinds of posts an AIS officer can be mapped onto, keyed by stable entity id. */
export type AssignTargetType = 'org_member' | 'district_collector' | 'division_officer';

/** A post → officer mapping, with the officer's display fields joined in. */
export interface OfficerAssignment {
  targetType: AssignTargetType;
  /** org_members.id | districts.id | revenue_divisions.id depending on targetType. */
  targetId: number;
  officerId: number;
  officerName: string;
  officerService: AISService;
  officerDesignation?: string;
}
