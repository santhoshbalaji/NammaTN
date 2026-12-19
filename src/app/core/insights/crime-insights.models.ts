/** A generic (label, count) pair returned by all insights list queries. */
export interface LabelCount {
  label: string;
  count: number;
}

/** A (YYYY-MM, count) pair for the monthly trend series. */
export interface MonthCount {
  month: string;
  count: number;
}

/** Aggregate corruption/bribery metrics. */
export interface CrimeCorruption {
  total: number;
  totalDemanded: number;
  totalPaid: number;
  byDepartment: LabelCount[];
  byMethod: LabelCount[];
}

/**
 * Full analytics payload for the Crime & Safety Insights dashboard.
 * Every field is an aggregate — no individual report data is ever present.
 */
export interface CrimeInsights {
  totalReports: number;
  resolutionRate: number;        // % resolved across the 4 categories
  categories: LabelCount[];      // one entry per category slug, fixed order
  trend: MonthCount[];           // last 12 months, all 4 categories
  hotspots: LabelCount[];        // top ~8 districts by count
  topStations: LabelCount[];     // top ~8 police stations by linked report count
  crimeTypes: LabelCount[];      // crime-reporting → crimeType attribute
  incidentTypes: LabelCount[];   // women-safety   → incidentType attribute
  hazardTypes: LabelCount[];     // public-safety  → hazardType attribute
  corruption: CrimeCorruption;
}

/**
 * Compact confidential summary for the home dashboard (staff-only): total issues,
 * how many are confidential, and a per-category breakdown of the confidential ones.
 */
export interface ConfidentialStats {
  totalIssues: number;       // all issues, public + confidential
  confidential: number;      // issues in confidential categories
  byCategory: LabelCount[];  // confidential issues grouped by category
}
