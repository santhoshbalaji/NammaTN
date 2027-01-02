import type { HeritageSite, Trip } from '../heritage/heritage.models';
import type { HospitalDetail } from '../hospitals/hospital.models';
import type { MineralAssetDetail, MineralType } from '../mineral-assets/mineral-asset.models';
import type { Petition } from '../petitions/petition.service';
import type { PoliceStationDetail, PoliceStationRecord, PoliceStructureNode, PoliceUnit } from '../police/police.models';
import type { PublicAssemblyRow, PublicDepartmentRow, PublicMinisterRow } from '../public-dashboards/public-dashboard.models';
import type { DamRow } from '../areas/area.models';
import type { WaterAssetDetail } from '../water-assets/water-asset.models';
import type { PlaceKind, WardPlace } from '../wards/ward.models';
import type { SubstationDetail } from '../../pages/energy-portal/energy-portal.models';
import type { PageMeta } from './meta.service';

/**
 * Search-result titles and descriptions for the record pages that carry most of
 * NammaTN's Google traffic (police offices/stations, hospitals, ministers,
 * constituencies). They used to share one generic title per template ("Police
 * office · NammaTN") and the site-wide description, so every page looked the
 * same in results. Pure functions so they're unit-tested; all wording goes
 * through i18n (Tamil entries in translations.ts).
 *
 * Deliberately no drift-prone facts (phone numbers, timings) in snippets, and
 * no party labels — the platform is independent of all parties.
 *
 * KEEP IN STEP with backend/internal/handler/seo_meta.go: the backend renders
 * the same titles/descriptions into the raw HTML of the app shell (nginx SSI),
 * so crawlers see per-page meta before the app boots. Its Tamil strings are
 * checked against translations.ts by seo_head_test.go.
 */
export interface MetaI18n {
  t(key: string): string;
  lang?(): string;
  tf(key: string, params: Record<string, string | number>): string;
  /** Local-language variant when the UI is Tamil and one exists (I18nService.pick). */
  pick?(en: string, local?: string | null): string;
}

function pickName(i18n: MetaI18n, en: string, local?: string | null): string {
  return i18n.pick ? i18n.pick(en, local) : en;
}

/**
 * Generic tokens some source layers use instead of a real name ("NA", "-",
 * "Tank", "Unnamed"). A record named only that is too thin to index: its page
 * stays reachable but is marked noindex (client + server) and kept out of the
 * sitemap. Mirrors seoPlaceholderName in seo_meta.go.
 */
const PLACEHOLDER_NAMES = new Set([
  'NA', 'NONE', 'NIL', 'NULL', 'UNNAMED', 'UNKNOWN', 'NONAME', 'NAME',
  'TANK', 'ERI', 'KULAM', 'POND', 'LAKE', 'RESERVOIR', 'WATERBODY',
  'SUBSTATION', 'SS', 'QUARRY', 'LEASE',
]);

export function isPlaceholderName(name?: string | null): boolean {
  const v = (name ?? '').trim();
  if (!/\p{L}/u.test(v)) return true;
  return PLACEHOLDER_NAMES.has(v.toUpperCase().replace(/[^\p{L}\p{N}]/gu, ''));
}

