export interface RepAssignment {
  id: number;
  userId: string;
  userName?: string;
  userEmail?: string;
  kind: 'mla' | 'mp';
  acId?: number;
  acName?: string;
  pcId?: number;
  pcName?: string;
  displayLabel: string;
  createdAt: string;
}

export interface AssignRepRequest {
  userId: string;
  kind: 'mla' | 'mp';
  acId?: number;
  pcId?: number;
  displayLabel?: string;
}

/** A parliamentary constituency for the admin MP-assignment picker. */
export interface PCOption {
  id: number;
  number: number;
  name: string;
  mpName?: string;
  mpParty?: string;
}

// ── MLA Command Centre (seat-scoped analytics) ───────────────────────────────

/** The assembly seat a command-centre payload is scoped to. Carries BOTH the
 *  AC row id (issue scoping) and the ECI acNumber (boundary layer key). */
export interface RepSeat {
  acId: number;
  acNumber: number;
  name: string;
  slug: string;
}

/** One routed department's open-load snapshot in the seat (service track). */
export interface RepDepartmentRow {
  slug: string;
  label: string;
  open: number;
  oldestDays: number;
  total: number;
}

/** One ward's (urban) or revenue village's (rural) rollup in the seat. */
export interface RepWardRow {
  /** local_bodies row id for ULB-ward rows; 0 for village/Unattributed rows. */
  wardId: number;
  label: string;
  total: number;
  open: number;
  medianDays: number;
}

/** Badged-reply coverage over the seat's community-verified backlog. */
export interface RepEngagement {
  verifiedTotal: number;
  verifiedReplied: number;
  responseCoverage: number;
  medianFirstReplyDays: number;
  repliesByMonth: { label: string; count: number }[];
}
