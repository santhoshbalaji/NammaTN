import type { DamPoint } from '../../core/areas/area.models';

export interface YearLine {
  year: number;
  /** [day of a leap year as a timestamp, percent of capacity]; null breaks the line. */
  points: [number, number | null][];
}

const DAY = 86_400_000;

/**
 * One line per calendar year, all drawn over the same January to December.
 * A gap of more than ten days in the reports breaks the line, so missing days
 * never look like a steady level.
 */
export function yearSeries(history: readonly DamPoint[], capacity: number): YearLine[] {
  if (!capacity) return [];
  const years = new Map<number, YearLine>();
  let last = 0;
  for (const p of history) {
    const [y, m, d] = p.day.split('-').map(Number);
    const at = Date.UTC(2024, m - 1, d);
    let line = years.get(y);
    if (!line) {
      line = { year: y, points: [] };
      years.set(y, line);
      last = at;
    }
    if (at - last > 10 * DAY) line.points.push([last + DAY, null]);
    line.points.push([at, Math.round((1000 * p.storageMcft) / capacity) / 10]);
    last = at;
  }
  return [...years.values()].sort((a, b) => a.year - b.year);
}
