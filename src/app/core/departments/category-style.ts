/**
 * Visual identity for each department sector/category — a Lucide icon name + colors
 * used as a "logo-like" emblem across the home hub, sectors overview and department
 * pages. (We have no official per-department logo assets; if real logos are added
 * later as a `logo` URL, components can prefer that and fall back to this.)
 */
export interface CategoryStyle {
  icon: string; // Lucide icon name (e.g. 'building', 'wallet')
  color: string;
  bg: string;
}

/* Warm-aligned sector palette — foregrounds drawn from the earthy categorical
   family (--earth-*) + functional status hues, backgrounds from soft token tints.
   Cold indigo/blue/violet/pink retired. Values are design tokens; consumers render
   them in a CSS context ([style] / [style.x] bindings) where var() resolves. */
const STYLES: Record<string, CategoryStyle> = {
  'Administration & Revenue': { icon: 'building', color: 'var(--earth-brown)', bg: 'var(--surface-sand)' },
  'Finance & Commerce': { icon: 'wallet', color: 'var(--earth-teal)', bg: 'var(--teal-50)' },
  Health: { icon: 'heart', color: 'var(--red-600)', bg: 'var(--red-50)' },
  Education: { icon: 'book-open', color: 'var(--earth-blue)', bg: 'var(--blue-50)' },
  'Agriculture & Environment': { icon: 'sun', color: 'var(--earth-green)', bg: 'var(--status-green-50)' },
  'Infrastructure & Energy': { icon: 'zap', color: 'var(--amber-700)', bg: 'var(--amber-50)' },
  'Industry & IT': { icon: 'settings', color: 'var(--earth-plum)', bg: 'var(--surface-muted)' },
  'Law & Order': { icon: 'shield', color: 'var(--earth-olive)', bg: 'var(--surface-muted)' },
  'Social Welfare': { icon: 'users', color: 'var(--earth-plum)', bg: 'var(--surface-muted)' },
  'Tourism, Culture & Sports': { icon: 'compass', color: 'var(--earth-clay)', bg: 'var(--orange-50)' }
};

const DEFAULT_STYLE: CategoryStyle = { icon: 'building', color: 'var(--stone-600)', bg: 'var(--surface-muted)' };

export function categoryStyle(category: string | undefined): CategoryStyle {
  return (category && STYLES[category]) || DEFAULT_STYLE;
}
