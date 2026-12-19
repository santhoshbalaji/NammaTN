/**
 * Reusable insights payload for the department/health/police portals — one
 * shape served by each portal's own `GET .../insights` endpoint so the
 * shared `<app-portal-insights>` component can render any of them.
 */
export interface OfficialInsightsScope {
  statewide: boolean;
  districtName: string;
}

export interface OfficialInsightsKpi {
  total: number;
  open: number;
  resolvedRate: number;
  medianResolutionDays: number;
  p90ResolutionDays: number;
  avgAckHours: number;
  avgRating: number;
}

export interface OfficialInsightsTrendPoint {
  month: string;
  opened: number;
  resolved: number;
}

export interface OfficialInsightsCategorySeverity {
  category: string;
  low: number;
  medium: number;
  high: number;
  critical: number;
  total: number;
}

export interface OfficialInsightsAgingBucket {
  label: string;
  count: number;
}

export interface OfficialInsightsPipelineStage {
  label: string;
  count: number;
}

export interface OfficialInsightsDistrictRow {
  districtId: number;
  name: string;
  total: number;
  open: number;
  breached: number;
  resolvedRate: number;
  medianResolutionDays: number;
}

export interface OfficialInsightsSatisfaction {
  avgRating: number;
  ratingCount: number;
  ratingHistogram: { label: string; count: number }[];
  resolvedCount: number;
  communityConfirmedRate: number;
  contestedRate: number;
}

export interface OfficialInsights {
  scope: OfficialInsightsScope;
  kpi: OfficialInsightsKpi;
  trend: OfficialInsightsTrendPoint[];
  categorySeverity: OfficialInsightsCategorySeverity[];
  aging: OfficialInsightsAgingBucket[];
  pipeline: OfficialInsightsPipelineStage[];
  byDistrict: OfficialInsightsDistrictRow[];
  satisfaction: OfficialInsightsSatisfaction;
}
