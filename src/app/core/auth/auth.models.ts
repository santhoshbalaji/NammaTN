export interface User {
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
  talukId: number | null;
  villageId: number | null;
  assemblyConstituencyId: number | null;
}

export interface LoginRequest {
  email: string;
  password: string;
}
