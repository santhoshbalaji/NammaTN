// Energy Department portal — shared client models. These mirror the Go response
// shapes in backend/internal/store/energy_assets.go and handler/energy.go.

/** Portal tier for the signed-in energy official (from GET /energy-portal/me). */
export type EnergyTier = 'ministry' | 'circle' | 'substation';

export interface EnergyPortalContext {
  tier: EnergyTier;
  scopeLabel: string;
  districtIds: number[];
  canManage: boolean;
  canEditKpis: boolean;
}

/** One statewide grid KPI snapshot. */
export interface EnergyKpis {
  asOf: string;
  peakDemandMetMw?: number;
  peakDemandMw?: number;
  energyShortfallPct?: number;
  atcLossesPct?: number;
  renewableSharePct?: number;
  collectionEfficiencyPct?: number;
  source?: string;
  note?: string;
}

/** Installed capacity aggregated by fuel type. */
export interface GenerationMixSlice {
  fuelType: string;
  installedMw: number;
  stations: number;
}

/** Substation-network roll-up (part of EnergyOverview). */
export interface GridSummary {
  substationCapacityMva: number;
  transmissionCount: number;
  distributionCount: number;
  transmissionCapacityMva: number;
  distributionCapacityMva: number;
  avgLoadPct?: number;
  loadedSubstations: number;
}

/** The public headline aggregate (GET /energy/overview). */
export interface EnergyOverview {
  kpis?: EnergyKpis;
  generationMix: GenerationMixSlice[];
  totalInstalledMw: number;
  substations: number;
  generationSites: number;
  openComplaints: number;
  grid: GridSummary;
}

/** One substation ranked by peak-load utilisation (GET /energy/substations/most-loaded). */
export interface SubstationLoad {
  id: number;
  name: string;
  voltageKv?: number;
  utility?: string;
  circleName?: string;
  districtName?: string;
  capacityMva: number;
  maxDemandMva: number;
  loadPct: number;
}

/** One generation station (GET /energy/generation). */
export interface GenerationStation {
  id: number;
  name: string;
  nameLocal?: string;
  fuelType: string;
  utility?: string;
  installedMw?: number;
  commissionedYear?: number;
  districtName?: string;
  latitude?: number;
  longitude?: number;
}

/** Substation for the map marker + register table (GET /energy/substations/points). */
export interface SubstationPoint {
  id: number;
  name: string;
  nameLocal?: string;
  voltageKv?: number;
  utility?: string;
  circleName?: string;
  capacityMva?: number;
  maxDemandMva?: number;
  transformerCount?: number;
  inFeederCount?: number;
  outFeederCount?: number;
  districtName?: string;
  latitude: number;
  longitude: number;
  openIssues: number;
}

/** One substation with its issue track record (GET /energy/substations/{id}). */
export interface SubstationDetail {
  id: number;
  name: string;
  nameLocal?: string;
  voltageKv?: number;
  utility?: string;
  circleName?: string;
  capacityMva?: number;
  maxDemandMva?: number;
  transformerCount?: number;
  inFeederCount?: number;
  outFeederCount?: number;
  inFeeders?: string[];
  districtId?: number;
  districtName?: string;
  talukId?: number;
  talukName?: string;
  latitude?: number;
  longitude?: number;
  openIssues: number;
  resolvedIssues: number;
  ownerDepartmentSlug: string;
  ownerDepartmentName: string;
}

/** Request body for creating/correcting a substation. */
export interface ManageSubstationRequest {
  name?: string;
  nameLocal?: string;
  voltageKv?: number;
  utility?: string;
  circleName?: string;
  capacityMva?: number;
  latitude?: number;
  longitude?: number;
}

/** Fuel types accepted for a generation station. */
export const GENERATION_FUEL_TYPES = ['thermal', 'lignite', 'gas', 'hydro', 'wind', 'solar', 'nuclear', 'biomass'] as const;
export type GenerationFuelType = typeof GENERATION_FUEL_TYPES[number];

/** Request body for creating/editing a generation station. */
export interface ManageGenerationRequest {
  name?: string;
  nameLocal?: string;
  fuelType?: string;
  utility?: string;
  installedMw?: number;
  commissionedYear?: number;
  latitude?: number;
  longitude?: number;
}

/** Request body for a grid-KPI snapshot upsert. */
export interface KpiRequest {
  asOf: string;
  peakDemandMetMw?: number;
  peakDemandMw?: number;
  energyShortfallPct?: number;
  atcLossesPct?: number;
  renewableSharePct?: number;
  collectionEfficiencyPct?: number;
  source?: string;
  note?: string;
}

