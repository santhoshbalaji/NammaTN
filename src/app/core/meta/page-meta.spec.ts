import { describe, expect, it } from 'vitest';

import type { HeritageSite } from '../heritage/heritage.models';
import type { HospitalDetail } from '../hospitals/hospital.models';
import { TA } from '../i18n/translations';
import type { MineralAssetDetail } from '../mineral-assets/mineral-asset.models';
import type { WaterAssetDetail } from '../water-assets/water-asset.models';
import type { SubstationDetail } from '../../pages/energy-portal/energy-portal.models';
import type { PoliceStationRecord, PoliceStructureNode, PoliceUnit } from '../police/police.models';
import type { PublicAssemblyRow, PublicDepartmentRow, PublicMinisterRow } from '../public-dashboards/public-dashboard.models';
import {
  assemblyMeta, clip, cmHelplineMeta, departmentBudgetMeta, districtMapMeta, districtMeta, departmentDashboardMeta, heritageMeta, hospitalMeta, isPlaceholderName, issueMetaTitle, maskContactDetails, mineralAssetMeta, ministerMeta,
  policeOfficeMeta, policeStationMeta, policeStructureMeta, policeStructureNodeMeta, substationMeta, substationName, titleCase, waterAssetMeta,
} from './page-meta';

// English passthrough i18n (same semantics as I18nService in 'en').
const en = {
  t: (k: string) => k,
  tf: (k: string, p: Record<string, string | number>) => k.replace(/\{(\w+)\}/g, (m, x: string) => (x in p ? String(p[x]) : m)),
};

// Tamil i18n backed by the real dictionary (falls back to English like I18nService).
const ta = {
  t: (k: string) => TA[k] ?? k,
  tf: (k: string, p: Record<string, string | number>) => (TA[k] ?? k).replace(/\{(\w+)\}/g, (m, x: string) => (x in p ? String(p[x]) : m)),
  pick: (e: string, local?: string | null) => local || e,
};

