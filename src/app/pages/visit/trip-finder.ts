import { LucideBuilding2, LucideFlame, LucideFootprints, LucideLandmark, LucideMountain, LucideWaves } from '@lucide/angular';
import type { Interest, LocalText } from '../../core/heritage/heritage.models';
import type { FilterChipOption } from '../../ui/filter-chips.component';

export interface LatLng {
  lat: number;
  lng: number;
}

/** The interest chips, in display order; `label` is a dictionary key. */
export const INTERESTS: readonly { value: Interest; label: string; icon: FilterChipOption['icon'] }[] = [
  { value: 'pilgrim', label: 'Pilgrimage', icon: LucideFlame },
  { value: 'hills', label: 'Hills and waterfalls', icon: LucideMountain },
  { value: 'sea', label: 'Sea and beaches', icon: LucideWaves },
  { value: 'heritage', label: 'History', icon: LucideLandmark },
  { value: 'city', label: 'In the city', icon: LucideBuilding2 },
  { value: 'trek', label: 'Walks and treks', icon: LucideFootprints },
];

/** Trip lengths; the value is `min-max` in days. */
export const LENGTHS: readonly { value: string; label: string }[] = [
  { value: '1-1', label: '1 day' },
  { value: '2-3', label: '2 to 3 days' },
  { value: '4-99', label: '4 days or more' },
];

/** Cities to measure our own trips from. */
export const CITIES: Readonly<Record<string, LatLng & { name: LocalText }>> = {
  chennai: { name: { en: 'Chennai', ta: 'சென்னை' }, lat: 13.08, lng: 80.27 },
  coimbatore: { name: { en: 'Coimbatore', ta: 'கோயம்புத்தூர்' }, lat: 11.0, lng: 76.97 },
  madurai: { name: { en: 'Madurai', ta: 'மதுரை' }, lat: 9.92, lng: 78.12 },
  tiruchirappalli: { name: { en: 'Tiruchirappalli', ta: 'திருச்சிராப்பள்ளி' }, lat: 10.8, lng: 78.69 },
  salem: { name: { en: 'Salem', ta: 'சேலம்' }, lat: 11.66, lng: 78.15 },
  tirunelveli: { name: { en: 'Tirunelveli', ta: 'திருநெல்வேலி' }, lat: 8.73, lng: 77.7 },
  vellore: { name: { en: 'Vellore', ta: 'வேலூர்' }, lat: 12.92, lng: 79.13 },
};

export function fits(item: { days: number; for: readonly Interest[] }, interest: string, length: string): boolean {
  if (interest && !item.for.includes(interest as Interest)) return false;
  const [min, max] = LENGTHS.some((l) => l.value === length) ? length.split('-').map(Number) : [0, 999];
  return item.days >= min && item.days <= max;
}

/** Straight-line distance in kilometres. */
export function distanceKm(a: LatLng, b: LatLng): number {
  const rad = Math.PI / 180;
  const h =
    Math.sin(((b.lat - a.lat) * rad) / 2) ** 2 +
    Math.cos(a.lat * rad) * Math.cos(b.lat * rad) * Math.sin(((b.lng - a.lng) * rad) / 2) ** 2;
  return 12742 * Math.asin(Math.sqrt(h));
}

/** Distance to the closest stop of a trip. */
export function nearestKm(points: readonly [number, number][], from: LatLng): number {
  return Math.min(...points.map(([lat, lng]) => distanceKm(from, { lat, lng })));
}

/** Total length of the straight lines between the stops. */
export function pathKm(stops: readonly LatLng[]): number {
  return stops.slice(1).reduce((sum, s, i) => sum + distanceKm(stops[i], s), 0);
}

/** Two or more stops, all within 60 km of the first. */
export function isCloseTogether(stops: readonly LatLng[]): boolean {
  return stops.length > 1 && stops.every((s) => distanceKm(stops[0], s) < 60);
}

/** Keeps the first stop and always goes to the closest one left. */
export function shorterOrder<T extends LatLng>(stops: readonly T[]): T[] {
  const left = stops.slice(1);
  const out = stops.slice(0, 1);
  while (left.length) {
    const here = out[out.length - 1];
    let best = 0;
    left.forEach((s, i) => { if (distanceKm(here, s) < distanceKm(here, left[best])) best = i; });
    out.push(...left.splice(best, 1));
  }
  return pathKm(out) < pathKm(stops) ? out : [...stops];
}
