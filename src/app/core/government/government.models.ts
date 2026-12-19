export interface GovernmentOfficial {
  id: number;
  name: string;
  nameLocal?: string;
  position: string;
  ministry: string;
  party: string;
  constituency: string;
  acId?: number | null;
  photoUrl?: string;
  phone?: string;
  email?: string;
  sortOrder: number;
}
