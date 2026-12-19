/** A government office location in the revenue-administration hierarchy. */
export interface Office {
  id: number;
  level: 'collectorate' | 'department' | 'rdo' | 'taluk';
  name: string;
  designation?: string;
  districtId?: number;
  revenueDivisionId?: number;
  talukId?: number;
  talukName?: string;
  departmentSlug?: string;
  address?: string;
  city?: string;
  pincode?: string;
  phone?: string;
  email?: string;
  latitude?: number;
  longitude?: number;
  website?: string;
  source?: string;
  currentOfficerId?: number;
  currentOfficerName?: string;
  currentOfficerDesignation?: string;
}

/** Offices in a district: the Collectorate, department HQs physically located there,
 *  every Taluk (Tahsildar) office, and the VAO office count (one per revenue village). */
export interface DistrictOffices {
  collectorate?: Office;
  departments: Office[];
  rdoOffices: Office[];
  talukOffices: Office[];
  vaoOffices: number;
}

/** State-wide office counts by level. */
export interface OfficeSummary {
  collectorates: number;
  departments: number;
  talukOffices: number;
  vaoOffices: number;
}
