import {
  LucideBuilding2,
  LucideHeartPulse,
  LucideFlag,
  LucideChartColumn,
  LucideUsers,
  LucideMapPin,
  LucideShield,
  LucideDatabase,
  LucideLandmark,
  LucideWaves,
  LucideRoute,
  LucideBell,
  LucideCompass,
  LucideDroplets,
  LucideHouse,
  LucideLandPlot,
  LucideZap,
  LucideBriefcase,
  LucideGraduationCap,
  LucideHandCoins,
  LucideFactory,
  type LucideIcon
} from '@lucide/angular';

/**
 * The civic-module registry — ONE source of truth for every "understand your
 * government & state" surface a citizen can browse. The shell's Explore section,
 * the /explore hub tiles, and the location-aware slivers on Home are all built
 * from this list, so adding a future department/module is a single entry here
 * (no new sidebar root, no bespoke wiring).
 */
export type CivicModuleGroup = 'Governance' | 'Services' | 'Geography';

export interface CivicModule {
  /** Stable id (also used for tracking in @for loops). */
  id: string;
  label: string;
  /** Tamil label, shown alongside the English one where space allows. */
  labelTa?: string;
  icon: LucideIcon;
  route: string;
  blurb: string;
  group: CivicModuleGroup;
  /** True when the module can show an "in your area" slice once a citizen has
   *  saved their district — these get a Home sliver and a badge in Explore. */
  placeAware: boolean;
  /** App-config feature flag that must be on for this module to render. */
  flag?: string;
  status: 'live' | 'beta' | 'soon';
}

/** Display order within Explore — groups render in this order. */
export const CIVIC_MODULE_GROUPS: CivicModuleGroup[] = ['Governance', 'Services', 'Geography'];

