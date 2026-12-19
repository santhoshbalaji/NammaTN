/** One Tamil Nadu government programme/scheme with its budget allocation. */
export type SchemeAmountType = 'annual_allocation' | 'estimated_cost' | 'total_cost';

export interface Scheme {
  id: number;
  slug: string;
  fiscalYear: string;
  name: string;
  departmentSlug: string;
  departmentName: string;
  sector: string;
  allocation: number;
  status: 'on-going' | 'new' | string;
  category: string;
  description: string;
  geographyScope: 'statewide' | 'named_district_reference' | string;
  districtSlugs: string[];
  amountType: SchemeAmountType | string;
  amountNote?: string;
  sourceUrl: string;
}
