/** A famous place within a district. */
export interface Landmark {
  name: string;
  category?: string;
  location?: string;
  description?: string;
  source?: string;
}

/** Compact district shape for the all-districts dashboard. */
export interface DistrictCard {
  id: number;
  lgdCode: number;
  slug: string;
  name: string;
  nameLocal?: string;
  headquarters?: string;
  region?: string;
  population?: number;
  populationYear?: number;
  areaSqKm?: number;
  literacyRate?: number;
  density?: number;
  knownFor: string[];
  leadingSector?: string;
  topRevenueDepartment?: string;
  topRevenueDepartmentSlug?: string;
  revenueDivisions: number;
  taluks: number;
  villages: number;
  hasProfile: boolean;
}

/** Full district profile for the detail page. */
export interface DistrictProfile {
  id: number;
  slug: string;
  name: string;
  nameLocal?: string;
  headquarters?: string;
  formedYear?: number;
  region?: string;
  areaSqKm?: number;
  population?: number;
  populationYear?: number;
  density?: number;
  literacyRate?: number;
  sexRatio?: number;
  overview?: string;
  knownFor: string[];
  leadingSectors: string[];
  keyIndustries: string[];
  topRevenueDepartment?: string;
  topRevenueDepartmentSlug?: string;
  revenueNote?: string;
  source?: string;
  rivers: string[];
  terrain?: string;
  highways: string[];
  railHubs: string[];
  airports: string[];
  ports: string[];
  geographyNote?: string;
  revenueDivisions: number;
  taluks: number;
  villages: number;
  hasProfile: boolean;
  landmarks: Landmark[];
}
