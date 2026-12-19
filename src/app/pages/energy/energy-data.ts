import type { EnergyRenewables, EnergyStateCapacity, EnergyStats } from '../energy-portal/energy-portal.models';

/** The comparison set (same as the Industries page), Tamil Nadu first. */
export const PEER_STATES = ['Tamil Nadu', 'Maharashtra', 'Gujarat', 'Karnataka', 'Uttar Pradesh', 'Telangana', 'Andhra Pradesh', 'Kerala'] as const;

export const STATE_TA: Record<string, string> = {
  'Tamil Nadu': 'தமிழ்நாடு', Maharashtra: 'மகாராஷ்டிரா', Gujarat: 'குஜராத்', Karnataka: 'கர்நாடகா',
  'Uttar Pradesh': 'உத்தரப் பிரதேசம்', Telangana: 'தெலங்கானா', 'Andhra Pradesh': 'ஆந்திரப் பிரதேசம்', Kerala: 'கேரளா',
  'All India': 'அகில இந்தியா',
};

/** Official TNPDCL / regulator services (checked 26 Nov 2026). The planned-
 *  shutdown lookup is CAPTCHA-gated, so it is linked, never scraped. */
export const POWER_SERVICES = {
  minnagamTel: 'tel:+919498794987',
  minnagam: '94987 94987',
  complaint: 'https://ccms.tangedco.org/tangedco-public/',
  shutdowns: 'https://www.tnebltd.gov.in/outages/viewshutdown.xhtml',
  onlineServices: 'https://www.tnpdcl.org/en/tnpdcl/online-services/online-sevices/',
  newConnection: 'https://app1.tangedco.org/nsconline/',
  rooftopSolar: 'https://pmsuryaghar.gov.in/',
  rooftopGuide: 'https://www.tnpdcl.org/en/tnpdcl/consumer-info/pmsurya/',
  cgrf: 'https://www.tnebltd.gov.in/cgrfonline/',
  tnerc: 'https://tnerc.tn.gov.in/',
  tnpdcl: 'https://www.tnpdcl.org/en/tnpdcl/',
} as const;

/** Who runs what, after the 2024 restructuring of TANGEDCO. */
export const POWER_AGENCIES = [
  { name: 'Energy Department', role: 'Policy and oversight', roleTa: 'கொள்கை, மேற்பார்வை' },
  { name: 'TNPDCL', role: 'Distribution: connections, bills, power-cut complaints', roleTa: 'பகிர்மானம்: இணைப்பு, கட்டணம், மின்தடை புகார்' },
  { name: 'TNPGCL', role: 'State thermal and gas power stations', roleTa: 'மாநில அனல், எரிவாயு மின் நிலையங்கள்' },
  { name: 'TNGECL', role: 'Hydro and renewable energy', roleTa: 'நீர்மின், புதுப்பிக்கத்தக்க ஆற்றல்' },
  { name: 'TANTRANSCO', role: 'High-voltage transmission', roleTa: 'உயர் மின்னழுத்தப் பரிமாற்றம்' },
  { name: 'SLDC', role: 'Runs the state grid day to day', roleTa: 'மாநில மின்கட்டமைப்பை நாள்தோறும் இயக்குகிறது' },
  { name: 'TNERC', role: 'Sets tariffs; Electricity Ombudsman', roleTa: 'கட்டணம் நிர்ணயம்; மின் குறைதீர்ப்பாளர்' },
  { name: 'TEDA', role: 'Renewable energy schemes', roleTa: 'புதுப்பிக்கத்தக்க ஆற்றல் திட்டங்கள்' },
] as const;

export interface MixSlice {
  key: string;
  label: string;
  labelTa: string;
  mw: number;
  /** Design-token CSS variable name. */
  color: string;
}

/**
 * Tamil Nadu's installed capacity by source: CEA's conventional fuels and its
 * renewables total, split into wind / solar / bio-power with MNRE's figures —
 * the remainder (small hydro and rounding) as its own slice, so the slices add
 * up to CEA's total exactly.
 */
export function capacityMix(tn: EnergyStateCapacity, re?: EnergyRenewables): MixSlice[] {
  const out: MixSlice[] = [
    { key: 'coal', label: 'Coal', labelTa: 'நிலக்கரி', mw: tn.coalMw + tn.dieselMw, color: '--earth-brown' },
    { key: 'lignite', label: 'Lignite', labelTa: 'பழுப்பு நிலக்கரி', mw: tn.ligniteMw, color: '--earth-ochre' },
    { key: 'nuclear', label: 'Nuclear', labelTa: 'அணுமின்', mw: tn.nuclearMw, color: '--earth-plum' },
    { key: 'hydro', label: 'Hydro', labelTa: 'நீர்மின்', mw: tn.hydroMw, color: '--earth-blue' },
    { key: 'gas', label: 'Gas', labelTa: 'எரிவாயு', mw: tn.gasMw, color: '--blue-600' },
  ];
  if (re && re.windMw + re.solarMw + re.bioMw <= tn.resMw + 0.5) {
    out.push(
      { key: 'solar', label: 'Solar', labelTa: 'சூரிய மின்', mw: re.solarMw, color: '--amber-600' },
      { key: 'wind', label: 'Wind', labelTa: 'காற்றாலை', mw: re.windMw, color: '--earth-teal' },
      { key: 'bio', label: 'Bio-power', labelTa: 'உயிரி மின்', mw: re.bioMw, color: '--earth-olive' },
      { key: 'other', label: 'Small hydro & other', labelTa: 'சிறு நீர்மின் & பிற', mw: Math.max(0, tn.resMw - re.windMw - re.solarMw - re.bioMw), color: '--teal-600' },
    );
  } else {
    out.push({ key: 'res', label: 'Wind, solar & other renewables', labelTa: 'காற்று, சூரிய & பிற', mw: tn.resMw, color: '--earth-teal' });
  }
  return out.filter((s) => s.mw > 0.005).sort((a, b) => b.mw - a.mw);
}

