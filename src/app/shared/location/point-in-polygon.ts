/**
 * Planar point-in-polygon for GeoJSON constituency boundaries.
 *
 * Even-odd ray casting over every ring (outer + holes) of every
 * Polygon/MultiPolygon in the collection. At assembly-constituency scale planar
 * lat/lng is effectively exact, and this deliberately sidesteps d3-geo's
 * spherical `geoContains`, which can invert on PostGIS-dissolved rings whose
 * winding order isn't guaranteed. A single even-odd accumulator across all rings
 * is correct for disjoint MultiPolygon parts and for holes (a point in a hole
 * gets an even crossing count → outside).
 *
 * Coordinates follow GeoJSON order: [lng, lat].
 */
type Ring = number[][];

function ringsOf(fc: GeoJSON.FeatureCollection | null | undefined): Ring[] {
  const out: Ring[] = [];
  for (const f of fc?.features ?? []) {
    const g = f.geometry;
    if (!g) continue;
    if (g.type === 'Polygon') {
      for (const r of g.coordinates) out.push(r as Ring);
    } else if (g.type === 'MultiPolygon') {
      for (const poly of g.coordinates) for (const r of poly) out.push(r as Ring);
    }
  }
  return out;
}

/** First (outer) ring of every polygon — used to punch holes in a dimming mask. */
export function outerRingsOf(fc: GeoJSON.FeatureCollection | null | undefined): Ring[] {
  const out: Ring[] = [];
  for (const f of fc?.features ?? []) {
    const g = f.geometry;
    if (!g) continue;
    if (g.type === 'Polygon') {
      if (g.coordinates[0]) out.push(g.coordinates[0] as Ring);
    } else if (g.type === 'MultiPolygon') {
      for (const poly of g.coordinates) if (poly[0]) out.push(poly[0] as Ring);
    }
  }
  return out;
}

/** True when [lng, lat] falls inside the boundary (any polygon, excluding holes). */
export function pointInFeatureCollection(
  fc: GeoJSON.FeatureCollection | null | undefined,
  lng: number,
  lat: number,
): boolean {
  let inside = false;
  for (const ring of ringsOf(fc)) {
    for (let i = 0, j = ring.length - 1; i < ring.length; j = i++) {
      const xi = ring[i][0];
      const yi = ring[i][1];
      const xj = ring[j][0];
      const yj = ring[j][1];
      if (yi > lat !== yj > lat && lng < ((xj - xi) * (lat - yi)) / (yj - yi) + xi) {
        inside = !inside;
      }
    }
  }
  return inside;
}
