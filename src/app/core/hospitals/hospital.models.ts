export type HospitalType = 'Medical College' | 'District' | 'Taluk' | 'CHC' | 'PHC' | 'ESI' | 'AYUSH' | 'Government Hospital';

export interface HospitalFacilityGroup {
  category: string;
  items: string[];
}

export interface HospitalStaff {
  name: string;
  designation: string;
  department: string;
  specialty?: string;
  consultingHours?: string;
  onDuty?: boolean;
  presentToday?: boolean;
}

export interface HospitalBedWard {
  ward: string;
  total: number;
  available: number;
}

export interface Hospital {
  id: number;
  name: string;
  nameLocal: string;
  hospitalType: HospitalType;
  districtId?: number;
  districtName: string;
  talukName: string;
  address: string;
  phone: string;
  website: string;
  bedsTotal: number;
  is24h: boolean;
  isEmergency: boolean;
  accreditation: string[];
  specialties: string[];
  latitude?: number;
  longitude?: number;
  bedsAvailable?: number | null;
  isDistrictHead?: boolean;
  updatedAt?: string;
  updatedByName?: string;
  /** When bed availability was last reported (ISO); null/undefined = never. */
  bedsUpdatedAt?: string | null;
  /** Staff-roster counts from the list endpoint (undefined on other endpoints). */
  doctorsTotal?: number | null;
  doctorsPresent?: number | null;
}

/** Minimal, coordinate-bearing hospital record for map markers (GET /hospitals/points). */
export interface HospitalPoint {
  id: number;
  name: string;
  type: string;
  latitude: number;
  longitude: number;
}

export interface HospitalDetail extends Hospital {
  facilities: HospitalFacilityGroup[];
  staff: HospitalStaff[];
  bedWards: HospitalBedWard[];
  treatments: string[];
  opdHours: string;
  visitingHours: string;
}

export interface HospitalStats {
  total: number;
  districts: number;
  medicalColleges: number;
  phcs: number;
  byType: Record<string, number>;
}

export interface HospitalManager {
  id: number;
  userId: string;
  userName?: string;
  userEmail?: string;
  hospitalId: number;
  hospitalName?: string;
  displayLabel: string;
  createdAt: string;
}

/** Full editable record for the health-department master-list CRUD. */
export interface HospitalWriteInput {
  name: string;
  nameLocal: string;
  hospitalType: HospitalType;
  districtId: number | null;
  talukName: string;
  address: string;
  phone: string;
  website: string;
  bedsTotal: number;
  bedsAvailable: number | null;
  is24h: boolean;
  isEmergency: boolean;
  specialties: string[];
  accreditation: string[];
  latitude: number | null;
  longitude: number | null;
  isDistrictHead: boolean;
}

export interface HospitalDistrictOfficer {
  id: number;
  userId: string;
  userName?: string;
  userEmail?: string;
  districtId: number;
  districtName?: string;
  displayLabel: string;
  createdAt: string;
}

export interface HospitalUpdateInput {
  phone: string;
  website: string;
  address: string;
  talukName: string;
  bedsTotal: number;
  bedsAvailable: number | null;
  is24h: boolean;
  isEmergency: boolean;
  specialties: string[];
  accreditation: string[];
  facilities: HospitalFacilityGroup[];
  staff: HospitalStaff[];
  bedWards: HospitalBedWard[];
  treatments: string[];
  opdHours: string;
  visitingHours: string;
}
