/**
 * Shared GIS types for the department/health/police portal "Map" tab —
 * consumed by both the shared `<app-issues-map>` overlay/hotspot inputs and
 * the reusable `<app-portal-geo>` view.
 */

/** A togglable facility layer (hospitals, police stations, government offices, …)
 *  rendered on `<app-issues-map>` as small coloured circle markers. */
export interface MapOverlay {
  key: string;
  label: string;
  /** CSS custom-property name (e.g. '--map-marker-department') resolved via the
   *  tokenColor bridge — Leaflet needs a literal colour string, not var(...). */
  colorVar: string;
  points: MapOverlayPoint[];
}

/** A togglable polyline layer (river lines, canal networks, …) rendered on
 *  `<app-issues-map>` as muted L.geoJSON lines. Optional and additive —
 *  consumers that never pass line layers render exactly as before. */
export interface MapLineLayer {
  key: string;
  label: string;
  /** CSS custom-property name resolved via the tokenColor bridge. */
  colorVar: string;
  geojson: GeoJSON.FeatureCollection;
}

export interface MapOverlayPoint {
  id: number;
  name: string;
  latitude: number;
  longitude: number;
}

/** One ULB ward polygon + its issue rollup, for the seat-fenced ward
 *  choropleth (GET /rep/insights/wards/geo). Geometry is simplified
 *  server-side; `open` drives the fill ramp. */
export interface WardGeoFeature {
  wardId: number;
  label: string;
  labelLocal?: string;
  total: number;
  open: number;
  geojson: GeoJSON.Geometry;
}

/** One grid cell of the issue-density hotspot layer (GET .../insights/hotspots). */
export interface HotspotCell {
  lat: number;
  lng: number;
  total: number;
  open: number;
  breached: number;
  avgOpenAgeDays: number;
  topCategory: string;
  bbox: [number, number, number, number];
}

/** One administrative unit's rollup on the geo-benchmark endpoint (GET .../insights/geo). */
export interface GeoUnit {
  id: number;
  lgdCode: string;
  name: string;
  total: number;
  open: number;
  resolved: number;
  resolutionRate: number;
  breached: number;
}
