import type { Commitment, CommitmentEvidence, DeliveryStage } from './announcements.models';

/**
 * Delivery stages of a commitment, earliest first. A commitment reaches a
 * stage only when a dated official document supports it (backend
 * commitment_evidence.go). Colours are design-token vars, one hue per stage.
 */
export interface StageDef {
  key: DeliveryStage;
  label: string;
  labelTa: string;
  /** What the stage needs, in plain words. */
  means: string;
  meansTa: string;
  color: string;
}

export const DELIVERY_STAGES: readonly StageDef[] = [
  { key: 'pledged', label: 'Pledged', labelTa: 'வாக்குறுதி', color: 'var(--border-strong)',
    means: 'In the party manifesto. No official step found yet.', meansTa: 'கட்சி தேர்தல் அறிக்கையில் உள்ளது. அதிகாரப்பூர்வ நடவடிக்கை இதுவரை கண்டறியப்படவில்லை.' },
  { key: 'announced', label: 'Announced', labelTa: 'அறிவிக்கப்பட்டது', color: 'var(--earth-blue)',
    means: "The government said it will do it: the Governor's Address, an Assembly statement or a government press release.", meansTa: 'அரசு செய்வதாக அறிவித்தது: ஆளுநர் உரை, சட்டமன்ற அறிக்கை அல்லது அரசு செய்திக்குறிப்பு.' },
  { key: 'funded', label: 'Funded', labelTa: 'நிதி ஒதுக்கப்பட்டது', color: 'var(--blue-600)',
    means: 'Money set aside in the state budget.', meansTa: 'மாநில நிதிநிலை அறிக்கையில் நிதி ஒதுக்கப்பட்டது.' },
  { key: 'ordered', label: 'Ordered', labelTa: 'ஆணையிடப்பட்டது', color: 'var(--amber-600)',
    means: 'A Government Order, Act or Gazette notification sets the rules.', meansTa: 'அரசாணை, சட்டம் அல்லது அரசிதழ் அறிவிப்பு விதிகளை வகுக்கிறது.' },
  { key: 'launched', label: 'Launched', labelTa: 'தொடங்கப்பட்டது', color: 'var(--teal-600)',
    means: 'Officially launched, or the first benefits handed over.', meansTa: 'அதிகாரப்பூர்வமாகத் தொடங்கப்பட்டது அல்லது முதல் பயன்கள் வழங்கப்பட்டன.' },
  { key: 'delivering', label: 'Delivering', labelTa: 'செயல்பாட்டில்', color: 'var(--status-resolved-fg)',
    means: 'Official figures show people reached or money paid.', meansTa: 'பயனடைந்தோர் அல்லது வழங்கப்பட்ட தொகையை அதிகாரப்பூர்வ எண்ணிக்கைகள் காட்டுகின்றன.' },
];

export function stageDef(key: string | undefined): StageDef {
  return DELIVERY_STAGES.find((s) => s.key === key) ?? DELIVERY_STAGES[0];
}

export function stageIndex(key: string | undefined): number {
  return Math.max(0, DELIVERY_STAGES.findIndex((s) => s.key === key));
}

/** Counts by stage (every stage present). */
export function countByStage(cs: readonly Commitment[]): Record<DeliveryStage, number> {
  const out = Object.fromEntries(DELIVERY_STAGES.map((s) => [s.key, 0])) as Record<DeliveryStage, number>;
  for (const c of cs) out[c.stage ?? 'pledged']++;
  return out;
}

/** The newest official steps across commitments, one per commitment and date. */
export function latestSteps(cs: readonly Commitment[], n: number): { c: Commitment; e: CommitmentEvidence }[] {
  const all = cs.flatMap((c) => (c.evidence ?? []).map((e) => ({ c, e })));
  all.sort((a, b) => b.e.date.localeCompare(a.e.date) || b.e.id - a.e.id);
  const seen = new Set<string>();
  const out: { c: Commitment; e: CommitmentEvidence }[] = [];
  for (const x of all) {
    const k = `${x.c.id}:${x.e.date}`;
    if (seen.has(k)) continue;
    seen.add(k);
    out.push(x);
    if (out.length === n) break;
  }
  return out;
}
