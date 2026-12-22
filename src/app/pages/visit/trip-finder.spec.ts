import { fits, isCloseTogether, nearestKm, pathKm, shorterOrder } from './trip-finder';

const at = (lat: number, lng: number) => ({ lat, lng });

describe('trip finder', () => {
  it('matches the interest and the length; an unknown length does not filter', () => {
    const trip = { days: 2, for: ['pilgrim', 'heritage'] as const };
    expect(fits(trip, '', '')).toBe(true);
    expect(fits(trip, 'pilgrim', '2-3')).toBe(true);
    expect(fits(trip, 'sea', '')).toBe(false);
    expect(fits(trip, '', '1-1')).toBe(false);
    expect(fits(trip, '', 'junk')).toBe(true);
  });

  it('measures to the closest stop', () => {
    expect(Math.round(nearestKm([[9.92, 78.12], [13.08, 80.27]], at(13.08, 80.27)))).toBe(0);
    expect(nearestKm([[9.92, 78.12]], at(13.08, 80.27))).toBeGreaterThan(400);
  });

  it('knows a one-town trip from one across the state', () => {
    expect(isCloseTogether([at(13.03, 80.27), at(13.07, 80.26)])).toBe(true);
    expect(isCloseTogether([at(13.03, 80.27), at(9.92, 78.12)])).toBe(false);
    expect(isCloseTogether([at(12.23, 79.07)])).toBe(false);
  });

  it('shortens a zigzag, keeps the start and leaves a good order alone', () => {
    const zigzag = [at(8, 78), at(12, 78), at(9, 78), at(11, 78)];
    const out = shorterOrder(zigzag);
    expect(out.map((s) => s.lat)).toEqual([8, 9, 11, 12]);
    expect(pathKm(out)).toBeLessThan(pathKm(zigzag));
    expect(shorterOrder(out)).toEqual(out);
    expect(shorterOrder([])).toEqual([]);
  });
});