export const CIVIC_MODULES: CivicModule[] = [
  {
    id: 'government',
    label: 'Government',
    labelTa: 'அரசு',
    icon: LucideBuilding2,
    route: '/government',
    blurb: 'Departments, officers & accountability',
    group: 'Governance',
    placeAware: false,
    status: 'live'
  },
  {
    id: 'announcements',
    label: 'Commitments & delivery',
    icon: LucideFlag,
    route: '/announcements',
    blurb: 'Promises, budget announcements, schemes & evidence',
    group: 'Governance',
    placeAware: false,
    status: 'live'
  },
  {
    id: 'budget',
    label: 'Budget & spending',
    labelTa: 'நிதிநிலை',
    icon: LucideChartColumn,
    route: '/budget',
    blurb: 'Live state budget — allocation vs expenditure',
    group: 'Governance',
    placeAware: false,
    status: 'live'
  },
  {
    id: 'industries',
    label: 'Industries & investment',
    labelTa: 'தொழில் & முதலீடு',
    icon: LucideFactory,
    route: '/industries',
    blurb: 'District businesses, MoUs, jobs, project stages & industrial GIS',
    group: 'Governance',
    placeAware: true,
    flag: 'industriesObservatory',
    status: 'beta'
  },
  {
    id: 'makkal-arangam',
    label: 'NammaTN Makkal Arangam',
    labelTa: 'நம்ம TN மக்கள் அரங்கம்',
    icon: LucideUsers,
    route: '/makkal-arangam',
    blurb: 'Start or sign a public petition',
    group: 'Governance',
    placeAware: false,
    status: 'live'
  },
  {
    id: 'hospitals',
    label: 'Hospitals',
    icon: LucideHeartPulse,
    route: '/hospitals',
    blurb: 'Government hospitals, facilities & staff',
    group: 'Services',
    placeAware: true,
    status: 'live'
  },
  {
    id: 'police',
    label: 'Police',
    icon: LucideShield,
    route: '/government/police',
    blurb: 'Find your station, report an issue & officer directory',
    group: 'Services',
    placeAware: false,
    status: 'live'
  },
  {
    id: 'water-resources',
    label: 'Water Bodies & Dams',
    labelTa: 'நீர்நிலைகள் & அணைகள்',
    icon: LucideWaves,
    route: '/water-resources',
    blurb: 'Tanks, lakes & dams near you — with citizen reports on each',
    group: 'Services',
    placeAware: true,
    status: 'live'
  },
  {
    id: 'roads',
    label: 'Roads & Highways',
    labelTa: 'சாலைகள் & நெடுஞ்சாலைகள்',
    icon: LucideRoute,
    route: '/roads',
    blurb: 'District road scorecard, highway divisions & minor ports',
    group: 'Services',
    placeAware: true,
    status: 'live'
  },
  {
    id: 'energy',
    label: 'Power & Energy',
    labelTa: 'மின்சாரம் & ஆற்றல்',
    icon: LucideZap,
    route: '/energy',
    blurb: 'Grid status, power-source mix, substations & track power complaints',
    group: 'Services',
    placeAware: true,
    status: 'live'
  },
  {
    id: 'natural-resources',
    label: 'Mines & minerals',
    labelTa: 'சுரங்கங்கள் & கனிமங்கள்',
    icon: LucideLandPlot,
    route: '/natural-resources',
    blurb: 'Quarries & leases, illegal-mining reports, budget, schemes & officers',
    group: 'Geography',
    placeAware: true,
    status: 'live'
  },
  {
    id: 'workforce',
    label: 'Government workforce',
    labelTa: 'அரசு பணியாளர்கள்',
    icon: LucideBriefcase,
    route: '/workforce',
    blurb: 'AIS cadre counts, state establishment & key-post eligibility, by department',
    group: 'Governance',
    placeAware: false,
    status: 'live'
  },
  {
    id: 'tamil-nadu',
    label: 'Districts & map',
    labelTa: 'மாவட்டங்கள்',
    icon: LucideMapPin,
    route: '/tamil-nadu',
    blurb: 'All 38 districts, local offices & map',
    group: 'Geography',
    placeAware: true,
    status: 'live'
  },
  {
    id: 'my-ward',
    label: 'Who runs my ward now?',
    labelTa: 'என் வார்டு இப்போது யார் பொறுப்பில்?',
    icon: LucideHouse,
    route: '/my-ward',
    blurb: 'Councillors by ward, and officers in charge of towns & villages',
    group: 'Governance',
    placeAware: false,
    status: 'live'
  },
  {
    id: 'my-area',
    label: 'My Area',
    labelTa: 'என் பகுதி',
    icon: LucideBell,
    route: '/my-area',
    blurb: 'Dam levels, holidays and news of the districts you follow',
    group: 'Geography',
    placeAware: false,
    status: 'live'
  },
  {
    id: 'jobs',
    label: 'Government jobs',
    labelTa: 'அரசு வேலைகள்',
    icon: LucideBriefcase,
    route: '/jobs',
    blurb: 'Jobs open now in your district, TNPSC and TRB',
    group: 'Services',
    placeAware: false,
    status: 'live'
  },
  {
    id: 'exams',
    label: 'Which government jobs suit me?',
    labelTa: 'எனக்கு ஏற்ற அரசு வேலைகள் எவை?',
    icon: LucideGraduationCap,
    route: '/exams',
    blurb: 'Age limit, qualification and stages of the big exams',
    group: 'Services',
    placeAware: false,
    status: 'live'
  },
  {
    id: 'benefits',
    label: 'Which benefits can I get?',
    labelTa: 'எனக்கு எந்த அரசு உதவிகள் கிடைக்கும்?',
    icon: LucideHandCoins,
    route: '/benefits',
    blurb: 'Pensions, scholarships, loans and how to apply',
    group: 'Services',
    placeAware: false,
    status: 'live'
  },
  {
    id: 'dams',
    label: 'Dam levels today',
    labelTa: 'இன்றைய அணை நீர்மட்டம்',
    icon: LucideDroplets,
    route: '/dams',
    blurb: 'Water level and storage of 89 dams, every day',
    group: 'Geography',
    placeAware: false,
    status: 'live'
  },
  {
    id: 'visit',
    label: 'Visit Tamil Nadu',
    labelTa: 'தமிழ்நாட்டைக் காணுங்கள்',
    icon: LucideCompass,
    route: '/visit',
    blurb: 'Temple timings, pilgrim circuits, day trips & festival dates',
    group: 'Geography',
    placeAware: false,
    status: 'live'
  },
  {
    id: 'heritage',
    label: 'Heritage & history',
    labelTa: 'மரபு & வரலாறு',
    icon: LucideLandmark,
    route: '/heritage',
    blurb: 'Monuments, temples & forts on the map — Sangam age to today',
    group: 'Geography',
    placeAware: false,
    status: 'live'
  },
  {
    id: 'open-data',
    label: 'Open data',
    icon: LucideDatabase,
    route: '/open-data',
    blurb: 'Download civic datasets (CSV / GeoJSON)',
    group: 'Geography',
    placeAware: false,
    flag: 'openData',
    status: 'live'
  }
];