/** "COIMBATORE CITY" → "Coimbatore City"; leaves mixed-case text alone. */
export function titleCase(s: string): string {
  const v = (s ?? '').trim();
  if (!v || /[a-z]/.test(v)) return v;
  const cased = v.toLowerCase().replace(/(^|[\s\-(/.])([a-z])/g, (_m, sep: string, c: string) => sep + c.toUpperCase());
  // Minor words stay lower-case mid-title ("Inspector General of Police").
  return cased.replace(/(?<=\s)(Of|And|The|For|In|At|On|To)(?=\s)/g, (w) => w.toLowerCase());
}

/** Clip a title to fit a search result (~60 chars) at a word boundary. */
export function clipTitle(s: string, max = 62): string {
  return clip(s, max);
}

/** "Chennai, Chennai" → "Chennai": join place parts, dropping repeats. */
function places(...parts: (string | undefined)[]): string {
  const out: string[] = [];
  for (const p of parts) {
    const v = p ? titleCase(p) : '';
    if (v && !out.some((o) => o.toLowerCase() === v.toLowerCase())) out.push(v);
  }
  return out.join(', ');
}

/** Keep descriptions inside Google's ~160-character snippet. */
export function clip(s: string, max = 158): string {
  const v = s.replace(/\s+/g, ' ').trim();
  if (v.length <= max) return v;
  const cut = v.slice(0, max - 1);
  return cut.slice(0, Math.max(cut.lastIndexOf(' '), max - 20)).replace(/[,;:\s—-]+$/, '') + '…';
}

export function policeOfficeMeta(u: PoliceUnit, i18n: MetaI18n): PageMeta {
  const place = titleCase(u.name);
  const title =
    u.unitType === 'District'
      ? i18n.tf('{place} district police officers list — SP, DSPs & contacts', { place })
      : u.unitType === 'City'
        ? i18n.tf('{place} police officers list — DCPs, ACPs & contacts', { place })
        : i18n.tf('{unit} officers list & contacts', { unit: u.displayName || place });
  const head = u.head ? `${titleCase(u.head.designation)} ${u.head.name}`.trim() : '';
  const stations = u.stationCount > 0 ? i18n.tf(' and {n} police stations', { n: u.stationCount }) : '';
  const description = head
    ? i18n.tf('{place} police: {n} officers led by {head}{stations}, with designations and office contacts. Independent public record on NammaTN.', {
        place,
        n: u.officerCount,
        head,
        stations,
      })
    : i18n.tf('{place} police: {n} officers{stations}, with designations and office contacts. Independent public record on NammaTN.', {
        place,
        n: u.officerCount,
        stations,
      });
  return { title, description: clip(description), url: `/police/offices/${u.id}`, type: 'article' };
}

/** /police/structure — mirrors seoHubs["/police/structure"] in seo_meta.go. */
export function policeStructureMeta(i18n: MetaI18n): PageMeta {
  return {
    title: i18n.t('How Tamil Nadu Police is organised'),
    description: i18n.t('Zones, ranges, police districts, commissionerates, wings and sanctioned strength of Tamil Nadu Police, from the Home Department’s Police Policy Note 2026-27.'),
    url: '/police/structure',
    type: 'website',
  };
}

/** /police/structure/:slug — mirrors seoPoliceStructurePage in seo_meta.go. */
export function policeStructureNodeMeta(n: PoliceStructureNode, i18n: MetaI18n): PageMeta {
  const parent = n.chain.at(-1);
  if (!parent) return policeStructureMeta(i18n);
  // 'Singappen' Special Task Force → Singappen Special Task Force, as people search it.
  const params = { name: n.name.replace(/'/g, ''), abbr: n.abbr ?? '', parent: parent.name, head: n.headTitle ?? '', summary: n.summary ?? '', year: n.noteYear };
  const wing = WING_KINDS.has(n.kind);
  let description = n.headTitle
    ? i18n.tf('{name}: headed by the {head}, under {parent}. Chain of command, posts and police stations from the Police Policy Note {year}.', params)
    : i18n.tf('{name}, under {parent}. Chain of command, posts and police stations from the Police Policy Note {year}.', params);
  // The dataset's summaries are English only.
  if (wing && n.summary && i18n.lang?.() !== 'ta') {
    description = clip(i18n.tf(n.headTitle ? '{name}: headed by the {head}. {summary}' : '{name}: {summary}', params));
  }
  return { title: wing ? wingTitle(params, i18n) : i18n.tf('{name} — Tamil Nadu Police structure', params), description, url: `/police/structure/${n.slug}`, type: 'article' };
}

/** The units people look up by name or short name; the rest are places (zones, ranges, districts, cities). */
const WING_KINDS = new Set(['wing', 'sub_wing', 'unit', 'battalion']);

/** "OCIU: Organised Crime Intelligence Unit, Tamil Nadu Police". */
function wingTitle(p: { name: string; abbr: string; head: string; summary: string }, i18n: MetaI18n): string {
  const own = p.name.includes('Tamil Nadu');
  if (p.abbr && !p.name.toLowerCase().includes(p.abbr.toLowerCase())) {
    return own ? `${p.abbr}: ${p.name}` : i18n.tf('{abbr}: {name}, Tamil Nadu Police', p);
  }
  if (p.head && p.summary) {
    return i18n.tf(own ? '{name}: role & who heads it' : '{name}, Tamil Nadu Police: role & who heads it', p);
  }
  return own ? p.name : i18n.tf('{name}, Tamil Nadu Police', p);
}

const STATION_KIND: Record<string, string> = {
  all_women: 'All Women Police Station',
  traffic: 'Traffic Police Station',
  cyber: 'Cyber Crime Police Station',
  railway: 'Railway Police Station',
  coastal: 'Coastal Police Station',
  outpost: 'Police Outpost',
};

export function policeStationMeta(s: PoliceStationRecord & Partial<Pick<PoliceStationDetail, 'officers' | 'contacts'>>, i18n: MetaI18n): PageMeta {
  const name = titleCase(s.name);
  const kind = i18n.t(STATION_KIND[s.stationType] ?? 'Police Station');
  const district = s.districtName ? titleCase(s.districtName) : '';
  const hasKind = name.toLowerCase().includes('police') || name.toLowerCase().includes('station');
  const label = hasKind ? name : `${name} ${kind}`;
  // Officers are promised only when the page names some: its own, or its district's command.
  const officers = !!(s.officers?.length || s.contacts?.length);
  const title = !district ? label : i18n.tf(officers ? '{station}, {district} — location & officers' : '{station}, {district} — location & map', { station: label, district });
  const where = places(s.talukName, district);
  const description = i18n.tf(
    officers
      ? '{station}{where}: location, police officers in charge and civic issues reported there. Independent public record on NammaTN.'
      : '{station}{where}: location on the map and civic issues reported there. Independent public record on NammaTN.',
    { station: label, where: where ? ` (${where})` : '' },
  );
  return { title, description: clip(description), url: `/police/stations/${s.id}`, type: 'article' };
}

/** /tamil-nadu/map?district=… — mirrors seoDistrictMapPage in seo_meta.go. */
export function districtMapMeta(d: { name: string; nameLocal?: string }, i18n: MetaI18n): Pick<PageMeta, 'title' | 'description'> {
  // Some districts' name_local holds the English name in capitals.
  const name = pickName(i18n, d.name, /\p{Script=Tamil}/u.test(d.nameLocal ?? '') ? d.nameLocal : undefined);
  return {
    title: i18n.tf('{name} district map: taluks & villages', { name }),
    description: clip(i18n.tf('Map of {name} district: its revenue divisions, taluks and villages, with the offices of the Collector, RDO, Tahsildar and VAO, on NammaTN.', { name })),
  };
}

const HOSPITAL_KIND: Record<string, string> = {
  'Medical College': 'Government medical college hospital',
  District: 'Government district headquarters hospital',
  Taluk: 'Government taluk hospital',
  CHC: 'Government community health centre',
  PHC: 'Government primary health centre',
  ESI: 'ESI hospital',
  AYUSH: 'Government AYUSH hospital',
};

export function hospitalMeta(h: HospitalDetail, i18n: MetaI18n): PageMeta {
  const name = titleCase(h.name);
  const district = h.districtName ? titleCase(h.districtName) : '';
  // Promise "beds & facilities" only when the record has them; many PHC rows
  // carry just a name and an address.
  const detailed = h.bedsTotal > 0 || !!h.specialties?.length;
  const title = district && !name.toLowerCase().includes(district.toLowerCase())
    ? i18n.tf(detailed ? '{hospital}, {district} — departments, beds & facilities' : '{hospital}, {district} — address & patient issues', { hospital: name, district })
    : i18n.tf(detailed ? '{hospital} — departments, beds & facilities' : '{hospital} — address & patient issues', { hospital: name });
  const facts: string[] = [];
  if (h.bedsTotal > 0) facts.push(i18n.tf('{n} beds', { n: h.bedsTotal }));
  if (h.isEmergency || h.is24h) facts.push(i18n.t('24-hour emergency'));
  if (h.specialties?.length) facts.push(h.specialties.slice(0, 3).join(', '));
  const where = places(h.talukName, district);
  const description = i18n.tf('{kind}{where}{facts}. Departments, facilities and patient issues on NammaTN.', {
    kind: i18n.t(HOSPITAL_KIND[h.hospitalType] ?? 'Government hospital'),
    where: where ? i18n.tf(' in {place}', { place: where }) : '',
    facts: facts.length ? ` — ${facts.join('; ')}` : '',
  });
  return { title, description: clip(description), url: `/hospitals/${h.id}`, type: 'article' };
}

/**
 * Email addresses and Indian mobile numbers a citizen typed, hidden from the
 * page's title and description — mirrors MaskContactDetails in
 * backend/internal/store/contact_mask.go, which writes the same head.
 */
export function maskContactDetails(text: string): string {
  return text
    .replace(/[A-Za-z0-9._%+-]+@[A-Za-z0-9-]+(?:\.[A-Za-z0-9-]+)+/g, '[email hidden]')
    .replace(/\+?[0-9][0-9 -]{8,16}[0-9]/g, (run) => {
      let digits = run.replace(/\D/g, '');
      if (digits.length === 12 && digits.startsWith('91')) digits = digits.slice(2);
      else if (digits.length === 11 && digits.startsWith('0')) digits = digits.slice(1);
      return /^[6-9][0-9]{9}$/.test(digits) ? '[phone number hidden]' : run;
    });
}

/**
 * Issue page title. Many reports keep their category as the title ("Garbage &
 * Sanitation"), so the place and the report number make each one distinct.
 * English-only, like the rest of the issue page meta. Mirrors seoIssueTitle
 * (backend seo_meta.go).
 */
export function issueMetaTitle(title: string | null | undefined, where: string, id: number): string {
  const t = (title ?? '').trim() || 'Issue';
  return `${where ? `${t} in ${where}` : t} (#${id})`;
}

export function ministerMeta(m: PublicMinisterRow, i18n: MetaI18n): PageMeta {
  const ministry = m.ministry || m.position;
  // Searchers ask "which department is minister X" — the title answers with
  // the portfolio itself. Long multi-subject portfolios ("Electricity, Law,
  // Courts, Prisons …") are clipped; the snippet carries the departments.
  const title = m.position
    ? clip(i18n.tf('{name} — {ministry}', { name: m.name, ministry: m.position }), 66)
    : clipTitle(i18n.tf('{name} — portfolio & public record', { name: m.name }));
  const depts = (m.departments ?? []).slice(0, 3).map((d) => d.shortName || d.name).join(', ');
  const description = i18n.tf('{name}{seat}: {position}. Departments: {depts}. Citizen issues in their portfolio, tracked publicly on NammaTN.', {
    name: m.name,
    seat: m.constituency ? i18n.tf(', MLA for {seat}', { seat: m.constituency }) : '',
    position: m.position || ministry,
    depts: depts || '—',
  });
  return { title, description: clip(description), url: `/government/ministers/${m.slug}`, type: 'article' };
}

export function assemblyMeta(a: PublicAssemblyRow, i18n: MetaI18n): PageMeta {
  const title = i18n.tf('{name} assembly constituency (No. {n}) — MLA & civic issues', { name: a.name, n: a.acNumber });
  const params = {
    name: a.name,
    district: a.district ? i18n.tf(', {district} district', { district: a.district }) : '',
    mla: titleCase(a.mlaName ?? ''),
    total: a.publicIssues?.total ?? 0,
    open: a.publicIssues?.open ?? 0,
  };
  const description = a.mlaName
    ? i18n.tf('{name}{district}: MLA {mla}, and {total} citizen-reported civic issues ({open} open) — independently tracked on NammaTN.', params)
    : i18n.tf('{name}{district}: {total} citizen-reported civic issues ({open} open) — independently tracked on NammaTN.', params);
  return { title, description: clip(description), url: `/assemblies/${a.slug}`, type: 'article' };
}

/** `/water-resources/:id` — reservoir / tank. Only stable facts (basin, nameplate capacity, area). */
export function waterAssetMeta(w: WaterAssetDetail, i18n: MetaI18n): PageMeta {
  const enName = titleCase(w.name);
  const name = pickName(i18n, enName, w.nameLocal);
  const district = w.districtName ? titleCase(w.districtName) : '';
  const kind = i18n.t(w.type === 'reservoir' ? 'Reservoir' : 'Tank');
  // The "already names its district" test uses the English name (Tamil names spell it in Tamil).
  const title = district && !enName.toLowerCase().includes(district.toLowerCase())
    ? i18n.tf('{name}, {district} — {kind} profile & citizen issues', { name, district, kind })
    : i18n.tf('{name} — {kind} profile & citizen issues', { name, kind });
  const facts: string[] = [];
  if (w.basinName) facts.push(i18n.tf('{name} basin', { name: titleCase(w.basinName) }));
  const cap = Math.round(w.capacityMcft ?? 0);
  if (cap > 0) facts.push(i18n.tf('{n} mcft capacity', { n: cap }));
  const area = Math.round(w.areaHa ?? 0);
  if (area > 0) facts.push(i18n.tf('{n} ha', { n: area }));
  const where = places(w.talukName, district);
  const description = i18n.tf('{kind}{where}{facts}. Location, custodian and citizen-reported issues, including encroachment, on NammaTN.', {
    kind,
    where: where ? i18n.tf(' in {place}', { place: where }) : '',
    facts: facts.length ? ` — ${facts.join('; ')}` : '',
  });
  return { title, description: clip(description), url: `/water-resources/${w.id}`, type: 'article' };
}

const MINERAL_LABEL: Partial<Record<MineralType, string>> = {
  river_sand: 'River sand',
  rough_stone: 'Rough stone',
  gravel: 'Gravel',
  limestone: 'Limestone',
  granite: 'Granite',
};

/** `/natural-resources/assets/:id` — quarry / lease / DMF work. No lessee, status or dates (drift-prone). */
export function mineralAssetMeta(a: MineralAssetDetail, i18n: MetaI18n): PageMeta {
  const enName = titleCase(a.name);
  const name = pickName(i18n, enName, a.nameLocal);
  const district = a.districtName ? titleCase(a.districtName) : '';
  const title = district && !enName.toLowerCase().includes(district.toLowerCase())
    ? i18n.tf('{name}, {district} — mining register record & complaints', { name, district })
    : i18n.tf('{name} — mining register record & complaints', { name });
  const mineral = a.mineral ? MINERAL_LABEL[a.mineral] : undefined;
  const where = places(a.talukName, district);
  const description = i18n.tf('{kind}{mineral}{where} in the public mining register: validity dates, record freshness and confidential citizen complaints on NammaTN.', {
    kind: i18n.t(a.kind === 'quarry' ? 'Quarry' : a.kind === 'lease' ? 'Lease' : 'DMF work'),
    mineral: mineral ? ` (${i18n.t(mineral)})` : '',
    where: where ? i18n.tf(' in {place}', { place: where }) : '',
  });
  return { title, description: clip(description), url: `/natural-resources/assets/${a.id}`, type: 'article' };
}

/** "110/11KV V.K.PATTY SS" → "110/11 kV V.K.Patty SS". */
export function substationName(s: string): string {
  return titleCase(s).replace(/(\d)\s*kv\b/gi, '$1 kV').replace(/\bSs\b/g, 'SS');
}

/** `/energy/substations/:id`. Nameplate voltage + capacity only — never peak demand/loading. */
export function substationMeta(s: SubstationDetail, i18n: MetaI18n): PageMeta {
  const raw = substationName(s.name);
  const hasKind = /\b(ss|sub[- ]?station)\b/i.test(raw);
  const label = pickName(i18n, hasKind ? raw : `${raw} ${i18n.t('Substation')}`, s.nameLocal);
  const district = s.districtName ? titleCase(s.districtName) : '';
  const title = district
    ? i18n.tf('{substation}, {district} — power cut number & details', { substation: label, district })
    : i18n.tf('{substation} — power cut number & details', { substation: label });
  const facts: string[] = [];
  if (s.utility) facts.push(s.utility);
  const mva = Math.round(s.capacityMva ?? 0);
  if (mva > 0) facts.push(i18n.tf('{n} MVA capacity', { n: mva }));
  const where = places(s.talukName, district);
  const description = i18n.tf('{kind}{where}{facts}. Complaint number for a power cut, planned cuts and reported power problems.', {
    kind: s.voltageKv ? i18n.tf('{kv} kV substation', { kv: s.voltageKv }) : i18n.t('Substation'),
    where: where ? i18n.tf(' in {place}', { place: where }) : '',
    facts: facts.length ? ` — ${facts.join('; ')}` : '',
  });
  return { title, description: clip(description), url: `/energy/substations/${s.id}`, type: 'article' };
}

/** `/heritage/:slug` — people search a place for its timings and the way there. Mirrors seoHeritagePage in seo_visit.go. */
export function heritageMeta(s: HeritageSite, i18n: MetaI18n): PageMeta {
  const name = pickName(i18n, s.name, s.nameLocal);
  const summary = pickName(i18n, s.summary, s.summaryLocal);
  const hours = pickName(i18n, s.visitHours ?? '', s.visitHoursLocal).replace(/\.$/, '');
  return {
    title: clipTitle(i18n.tf(hours ? '{name}: timings and how to reach' : '{name}: how to reach', { name }), 66),
    description: clip(hours ? `${i18n.t('Timings')}: ${hours}. ${summary}` : summary),
    url: `/heritage/${s.slug}`,
    type: 'article',
  };
}

/** `/visit/:slug` — a pilgrim circuit or day trip. Mirrors seoTripPage in seo_visit.go. */
/** `first` is what the search result should say before the summary: the next full moon. */
export function tripMeta(t: Trip, i18n: MetaI18n, first = ''): PageMeta {
  return {
    title: clipTitle(pickName(i18n, t.title.en, t.title.ta), 66),
    description: clip([first, pickName(i18n, t.summary.en, t.summary.ta)].filter(Boolean).join(' ')),
    url: `/visit/${t.slug}`,
    image: `/visit-photos/${t.slug}.jpg`,
    type: 'article',
  };
}

const WARD_KIND: Record<PlaceKind, readonly [string, string]> = {
  corporation: ['Corporation', 'மாநகராட்சி'],
  municipality: ['Municipality', 'நகராட்சி'],
  town_panchayat: ['Town Panchayat', 'பேரூராட்சி'],
  panchayat_union: ['Panchayat Union', 'ஊராட்சி ஒன்றியம்'],
};

/** A town or union by its full name: "Ambur Municipality". */
export function wardPlaceName(p: Pick<WardPlace, 'name' | 'nameLocal' | 'kind'>, i18n: MetaI18n): string {
  return `${pickName(i18n, p.name, p.nameLocal)} ${pickName(i18n, ...WARD_KIND[p.kind])}`;
}

/** `/my-ward/:slug` — who runs a town or panchayat union. Mirrors seoWardPage in seo_wards.go. */
export function wardPlaceMeta(p: WardPlace, i18n: MetaI18n): PageMeta {
  const union = p.kind === 'panchayat_union';
  const params = { place: wardPlaceName(p, i18n), district: pickName(i18n, p.district, p.districtLocal), n: (union ? p.panchayats : p.wards)?.length ?? 0 };
  const description = union
    ? 'Who is in charge of the {n} village panchayats of {place}, {district} district, now that the elected terms are over, and until when.'
    : params.n
      ? 'The {n} ward councillors of {place}, {district} district, with their parties, and who is in charge of the town now and until when.'
      : 'Who is in charge of {place}, {district} district, now, and who your councillor will be once wards elect one.';
  return {
    title: clipTitle(i18n.tf(union ? '{place}: who runs the villages now' : params.n ? '{place}: ward councillors and who is in charge' : '{place}: who is in charge now', params), 66),
    description: clip(i18n.tf(description, params)),
    url: `/my-ward/${p.slug}`,
    type: 'article',
  };
}

/** `/dams/:slug` — the level is the point of the search, so it is in the description. Mirrors seoDamPage in seo_dams.go. */
export function damMeta(d: DamRow, i18n: MetaI18n): PageMeta {
  const dam = pickName(i18n, d.name.en, d.name.ta);
  const l = d.level;
  const day = l && new Intl.DateTimeFormat(i18n.lang?.() === 'ta' ? 'ta-IN' : 'en-IN', { day: 'numeric', month: 'long', year: 'numeric', timeZone: 'UTC' }).format(Date.parse(`${l.day}T00:00:00Z`));
  const description = l
    ? i18n.tf('{dam} water level on {day}: {level} ft. It holds {pct}% of its capacity. See the change since yesterday and the level a year ago.', { dam, day: day ?? '', level: Math.round(l.levelFt * 100) / 100, pct: Math.round(l.pct) })
    : i18n.tf('Water level and storage of {dam}, {district} district, from the Government’s daily report.', { dam, district: pickName(i18n, d.district.en, d.district.ta) });
  return { title: clipTitle(i18n.tf('{dam} water level today', { dam }), 66), description: clip(description), url: `/dams/${d.slug}`, type: 'article' };
}

/** `/jobs` and `/jobs/:district`. Mirrors seo_jobs.go. */
export function jobsMeta(district: { slug: string; name: string } | null, i18n: MetaI18n): PageMeta {
  if (!district) {
    return {
      title: i18n.t('Government jobs in Tamil Nadu open now: 38 districts and TNPSC'),
      description: i18n.t('Government jobs you can apply for today in Tamil Nadu, with the last date and the official notice: 38 districts, TNPSC and TRB. Checked every day.'),
      url: '/jobs',
    };
  }
  const p = { district: district.name };
  return {
    title: clipTitle(i18n.tf('Government jobs in {district} district: last dates, notices', p), 66),
    description: clip(i18n.tf('Government jobs open now in {district} district, with the last date and the official notice, and the TNPSC and TRB exams open to all. Checked every day.', p)),
    url: `/jobs/${district.slug}`,
  };
}

/** `/exams` and `/exams/:slug`. Mirrors seo_exams.go. */
export function examsMeta(exam: { slug: string; name: string; posts: string } | null, i18n: MetaI18n): PageMeta {
  if (!exam) {
    return {
      title: i18n.t('Government jobs by degree: which posts can I apply for?'),
      description: i18n.t('Answer a few questions and see the Tamil Nadu and Union government posts open to your degree, diploma or class, with the age limit and the official rule.'),
      url: '/exams',
    };
  }
  const p = { exam: exam.name, posts: exam.posts };
  return {
    title: clipTitle(i18n.tf('{exam}: age limit, qualification, stages', p), 66),
    description: clip(i18n.tf('{exam}: {posts}. Age limit, qualification, stages and how to apply, from the official notice.', p)),
    url: `/exams/${exam.slug}`,
    type: 'article',
  };
}

/** `/benefits` and `/benefits/:slug`. Mirrors seo_benefits.go. */
export function benefitsMeta(scheme: { slug: string; name: string; get: string } | null, i18n: MetaI18n): PageMeta {
  if (!scheme) {
    return {
      title: i18n.t('Tamil Nadu government schemes: which benefits can I get?'),
      description: i18n.t('Answer a few questions and see the pensions, scholarships, loans and other Tamil Nadu government help you may get, with the papers and how to apply.'),
      url: '/benefits',
    };
  }
  const p = { scheme: scheme.name, get: scheme.get };
  return {
    title: clipTitle(i18n.tf('{scheme}: who can get it, how to apply', p), 66),
    description: clip(i18n.tf('{scheme}: {get}. Who can get it in Tamil Nadu, the papers to keep ready, the steps to apply and the official source.', p)),
    url: `/benefits/${scheme.slug}`,
    type: 'article',
  };
}

/** `/departments/:slug/budget` — the department's money (figures left out: one source of truth, the page). */
export function departmentBudgetMeta(d: { slug: string; name: string }, i18n: MetaI18n): PageMeta {
  return {
    title: i18n.tf('{name} — budget and spending', { name: d.name }),
    description: clip(i18n.tf('{name}: 2026-27 budget by demand and office, four budget stages, budget announcements, schemes, Policy Note and CAG audit reports, from official documents. On NammaTN.', { name: d.name })),
    url: `/departments/${d.slug}/budget`,
    type: 'article',
  };
}

/** `/departments/:slug/dashboard` — the public issue record (counts left out: they move daily). */
export function departmentDashboardMeta(d: PublicDepartmentRow, i18n: MetaI18n): PageMeta {
  return {
    title: i18n.tf('{name} — public issue record', { name: d.name }),
    description: clip(i18n.tf('Citizen-reported civic issues classified to {name}: twelve-month trend, issue categories and districts. Independent public record on NammaTN.', { name: d.name })),
    url: `/departments/${d.slug}/dashboard`,
    type: 'article',
  };
}

/**
 * `/departments/mudhalvarin-mugavari` — the Chief Minister's grievance cell.
 * Searchers ("mudhalvarin mugavari", the largest query NammaTN appears for)
 * want to know how to petition, so the title answers that instead of the
 * department's name. 1100 is the official statewide CM Helpline number.
 * Mirrors seoDepartmentPage in seo_meta.go.
 */
export function cmHelplineMeta(i18n: MetaI18n): PageMeta {
  return {
    title: i18n.t('Mudhalvarin Mugavari (CM Helpline 1100) — how to petition'),
    description: clip(i18n.t('How to petition Mudhalvarin Mugavari, the Chief Minister’s grievance cell: file on the official CM Helpline portal, call 1100 and track your grievance ID.')),
    url: '/departments/mudhalvarin-mugavari',
    type: 'article',
  };
}

/**
 * `/districts/:slug`. Searchers type the bare district name; the page holds
 * the Collector, police leadership, MLAs/MPs and taluks, so the title says so
 * (the old "<name> district" title earned ~1 click per 9,000 impressions).
 * Mirrors seoDistrictPage in seo_meta.go.
 */
export function districtMeta(d: { slug: string }, name: string, i18n: MetaI18n): PageMeta {
  return {
    title: i18n.tf('{name} district — Collector, police, MLAs & taluks', { name }),
    description: clip(i18n.tf('{name} district, Tamil Nadu: who is the District Collector, the police leadership, the MLAs and MPs, its taluks, and the civic issues citizens report.', { name })),
    url: '/districts/' + d.slug,
    type: 'article',
  };
}


/** `/makkal-arangam/:id` — the petition's own title and the start of its text. */
export function petitionMeta(p: Petition, i18n: MetaI18n): PageMeta {
  const place = p.statewide ? i18n.t('Tamil Nadu') : pickName(i18n, p.districtName ?? '', p.districtNameLocal);
  const title = place
    ? i18n.tf('{title} — petition, {place}', { title: p.title, place })
    : i18n.tf('{title} — petition', { title: p.title });
  return { title: clipTitle(title), description: clip(p.body || p.title), url: `/makkal-arangam/${p.id}`, type: 'article' };
}

/** The language of a text by its script, whatever the language of the page. */
function textLang(s: string): 'ta' | 'en' {
  const count = (re: RegExp) => s.match(re)?.length ?? 0;
  return count(/(?=\p{L})\p{Script=Tamil}/gu) > count(/(?=\p{L})\p{Script=Latin}/gu) ? 'ta' : 'en';
}

/** JSON-LD for /makkal-arangam/:id — mirrors seoPetitionJSONLD in seo_petition.go. */
export function petitionJsonLd(p: Petition, i18n: MetaI18n, origin: string): object {
  const url = `${origin}/makkal-arangam/${p.id}`;
  const crumb = (position: number, name: string, item: string) => ({ '@type': 'ListItem', position, name, item });
  return {
    '@context': 'https://schema.org',
    '@graph': [
      {
        '@type': 'DiscussionForumPosting',
        headline: p.title,
        text: p.body,
        url,
        datePublished: p.createdAt,
        dateModified: p.updatedAt,
        inLanguage: textLang(`${p.title} ${p.body}`),
        author: { '@type': 'Person', name: p.authorFirstName },
        interactionStatistic: {
          '@type': 'InteractionCounter',
          interactionType: 'https://schema.org/EndorseAction',
          userInteractionCount: p.signatureCount,
        },
      },
      {
        '@type': 'BreadcrumbList',
        itemListElement: [crumb(1, i18n.t('NammaTN Makkal Arangam'), `${origin}/makkal-arangam`), crumb(2, p.title, url)],
      },
    ],
  };
}
