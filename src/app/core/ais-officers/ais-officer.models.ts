export type AISService = 'IAS' | 'IPS' | 'IFS';

/** An All India Services officer of the Tamil Nadu cadre (master-list record). */
export interface AISOfficer {
  postingSourceUrl?: string;
  postingCheckedOn?: string;
  postingAsOf?: string;
  postingReviewStatus?: string;
  postingNote?: string;
  id: number;
  name: string;
  nameLocal?: string;
  service: AISService;
  batchYear?: number;
  cadre: string;
  designation: string;
  currentPosting: string;
  level?: string;
  homeState?: string;
  phone?: string;
  email?: string;
  photoUrl?: string;
  status: string;
  sortOrder: number;
}

/** Create / update payload. */
export interface AISOfficerInput {
  name: string;
  nameLocal?: string;
  service: AISService;
  batchYear?: number;
  cadre?: string;
  designation?: string;
  currentPosting?: string;
  level?: string;
  homeState?: string;
  phone?: string;
  email?: string;
  photoUrl?: string;
  status?: string;
  sortOrder?: number;
}

export const AIS_SERVICES: AISService[] = ['IAS', 'IPS', 'IFS'];

export const AIS_SERVICE_NAMES: Record<AISService, string> = {
  IAS: 'Indian Administrative Service',
  IPS: 'Indian Police Service',
  IFS: 'Indian Forest Service'
};

export const AIS_STATUSES = ['Active', 'On Deputation', 'On Leave', 'Awaiting Posting', 'Retired'];

export const AIS_LEVELS = [
  'Apex Scale',
  'Above Super Time Scale',
  'Super Time Scale',
  'Selection Grade',
  'Junior Administrative Grade',
  'Senior Time Scale',
  'Junior Time Scale'
];
