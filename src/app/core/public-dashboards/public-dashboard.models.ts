export interface PublicDashboardCounts {
  total: number;
  open: number;
  verified: number;
  fixPending: number;
  resolved: number;
  disputed: number;
}

export interface PublicTrendPoint {
  month: string;
  reported: number;
  resolved: number;
}

export interface PublicBreakdownRow {
  slug: string;
  name: string;
  nameLocal?: string;
  total: number;
  open: number;
}

export interface PublicAssemblyRow {
  id: number;
  acNumber: number;
  slug: string;
  name: string;
  nameLocal?: string;
  district?: string;
  reservation?: string;
  mlaName?: string;
  mlaParty?: string;
  mlaSource?: string;
  mlaPhotoUrl?: string;
  publicIssues: PublicDashboardCounts;
}

export interface PublicDepartmentRow {
  slug: string;
  name: string;
  shortName?: string;
  category?: string;
  description?: string;
  headquarters?: string;
  website?: string;
  sourceUrl?: string;
  publicIssues: PublicDashboardCounts;
}

export interface PublicMinisterDepartment {
  slug: string;
  name: string;
  shortName?: string;
  category?: string;
  publicIssues: PublicDashboardCounts;
}

export interface PublicMinisterRow {
  id: number;
  slug: string;
  name: string;
  nameLocal?: string;
  position: string;
  ministry: string;
  party?: string;
  constituency?: string;
  photoUrl?: string;
  assemblySlug?: string;
  assemblyNumber?: number;
  assemblyName?: string;
  sourceUrl?: string;
  departments: PublicMinisterDepartment[];
  publicIssues: PublicDashboardCounts;
}

export interface PublicAssemblyDashboard {
  assembly: PublicAssemblyRow;
  trend: PublicTrendPoint[];
  categories: PublicBreakdownRow[];
  departments: PublicBreakdownRow[];
  dataAsOf: string;
  minimumCell: number;
  methodology: string;
}

export interface PublicDepartmentDashboard {
  department: PublicDepartmentRow;
  trend: PublicTrendPoint[];
  categories: PublicBreakdownRow[];
  districts: PublicBreakdownRow[];
  dataAsOf: string;
  minimumCell: number;
  methodology: string;
}

export interface PublicMinisterDashboard {
  minister: PublicMinisterRow;
  trend: PublicTrendPoint[];
  categories: PublicBreakdownRow[];
  districts: PublicBreakdownRow[];
  dataAsOf: string;
  minimumCell: number;
  methodology: string;
}
