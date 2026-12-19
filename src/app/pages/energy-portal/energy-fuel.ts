import { I18nService } from '../../core/i18n/i18n.service';

/**
 * Fuel-type presentation helpers shared by the portal home, the generation tab,
 * and the public /energy page — so a fuel's label and colour read identically
 * everywhere. Colours are design-token CSS variables (no hex literals), keeping
 * the mix chart on the brand palette in light and dark.
 */

const FUEL_LABELS: Record<string, string> = {
  thermal: 'Thermal (coal)',
  lignite: 'Lignite',
  gas: 'Gas',
  hydro: 'Hydro',
  wind: 'Wind',
  solar: 'Solar',
  nuclear: 'Nuclear',
  biomass: 'Biomass',
  other_re: 'Small hydro & other renewables',
  renewables: 'Wind, solar & other renewables',
};

const FUEL_COLOR_VARS: Record<string, string> = {
  thermal: '--earth-brown',
  lignite: '--earth-ochre',
  gas: '--blue-600',
  hydro: '--teal-700',
  wind: '--earth-teal',
  solar: '--amber-600',
  nuclear: '--earth-plum',
  biomass: '--earth-olive',
  other_re: '--teal-600',
  renewables: '--earth-teal',
};

/** Human, translated label for a fuel type (falls back to the raw slug). */
export function fuelLabel(fuel: string, i18n: I18nService): string {
  const key = FUEL_LABELS[fuel];
  return key ? i18n.t(key) : fuel;
}

/** Design-token CSS variable name (no `var()`) for a fuel type's colour. */
export function fuelColorVar(fuel: string): string {
  return FUEL_COLOR_VARS[fuel] ?? '--text-secondary';
}
