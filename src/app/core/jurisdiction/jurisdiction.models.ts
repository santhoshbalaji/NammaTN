export interface JurisdictionSummary {
  districts: number;
  revenueDivisions: number;
  taluks: number;
  villages: number;
}

export interface District {
  id: number;
  lgdCode: number;
  name: string;
  nameLocal?: string;
  revenueDivisions: number;
  taluks: number;
  villages: number;
}

export interface RevenueDivision {
  id: number;
  name: string;
  taluks: number;
  villages: number;
}

export interface Taluk {
  id: number;
  lgdCode: number;
  name: string;
  nameLocal?: string;
  revenueDivision?: string;
  revenueDivisionId?: number;
  villages: number;
}

export interface Village {
  id: number;
  lgdCode?: string;
  name: string;
  nameLocal?: string;
  census2011Code?: string;
}