// ── Official statistics (GET /energy/stats) ────────────────────────────────

/** One state's installed capacity by fuel (MW), CEA location-wise. */
export interface EnergyStateCapacity {
  state: string;
  coalMw: number;
  ligniteMw: number;
  gasMw: number;
  dieselMw: number;
  hydroMw: number;
  resMw: number;
  nuclearMw: number;
  totalMw: number;
  renewableSharePct: number;
}

export interface EnergyCapacityStats {
  asOf: string;
  sourceUrl: string;
  states: EnergyStateCapacity[];
  stateSectorMw: number;
  privateSectorMw: number;
  centralSectorMw: number;
}

/** Tamil Nadu's renewable capacity by source (MNRE). */
export interface EnergyRenewables {
  asOf: string;
  sourceUrl: string;
  solarGroundMw: number;
  solarRooftopMw: number;
  solarOffgridMw: number;
  solarMw: number;
  windMw: number;
  bioMw: number;
  smallHydroMw: number;
  largeHydroMw: number;
  totalMw: number;
}

export interface EnergyDailyPoint {
  date: string;
  demandMetMw: number;
  peakShortageMw: number;
  energyMetMu: number;
  energyShortageMu: number;
}

export interface EnergyStatePeak {
  state: string;
  date: string;
  demandMetMw: number;
  energyMetMu: number;
}

export interface EnergyUtilityStats {
  year: string;
  utility: string;
  atcLossPct?: number;
  collectionEfficiencyPct?: number;
  billingEfficiencyPct?: number;
  sourceUrl: string;
  sourcePage?: string;
}

export interface EnergySourceStatus {
  key: string;
  name: string;
  publisher: string;
  url: string;
  cadence: string;
  methodology?: string;
  dataAsOf?: string;
  lastSuccessAt?: string;
}

/** One annual comparison measure across the peer states (its own year and source). */
export interface EnergyPeerMeasure {
  key: 'atc' | 'hoursRural' | 'hoursUrban' | 'perCapita' | 'rooftop' | string;
  unit: string;
  periodLabel: string;
  sourceUrl: string;
  sourcePage?: string;
  values: { state: string; value: number }[];
  india?: number;
}

/** A state-owned distribution utility's annual integrated rating (PFC/MoP). */
export interface EnergyUtilityGrade {
  state: string;
  utility: string;
  grade: string;
  score: number;
  /** Rank among all rated utilities (`gradesOf`). */
  rank: number;
}

export interface EnergyAnnualPeers {
  measures: EnergyPeerMeasure[];
  grades: EnergyUtilityGrade[];
  gradesOf: number;
  gradesYear: string;
  gradesUrl: string;
  gradesPages: string;
}

export interface EnergyStats {
  capacity?: EnergyCapacityStats;
  renewables?: EnergyRenewables;
  daily: { sourceUrl: string; points: EnergyDailyPoint[]; peers: EnergyStatePeak[] };
  utility?: EnergyUtilityStats;
  annual?: EnergyAnnualPeers;
  sources: EnergySourceStatus[];
}

// ── Data sources (staff source health) ──────────────────────────────────────

/** ok · late (automatic, behind) · failing (automatic, last refresh failed) ·
 *  due (reviewed by hand: a newer edition may be out) · nodata. */
export type EnergySourceHealthStatus = 'ok' | 'late' | 'failing' | 'due' | 'nodata';

/** Plain-words reason for a failed automatic refresh. */
export type EnergySourceErrorKind = 'timeout' | 'unreachable' | 'not_published' | 'not_report' | 'layout' | 'site_error' | 'other';

/** One official source behind /energy, as the staff Data sources screen shows it. */
export interface EnergySourceHealth {
  key: string;
  name: string;
  publisher: string;
  url: string;
  cadence: string;
  automatic: boolean;
  status: EnergySourceHealthStatus;
  dataAsOf?: string;
  expectedAsOf?: string;
  nextCheck?: string;
  nextRefreshAt?: string;
  lastAttemptAt?: string;
  lastSuccessAt?: string;
  lastChangedAt?: string;
  values: number;
  errorKind?: EnergySourceErrorKind;
  errorDetail?: string;
}

export interface EnergySourceHealthReport {
  checkedAt: string;
  canRefresh: boolean;
  sources: EnergySourceHealth[];
}

export interface EnergySourceRefreshResult {
  message: string;
  ok: boolean;
  source: EnergySourceHealth;
}
