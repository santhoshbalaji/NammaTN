// NammaTN: the helm button's variant / size class strings, in a file with NO
// imports so the initial-bundle `uiBtn` (src/app/ui/ui-btn.directive.ts) can
// share them without pulling class-variance-authority, clsx or tailwind-merge
// (~21 kB gzip) into every first load. `hlmBtn`'s cva recipe is built from
// these same maps — edit the look here and both stay identical.
export const BUTTON_BASE = 'hlm-btn group/button';

export const BUTTON_VARIANTS = {
  default: 'bg-primary text-primary-foreground hover:bg-(--brand-fill-hover)',
  outline: 'border border-input bg-card text-(--text-secondary) hover:bg-accent',
  secondary: 'border border-input bg-card text-foreground hover:bg-accent',
  ghost: 'text-(--text-secondary) hover:bg-accent hover:text-foreground',
  destructive: 'bg-destructive text-destructive-foreground hover:brightness-95 focus-visible:ring-destructive',
  link: 'text-(--text-brand) underline-offset-4 hover:underline',
} as const;

export const BUTTON_SIZES = {
  default: 'gap-2 px-4 py-2',
  xs: 'gap-1 rounded-md px-2 py-1 text-xs',
  sm: 'gap-1.5 rounded-md px-3 py-1.5 text-xs',
  lg: 'gap-2 px-5 py-2.5',
  icon: 'size-9',
  'icon-xs': 'size-6 rounded-md',
  'icon-sm': 'size-8 rounded-md',
  'icon-lg': 'size-10',
} as const;

export type ButtonVariant = keyof typeof BUTTON_VARIANTS;
export type ButtonSize = keyof typeof BUTTON_SIZES;
