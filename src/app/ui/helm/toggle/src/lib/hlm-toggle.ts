import { Directive, input } from '@angular/core';
import { BrnToggle } from '@spartan-ng/brain/toggle';
import { classes } from '@spartan-ng/helm/utils';
import { cva, type VariantProps } from 'class-variance-authority';

// NammaTN re-skin (src/styles/rules.md §2): hover is NEUTRAL (--surface-hover);
// the pressed/on state is the crimson control-selected look (light-red fill +
// --brand border + --brand text, semibold). Radius from the ds scale; `chip`
// is the /issues category-chip (pill, card fill, hairline, 0.82rem/600).
export const toggleVariants = cva(
  "hover:text-foreground hover:bg-accent aria-pressed:bg-(--control-selected) aria-pressed:text-(--brand) aria-pressed:border-(--brand) data-[state=on]:bg-(--control-selected) data-[state=on]:text-(--brand) data-[state=on]:border-(--brand) focus-visible:border-ring focus-visible:ring-ring/50 data-[matches-spartan-invalid=true]:ring-destructive/20 dark:data-[matches-spartan-invalid=true]:ring-destructive/40 data-[matches-spartan-invalid=true]:border-destructive dark:data-[matches-spartan-invalid=true]:border-destructive/50 gap-1 rounded-ds-sm border border-transparent text-ds-label transition-[color,background-color,border-color,box-shadow] [&_ng-icon:not([class*='text-'])]:text-[length:--spacing(4)] group/toggle inline-flex items-center justify-center whitespace-nowrap outline-none focus-visible:ring-[3px] disabled:pointer-events-none disabled:opacity-50 [&_ng-icon]:pointer-events-none [&_ng-icon]:shrink-0",
  {
    variants: {
      variant: {
        default: 'bg-transparent text-(--text-secondary)',
        outline: 'border-(--border-default) bg-card text-(--text-secondary)',
        chip: 'rounded-ds-pill border-(--border-default) bg-card text-(--text-secondary)',
        // NammaTN: segmented control (the /issues List|Map switch, map layer
        // switches) — the "primary / active filter" treatment of rules.md §2:
        // selected = solid --brand-fill + inverse text, neutral hover otherwise.
        segment:
          'bg-card text-(--text-secondary) aria-pressed:bg-(--brand-fill) aria-pressed:text-(--text-inverse) aria-pressed:border-transparent data-[state=on]:bg-(--brand-fill) data-[state=on]:text-(--text-inverse) data-[state=on]:border-transparent data-[state=on]:hover:bg-(--brand-fill-hover) data-[state=on]:hover:text-(--text-inverse)',
      },
      size: {
        default: 'h-9 min-w-9 px-2.5',
        sm: 'h-8 min-w-8 px-2.5',
        lg: 'h-10 min-w-10 px-2.5',
        chip: 'h-auto min-h-8 px-3 py-1.5',
      },
    },
    defaultVariants: {
      variant: 'default',
      size: 'default',
    },
  },
);
export type ToggleVariants = VariantProps<typeof toggleVariants>;

@Directive({
  selector: 'button[hlmToggle]',
  exportAs: 'hlmToggle',
  hostDirectives: [
    {
      directive: BrnToggle,
      inputs: ['id', 'value', 'disabled', 'state', 'aria-label', 'type'],
      outputs: ['stateChange'],
    },
  ],
  host: {
    'data-slot': 'toggle',
  },
})
export class HlmToggle {
  public readonly variant = input<ToggleVariants['variant']>('default');
  public readonly size = input<ToggleVariants['size']>('default');
  constructor() {
    classes(() =>
      toggleVariants({
        variant: this.variant(),
        size: this.size(),
      }),
    );
  }
}
