import { yearSeries } from './dam-years';

describe('yearSeries', () => {
  const p = (day: string, storageMcft: number) => ({ day, levelFt: 0, storageMcft });

  it('draws one line per year over the same January to December', () => {
    const y = yearSeries([p('2025-12-31', 50), p('2026-01-01', 40), p('2026-01-02', 20)], 200);
    expect(y.map((l) => l.year)).toEqual([2025, 2026]);
    expect(y[1].points).toEqual([[Date.UTC(2024, 0, 1), 20], [Date.UTC(2024, 0, 2), 10]]);
    expect(new Date(y[0].points[0][0]).toISOString().slice(5, 10)).toBe('12-31');
  });

  it('breaks the line where more than ten days are missing', () => {
    const y = yearSeries([p('2025-03-01', 10), p('2025-03-11', 10), p('2025-04-01', 10)], 100);
    expect(y[0].points.map((x) => x[1])).toEqual([10, 10, null, 10]);
  });

  it('has nothing to draw without a capacity', () => {
    expect(yearSeries([p('2025-03-01', 10)], 0)).toEqual([]);
  });
});
