/**
 * Visual identity for each citizen issue category — a Lucide icon name + brand
 * color + background color. Used to render coloured category badges/chips across
 * the issues board, map popovers, detail pages and the landing page category grid.
 *
 * The `icon` string is the kebab-case Lucide icon name registered via
 * `provideLucideIcons()` and matched with `LucideDynamicIcon` (`[lucideIcon]`).
 * It mirrors the `icon` column in the `issue_categories` DB table (seeded by Go).
 */
export interface IssueCategoryStyle {
  /** Lucide icon name (kebab-case), e.g. 'construction', 'droplets'. */
  icon: string;
  /** Foreground color (text + icon). */
  color: string;
  /** Badge / chip background color (soft tint matching the foreground). */
  bg: string;
}

/* Warm-aligned category palette — foregrounds drawn from the earthy categorical
   family (--earth-*) + functional status hues, backgrounds from soft token tints.
   Cold indigo/blue retired. Values are design tokens; every consumer renders them
   in a CSS context (inline style attributes / [style] bindings) where var() resolves. */
const STYLES: Record<string, IssueCategoryStyle> = {
  'roads-potholes':     { icon: 'construction',   color: 'var(--earth-ochre)',  bg: 'var(--amber-50)' },
  'streetlights':       { icon: 'lightbulb',      color: 'var(--amber-700)',    bg: 'var(--amber-50)' },
  'water-supply':       { icon: 'droplets',        color: 'var(--earth-teal)',   bg: 'var(--teal-50)' },
  'electricity':        { icon: 'zap',             color: 'var(--earth-clay)',   bg: 'var(--orange-50)' },
  'drainage-sewage':    { icon: 'waves',           color: 'var(--teal-700)',     bg: 'var(--teal-50)' },
  'garbage-sanitation': { icon: 'trash-2',         color: 'var(--red-600)',      bg: 'var(--red-50)' },
  'public-health':      { icon: 'heart-pulse',     color: 'var(--earth-plum)',   bg: 'var(--red-50)' },
  'public-transport':   { icon: 'bus',             color: 'var(--earth-green)',  bg: 'var(--status-green-50)' },
  'ration-pds':         { icon: 'shopping-cart',   color: 'var(--earth-plum)',   bg: 'var(--surface-muted)' },
  'education':          { icon: 'book-open',       color: 'var(--earth-blue)',   bg: 'var(--blue-50)' },
  'land-revenue':       { icon: 'land-plot',       color: 'var(--earth-brown)',  bg: 'var(--surface-sand)' },
  'environment':        { icon: 'leaf',            color: 'var(--earth-green)',  bg: 'var(--status-green-50)' },
  'corruption-bribery': { icon: 'triangle-alert',  color: 'var(--red-600)',      bg: 'var(--red-50)' },
  'women-safety':       { icon: 'shield-alert',    color: 'var(--earth-plum)',   bg: 'var(--surface-muted)' },
  'stray-animals':      { icon: 'dog',             color: 'var(--earth-brown)',  bg: 'var(--orange-50)' },
  'encroachment':       { icon: 'fence',           color: 'var(--earth-ochre)',  bg: 'var(--amber-50)' },
  'public-safety-hazards': { icon: 'siren',        color: 'var(--orange-600)',   bg: 'var(--orange-50)' },
  'heritage-monuments': { icon: 'landmark',        color: 'var(--earth-brown)',  bg: 'var(--surface-sand)' },
  'bridges-flyovers':   { icon: 'route',           color: 'var(--earth-brown)',  bg: 'var(--surface-sand)' },
  'road-safety':        { icon: 'traffic-cone',    color: 'var(--orange-600)',   bg: 'var(--orange-50)' },
  'water-bodies':       { icon: 'waves',           color: 'var(--earth-teal)',   bg: 'var(--teal-50)' },
  'dams-canals':        { icon: 'dam',             color: 'var(--earth-blue)',   bg: 'var(--blue-50)' },
  'flooding-drainage':  { icon: 'cloud-rain',      color: 'var(--teal-700)',     bg: 'var(--teal-50)' },
  'govt-buildings':     { icon: 'building-2',      color: 'var(--earth-plum)',   bg: 'var(--surface-muted)' },
  'port-facilities':    { icon: 'anchor',          color: 'var(--earth-blue)',   bg: 'var(--blue-50)' },
  // Natural Resources. 'land-plot' is already registered in every category-rendering
  // component (reused from land-revenue) — a dedicated 'pickaxe' icon is a later polish.
  'mining-quarrying':   { icon: 'land-plot',       color: 'var(--earth-clay)',   bg: 'var(--orange-50)' },
  'other':              { icon: 'circle-ellipsis', color: 'var(--stone-600)',    bg: 'var(--surface-muted)' },
};

const DEFAULT: IssueCategoryStyle = { icon: 'tag', color: 'var(--stone-600)', bg: 'var(--surface-muted)' };

export function issueCategoryStyle(slug: string | undefined): IssueCategoryStyle {
  return (slug && STYLES[slug]) || DEFAULT;
}
