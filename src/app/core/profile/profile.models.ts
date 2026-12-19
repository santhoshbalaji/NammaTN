export interface UserProfile {
  id: string;
  email: string;
  displayName: string;
  avatarUrl: string;
  roles: string[];
  authProvider: string;
  createdAt: string;
  phone: string;
  address: string;
  districtId: number | null;
  districtName: string;
  talukId: number | null;
  talukName: string;
  villageId: number | null;
  villageName: string;
  assemblyConstituencyId: number | null;
  assemblyConstituencyName: string;
  acNumber: number;
}

export interface UpdateProfileRequest {
  phone: string;
  address: string;
  districtId: number | null;
  talukId: number | null;
  villageId: number | null;
  assemblyConstituencyId: number | null;
}

export interface LocationResolution {
  districtId: number | null;
  districtName: string;
  talukId: number | null;
  talukName: string;
  villageId: number | null;
  villageName: string;
  assemblyConstituencyId: number | null;
  assemblyConstituencyName: string;
  /** ULB ward containing the point (urban only; e.g. wardName "Ward 52"). */
  wardId: number | null;
  wardName: string;
  wardZone: string;
  /** The urban local body containing the point (corporation/municipality/town panchayat). */
  localBodyId: number | null;
  localBodyName: string;
  localBodyKind: string;
}

export interface AssemblyConstituency {
  id: number;
  number: number;
  name: string;
  nameLocal?: string;
  reservation: string;
  mlaName?: string;
  mlaParty?: string;
  districtId?: number;
  districtName?: string;
}
