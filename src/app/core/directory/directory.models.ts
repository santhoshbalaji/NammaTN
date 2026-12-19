export interface ConstitutionalHead {
  id: number;
  office: string;
  name: string;
  title?: string;
  sortOrder: number;
}

export interface DistrictCollector {
  id: number;
  district: string;
  name: string;
  designation: string;
  phone?: string;
  sortOrder: number;
  officerId?: number;
  districtId?: number;
}

export interface DivisionOfficer {
  divisionId: number;
  name: string;
  designation?: string;
  /** Always empty now: contact details are never stored (see source). */
  phone?: string;
  /** Always empty now: contact details are never stored (see source). */
  email?: string;
  /** The official district page this officer was read from. */
  source?: string;
}

/** Summary returned by the global tn.gov.in sync. Keys are present only for sources that succeeded. */
export interface DirectorySyncResult {
  secretaries?: number;
  collectors?: number;
  heads?: number;
  hods?: number;
  /** IAS/IPS officers matched to department org-tree posts (HOD/Senior level). */
  officers?: number;
  divisionOfficers?: number;
}
