/** An official's assignment to a department/office (with resolved display names). */
export interface OfficialAssignment {
  id: number;
  userId: string;
  userName?: string;
  userEmail?: string;
  departmentSlug?: string;
  departmentName?: string;
  officeId?: number;
  officeName?: string;
  districtId?: number;
  districtName?: string;
  displayLabel: string;
  roleLevel?: 'lead' | 'staff';
  createdAt: string;
  /** Set when this assignment was fabricated on the fly for a pure-admin
   *  caller "acting as" a department lead via `GET /official/me?department=`
   *  — never set on a real (persisted) assignment. */
  synthetic?: boolean;
}

export interface PromoteOfficialRequest {
  userId: string;
  departmentSlug?: string;
  officeId?: number;
  districtId?: number;
  /** Scope the assignment to a ULB or one of its wards (responsible official). */
  localBodyId?: number;
  displayLabel?: string;
  roleLevel?: 'lead' | 'staff';
}
