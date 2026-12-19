// The backend OpenAPI document is the cross-platform contract source of truth.
// Keep only view-specific unions here and re-export the generated domain models
// so Angular, iOS and Android cannot silently drift from the API payload.
export type IndustryTab = 'overview' | 'compare' | 'investment' | 'districts' | 'gis' | 'structure' | 'sources';
/** Retired tab keys still accepted in old links (`?view=agreements|events` → Investment). */
export type LegacyIndustryTab = 'agreements' | 'events';

export type IndustryMapMetric =
  | 'udyamTotal'
  | 'manufacturingGvaCrore'
  | 'committedInvestmentCrore'
  | 'industrialAvailableAcres'
  | 'dataCompletenessPct';

export type {
  DistrictIndustry,
  IndustrialSite,
  IndustriesOverview,
  IndustryCandidate,
  IndustryConstraint,
  IndustryEvidenceCoverage,
  IndustryGap,
  IndustryHeadline,
  IndustryMouDistrict as MouDistrict,
  IndustryMouParty as MouParty,
  IndustryOfficialAggregate,
  IndustryParkRegister,
  IndustryParkRegisterEntry,
  IndustryStateMetric,
  IndustryStructure,
  IndustryStructureAgency,
  IndustryStructureDepartment,
  IndustrySource,
  IndustryStageCount,
  InvestmentEvent,
  InvestmentMou,
} from '../api/generated/models';