export interface PeerRank {
  key: string;
  label: string;
  labelTa: string;
  value: number;
  rank: number;
  /** ISO date of a dated figure. */
  period: string;
  /** Shown instead of the date for annual figures ("2024-25"). */
  periodLabel?: string;
  /** 'high' = bigger is better. */
  better: 'high' | 'low';
}

/** Rank of Tamil Nadu among the peers present (ties share a rank). */
function rankOf(values: Record<string, number>, better: 'high' | 'low'): number {
  const tn = values['Tamil Nadu'];
  return 1 + Object.entries(values).filter(([k, v]) => k !== 'Tamil Nadu' && (better === 'high' ? v > tn : v < tn)).length;
}

/** The ranks the Overview and Compare tab show, all from official series. */
export function peerRanks(stats: EnergyStats): PeerRank[] {
  const out: PeerRank[] = [];
  const caps = (stats.capacity?.states ?? []).filter((s) => (PEER_STATES as readonly string[]).includes(s.state));
  if (caps.some((s) => s.state === 'Tamil Nadu')) {
    const total = Object.fromEntries(caps.map((s) => [s.state, s.totalMw]));
    const re = Object.fromEntries(caps.map((s) => [s.state, s.renewableSharePct]));
    const period = stats.capacity!.asOf;
    out.push({ key: 'capacity', label: 'Installed capacity', labelTa: 'நிறுவப்பட்ட திறன்', value: total['Tamil Nadu'], rank: rankOf(total, 'high'), period, better: 'high' });
    out.push({ key: 'renewable', label: 'Renewable share of capacity', labelTa: 'புதுப்பிக்கத்தக்க பங்கு', value: re['Tamil Nadu'], rank: rankOf(re, 'high'), period, better: 'high' });
  }
  const peers = stats.daily.peers;
  if (peers.some((p) => p.state === 'Tamil Nadu')) {
    const peak = Object.fromEntries(peers.map((p) => [p.state, p.demandMetMw]));
    const energy = Object.fromEntries(peers.map((p) => [p.state, p.energyMetMu]));
    const period = peers[0].date;
    out.push({ key: 'peak', label: 'Peak demand met', labelTa: 'உச்ச மின்தேவை', value: peak['Tamil Nadu'], rank: rankOf(peak, 'high'), period, better: 'high' });
    out.push({ key: 'energy', label: 'Electricity supplied in a day', labelTa: 'ஒரு நாள் வழங்கிய மின்சாரம்', value: energy['Tamil Nadu'], rank: rankOf(energy, 'high'), period, better: 'high' });
  }
  // Annual measures: losses (lower is better) and use per person.
  const annual: [string, string, string, 'high' | 'low'][] = [
    ['atc', 'Power lost or unpaid (AT&C)', 'இழப்பு அல்லது வசூலாகாத மின்சாரம் (AT&C)', 'low'],
    ['perCapita', 'Electricity use per person', 'ஒருவருக்கான மின் பயன்பாடு', 'high'],
  ];
  for (const [key, label, labelTa, better] of annual) {
    const m = stats.annual?.measures.find((x) => x.key === key);
    const vals = Object.fromEntries((m?.values ?? []).filter((v) => (PEER_STATES as readonly string[]).includes(v.state)).map((v) => [v.state, v.value]));
    if (m && vals['Tamil Nadu'] != null) {
      out.push({ key, label, labelTa, value: vals['Tamil Nadu'], rank: rankOf(vals, better), period: '', periodLabel: m.periodLabel, better });
    }
  }
  return out;
}

export function ordinal(n: number, ta: boolean): string {
  if (ta) return `${n}-ஆவது`;
  const s = ['th', 'st', 'nd', 'rd'];
  const v = n % 100;
  return `${n}${s[(v - 20) % 10] || s[v] || s[0]}`;
}

export function fmtNum(v: number | null | undefined, digits = 0): string {
  return v == null || !Number.isFinite(v) ? '—' : v.toLocaleString('en-IN', { maximumFractionDigits: digits, minimumFractionDigits: digits });
}

export function fmtDate(v: string | undefined, ta: boolean): string {
  if (!v) return '';
  return new Intl.DateTimeFormat(ta ? 'ta-IN' : 'en-IN', { day: 'numeric', month: 'short', year: 'numeric', timeZone: 'UTC' }).format(new Date(v));
}