describe('page meta builders', () => {
  it('leads a place page with its timings when they are known', () => {
    const palani = { slug: 'palani', name: 'Palani temple', nameLocal: 'பழநி', summary: 'A hill temple.', summaryLocal: 'மலைக்கோயில்.' } as HeritageSite;
    expect(heritageMeta(palani, en)).toMatchObject({ title: 'Palani temple: how to reach', description: 'A hill temple.' });
    const open = { ...palani, visitHours: '5 am to 9 pm.', visitHoursLocal: 'காலை 5 முதல் இரவு 9 வரை.' };
    expect(heritageMeta(open, en)).toMatchObject({ title: 'Palani temple: timings and how to reach', description: 'Timings: 5 am to 9 pm. A hill temple.' });
    expect(heritageMeta(open, ta)).toMatchObject({ title: 'பழநி: நேரமும் செல்லும் வழியும்', description: 'நேரம்: காலை 5 முதல் இரவு 9 வரை. மலைக்கோயில்.' });
  });

  it('title-cases shouty official names only', () => {
    expect(titleCase('COIMBATORE CITY')).toBe('Coimbatore City');
    expect(titleCase('INSPECTOR GENERAL OF POLICE')).toBe('Inspector General of Police');
    expect(titleCase('Rajiv Gandhi Government General Hospital')).toBe('Rajiv Gandhi Government General Hospital');
  });

  it('clips descriptions to a snippet at a word boundary', () => {
    const long = 'word '.repeat(60);
    const c = clip(long);
    expect(c.length).toBeLessThanOrEqual(158);
    expect(c.endsWith('…')).toBe(true);
    expect(clip('short')).toBe('short');
  });

  it('police office: place-specific title, head + counts in the snippet', () => {
    const u = {
      id: 34, name: 'COIMBATORE CITY', unitType: 'City', officerCount: 79, stationCount: 0,
      head: { name: 'Kannan N', designation: 'INSPECTOR GENERAL OF POLICE' },
    } as unknown as PoliceUnit;
    const m = policeOfficeMeta(u, en);
    expect(m.title).toBe('Coimbatore City police officers list — DCPs, ACPs & contacts');
    expect(m.description).toContain('79 officers led by Inspector General of Police Kannan N');
    expect(m.description).not.toContain('police stations'); // 0 stations → omitted
    expect(m.url).toBe('/police/offices/34');
    const d = policeOfficeMeta({ ...u, unitType: 'District', name: 'NAMAKKAL', stationCount: 31, head: undefined } as unknown as PoliceUnit, en);
    expect(d.title).toBe('Namakkal district police officers list — SP, DSPs & contacts');
    expect(d.description).toContain('and 31 police stations');
  });

  it('police station: name + district, type-aware, no phone numbers', () => {
    const s = { id: 291, name: 'Somangalam', stationType: 'law_and_order', districtName: 'Kancheepuram', talukName: 'Sriperumbudur', phone: '044-1234', officers: [], contacts: [{ id: 1 }] } as unknown as PoliceStationRecord;
    const m = policeStationMeta(s, en);
    expect(m.title).toBe('Somangalam Police Station, Kancheepuram — location & officers');
    expect(m.description).toContain('(Sriperumbudur, Kancheepuram)');
    // No officer on the page: none promised.
    const none = policeStationMeta({ ...s, contacts: [] } as unknown as PoliceStationRecord, en);
    expect(none.title).toBe('Somangalam Police Station, Kancheepuram — location & map');
    expect(none.description).not.toContain('officers');
    expect(m.description).not.toContain('044');
    expect(policeStationMeta({ ...s, name: 'Tambaram All Women Police Station', stationType: 'all_women' } as PoliceStationRecord, en).title)
      .toBe('Tambaram All Women Police Station, Kancheepuram — location & officers');
  });

  it('hospital: kind, place and facts', () => {
    const h = {
      id: 1, name: 'Rajiv Gandhi Government General Hospital', hospitalType: 'Medical College', districtName: 'Chennai',
      talukName: 'Chennai', bedsTotal: 3000, isEmergency: true, is24h: true, specialties: ['Cardiology', 'Neurology'],
    } as unknown as HospitalDetail;
    const m = hospitalMeta(h, en);
    expect(m.title).toBe('Rajiv Gandhi Government General Hospital, Chennai — departments, beds & facilities');
    expect(m.description).toMatch(/^Government medical college hospital in Chennai — 3000 beds; 24-hour emergency; Cardiology, Neurology/);
    expect(hospitalMeta({ ...h, name: 'Government Hospital Chennai' } as HospitalDetail, en).title).toBe(
      'Government Hospital Chennai — departments, beds & facilities',
    );
  });

  it('hospital without beds or specialties does not promise them (same as seo_meta.go)', () => {
    const h = {
      id: 1281, name: 'PHC RASANAYAKANPATTI', hospitalType: 'PHC', districtName: 'PUDUKKOTTAI', bedsTotal: 0, specialties: [],
    } as unknown as HospitalDetail;
    expect(hospitalMeta(h, en).title).toBe('Phc Rasanayakanpatti, Pudukkottai — address & patient issues');
    expect(hospitalMeta(h, ta).title).toBe('Phc Rasanayakanpatti, Pudukkottai — முகவரி & நோயாளர் புகார்கள்');
  });

  it('issue title: place and report number make each one distinct (same as seoIssueTitle)', () => {
    expect(issueMetaTitle('Garbage & Sanitation', 'Killiyoor, Kanniyakumari', 140)).toBe('Garbage & Sanitation in Killiyoor, Kanniyakumari (#140)');
    expect(issueMetaTitle('  ', '', 7)).toBe('Issue (#7)');
    expect(issueMetaTitle(null, 'Chennai', 8)).toBe('Issue in Chennai (#8)');
  });

  it('minister and assembly: names, seat and counts; no party labels', () => {
    const mi = {
      slug: 'c-t-r-nirmal-kumar', name: 'C.T.R. Nirmal Kumar', position: 'Minister for Industries', ministry: 'Industries',
      party: 'XYZ', constituency: 'Thiruvarur', departments: [{ name: 'Industries, Investment Promotion & Commerce', shortName: 'Industries' }],
    } as unknown as PublicMinisterRow;
    const m = ministerMeta(mi, en);
    expect(m.title).toBe('C.T.R. Nirmal Kumar — Minister for Industries');
    const long = ministerMeta({ ...mi, position: 'Minister for Electricity, Law, Courts, Prisons and Prevention of Corruption' }, en);
    expect(long.title).toBe('C.T.R. Nirmal Kumar — Minister for Electricity, Law, Courts…');
    expect(ministerMeta({ ...mi, position: '' }, en).title).toBe('C.T.R. Nirmal Kumar — portfolio & public record');
    expect(m.description).toContain(', MLA for Thiruvarur');
    expect(m.description).not.toContain('XYZ');
    const a = { slug: 'perambur', name: 'Perambur', acNumber: 12, district: 'Chennai', mlaName: 'A. B', mlaParty: 'XYZ', publicIssues: { total: 9, open: 4 } } as unknown as PublicAssemblyRow;
    expect(assemblyMeta({ ...a, mlaName: 'C. JOSEPH VIJAY' }, en).description).toContain('MLA C. Joseph Vijay');
    const am = assemblyMeta(a, en);
    expect(am.title).toBe('Perambur assembly constituency (No. 12) — MLA & civic issues');
    expect(am.description).toContain('MLA A. B, and 9 citizen-reported civic issues (4 open)');
    expect(am.description).not.toContain('XYZ');
    expect(assemblyMeta({ ...a, mlaName: '' }, en).description).not.toContain('MLA');
  });

  it('water body: kind, place and stable facts; Tamil name + wording', () => {
    const w = {
      id: 77, name: 'PERIYA ERI', nameLocal: 'பெரிய ஏரி', type: 'tank', districtName: 'MADURAI', talukName: 'Melur',
      basinName: 'VAIGAI', capacityMcft: 41.6, areaHa: 120.4, currentStorageMcft: 12, storagePercent: 30, openIssues: 3,
    } as unknown as WaterAssetDetail;
    const m = waterAssetMeta(w, en);
    expect(m.title).toBe('Periya Eri, Madurai — Tank profile & citizen issues');
    expect(m.description).toBe('Tank in Melur, Madurai — Vaigai basin; 42 mcft capacity; 120 ha. Location, custodian and citizen-reported issues, including encroachment, on NammaTN.');
    expect(m.description).not.toContain('30'); // live storage % never in snippets
    expect(m.url).toBe('/water-resources/77');
    const t = waterAssetMeta(w, ta);
    expect(t.title).toBe('பெரிய ஏரி, Madurai — ஏரி / குளம் விவரம் & மக்கள் புகார்கள்');
    expect(t.description).toContain('Vaigai படுகை; 42 மி.க.அடி கொள்ளளவு');
    const r = waterAssetMeta({ ...w, type: 'reservoir', name: 'Mettur Dam', nameLocal: '', districtName: '', talukName: '', basinName: '', capacityMcft: undefined, areaHa: undefined }, en);
    expect(r.title).toBe('Mettur Dam — Reservoir profile & citizen issues');
    expect(r.description).toBe('Reservoir. Location, custodian and citizen-reported issues, including encroachment, on NammaTN.');
  });

  it('mineral asset: kind + mineral + place, no lessee or status', () => {
    const a = {
      id: 3, name: 'Cauvery riverbed sand reach, Karur', nameLocal: 'காவிரி ஆற்று மணல் பகுதி, கரூர்', kind: 'lease', mineral: 'river_sand',
      status: 'active', lesseeMasked: 'M/s X', districtName: 'Karur', talukName: 'Karur', leaseExpired: true,
    } as unknown as MineralAssetDetail;
    const m = mineralAssetMeta(a, en);
    expect(m.title).toBe('Cauvery riverbed sand reach, Karur — mining register record & complaints');
    expect(m.description).toBe('Lease (River sand) in Karur in the public mining register: validity dates, record freshness and confidential citizen complaints on NammaTN.');
    expect(m.description).not.toContain('M/s');
    expect(m.url).toBe('/natural-resources/assets/3');
    expect(mineralAssetMeta({ ...a, name: 'Melur quarry', kind: 'quarry', mineral: 'other', districtName: 'Madurai', talukName: '' }, en).title)
      .toBe('Melur quarry, Madurai — mining register record & complaints');
    expect(mineralAssetMeta({ ...a, kind: 'quarry', mineral: 'other' }, en).description).toMatch(/^Quarry in Karur in/);
    expect(mineralAssetMeta(a, ta).title).toBe('காவிரி ஆற்று மணல் பகுதி, கரூர் — சுரங்கப் பதிவேட்டுப் பதிவு & புகார்கள்');
  });

  it('substation: readable name, voltage + nameplate capacity, never loading', () => {
    expect(substationName('110/11KV V.K.PATTY SS')).toBe('110/11 kV V.K.Patty SS');
    expect(substationName('110/22 KV SEMBATTY SS')).toBe('110/22 kV Sembatty SS');
    const s = {
      id: 12, name: 'PERUNGULAM', voltageKv: 110, utility: 'TANTRANSCO', capacityMva: 32.5, maxDemandMva: 30.1,
      districtName: 'THOOTHUKUDI', talukName: 'Srivaikuntam', openIssues: 2,
    } as unknown as SubstationDetail;
    const m = substationMeta(s, en);
    expect(m.title).toBe('Perungulam Substation, Thoothukudi — power cut number & details');
    expect(m.description).toBe('110 kV substation in Srivaikuntam, Thoothukudi — TANTRANSCO; 33 MVA capacity. Complaint number for a power cut, planned cuts and reported power problems.');
    expect(m.description).not.toContain('30.1');
    expect(m.url).toBe('/energy/substations/12');
    expect(substationMeta({ ...s, name: '110/22 KV SEMBATTY SS', districtName: '' }, en).title).toBe('110/22 kV Sembatty SS — power cut number & details');
    expect(substationMeta(s, ta).title).toBe('Perungulam துணை மின்நிலையம், Thoothukudi — மின்தடை புகார் எண் & விவரங்கள்');
  });

  it('department dashboard: name-based, no counts', () => {
    const d = { slug: 'health', name: 'Health & Family Welfare', publicIssues: { total: 40, open: 12 } } as unknown as PublicDepartmentRow;
    const m = departmentDashboardMeta(d, en);
    expect(m.title).toBe('Health & Family Welfare — public issue record');
    expect(m.description).not.toMatch(/\d/);
    expect(m.url).toBe('/departments/health/dashboard');
    expect(departmentDashboardMeta(d, ta).title).toBe('Health & Family Welfare — பொதுப் புகார் பதிவு');
  });

  it('department budget: name-based, canonical budget path, Tamil title', () => {
    const d = { slug: 'health', name: 'Health & Family Welfare' };
    const m = departmentBudgetMeta(d, en);
    expect(m.title).toBe('Health & Family Welfare — budget and spending');
    expect((m.description ?? '').length).toBeLessThanOrEqual(160);
    expect(m.url).toBe('/departments/health/budget');
    expect(departmentBudgetMeta(d, ta).title).toBe('Health & Family Welfare — நிதிநிலையும் செலவினமும்');
  });

  it('placeholder names are thin (noindex + no sitemap)', () => {
    for (const n of ['', '  ', null, undefined, '-', 'NA', 'N/A', 'nil', '0', '123', 'Tank', 'UNNAMED', 'S.S.', '—']) {
      expect(isPlaceholderName(n)).toBe(true);
    }
    for (const n of ['Periya Eri', 'PERUNGULAM', 'பெரிய ஏரி', '110/22 KV SEMBATTY SS', 'Arni']) {
      expect(isPlaceholderName(n)).toBe(false);
    }
  });

  it('describes the police structure pages like the server head (seo_meta.go)', () => {
    expect(policeStructureMeta(en).url).toBe('/police/structure');
    const node = {
      slug: 'district-madurai', name: 'Madurai District Police', kind: 'district', headTitle: 'Superintendent of Police',
      noteYear: '2026-27', chain: [{ slug: 'tn-police', name: 'Tamil Nadu Police' }, { slug: 'range-madurai', name: 'Madurai Range' }],
    } as unknown as PoliceStructureNode;
    const m = policeStructureNodeMeta(node, en);
    expect(m.title).toBe('Madurai District Police — Tamil Nadu Police structure');
    expect(m.description).toBe('Madurai District Police: headed by the Superintendent of Police, under Madurai Range. Chain of command, posts and police stations from the Police Policy Note 2026-27.');
    expect(m.url).toBe('/police/structure/district-madurai');
    expect(policeStructureNodeMeta(node, ta).title).toBe('Madurai District Police — தமிழ்நாடு காவல்துறை அமைப்பு');
  });

  it('names a police unit the way people search it', () => {
    const unit = (n: object) => policeStructureNodeMeta({ kind: 'sub_wing', noteYear: '2026-27', chain: [{ name: 'Intelligence Wing' }], ...n } as unknown as PoliceStructureNode, en);
    const ociu = unit({ slug: 'ociu', name: 'Organised Crime Intelligence Unit', abbr: 'OCIU', summary: 'Formed in 2010.' });
    expect(ociu).toMatchObject({ title: 'OCIU: Organised Crime Intelligence Unit, Tamil Nadu Police', description: 'Organised Crime Intelligence Unit: Formed in 2010.' });
    expect(unit({ name: "'Singappen' Special Task Force", headTitle: 'Inspector General of Police', summary: 'New.' }))
      .toMatchObject({ title: 'Singappen Special Task Force, Tamil Nadu Police: role & who heads it', description: 'Singappen Special Task Force: headed by the Inspector General of Police. New.' });
    expect(unit({ name: "'Q' Branch CID", abbr: 'Q Branch' }).title).toBe('Q Branch CID, Tamil Nadu Police');
    expect(unit({ name: 'Tamil Nadu Special Police Battalions', abbr: 'TSP' }).title).toBe('TSP: Tamil Nadu Special Police Battalions');
  });

  it('district map: the open district leads', () => {
    expect(districtMapMeta({ name: 'Madurai', nameLocal: 'மதுரை' }, en).title).toBe('Madurai district map: taluks & villages');
    expect(districtMapMeta({ name: 'Madurai', nameLocal: 'மதுரை' }, ta).title).toBe('மதுரை மாவட்ட வரைபடம்: வட்டங்கள் & கிராமங்கள்');
    expect(districtMapMeta({ name: 'Ariyalur', nameLocal: 'ARIYALUR' }, ta).title).toContain('Ariyalur');
  });

  it('district: says what the page holds (same as seoDistrictPage)', () => {
    const m = districtMeta({ slug: 'namakkal' }, 'Namakkal', en);
    expect(m.title).toBe('Namakkal district — Collector, police, MLAs & taluks');
    expect(m.description).toBe('Namakkal district, Tamil Nadu: who is the District Collector, the police leadership, the MLAs and MPs, its taluks, and the civic issues citizens report.');
    expect(m.url).toBe('/districts/namakkal');
  });

  it('Mudhalvarin Mugavari: answers how to petition (same as seoDepartmentPage)', () => {
    const m = cmHelplineMeta(en);
    expect(m.title).toBe('Mudhalvarin Mugavari (CM Helpline 1100) — how to petition');
    expect(m.description?.length ?? 0).toBeLessThanOrEqual(158);
    expect(m.url).toBe('/departments/mudhalvarin-mugavari');
  });

  it('hides phone numbers and emails exactly as MaskContactDetails does (contact_mask_test.go)', () => {
    const cases: [string, string][] = [
      ['call 9488253981,8248646620 please', 'call [phone number hidden],[phone number hidden] please'],
      ['கைபேசி எண்: 8056588329 \u200bபெறுநர்', 'கைபேசி எண்: [phone number hidden] \u200bபெறுநர்'],
      ['+91 98765 43210 or 098765-43210', '[phone number hidden] or [phone number hidden]'],
      ['write to someone.name@gmail.com today', 'write to [email hidden] today'],
      ['சென்னை - 600009, door 139/73A', 'சென்னை - 600009, door 139/73A'],
      ['since 1995, 40 KM for ₹1,350', 'since 1995, 40 KM for ₹1,350'],
      ['office 044 2567 1234', 'office 044 2567 1234'],
      ['ref 1234567890', 'ref 1234567890'],
      ['', ''],
    ];
    for (const [input, want] of cases) expect(maskContactDetails(input)).toBe(want);
  });
});
