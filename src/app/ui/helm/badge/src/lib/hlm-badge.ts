import { Directive, input } from '@angular/core';
import { classes } from '@spartan-ng/helm/utils';
import { type VariantProps, cva } from 'class-variance-authority';

// NammaTN re-skin: the /issues badge — pill, 0.72rem/600 (text-ds-micro). Tone
// variants map the civic status tokens (status fill + border + ink); `brand` /
// `civic` are the small-accent exceptions rules.md §1 allows for badges.
const badgeVariants = cva(
  'hlm-badge group/badge',
  {
    variants: {
      variant: {
        default: 'bg-primary text-primary-foreground [a]:hover:bg-primary/80',
        secondary: 'bg-secondary text-secondary-foreground [a]:hover:bg-secondary/80',
        destructive:
          'bg-destructive/10 [a]:hover:bg-destructive/20 focus-visible:ring-destructive/20 dark:focus-visible:ring-destructive/40 text-destructive dark:bg-destructive/20',
        outline: 'border-border text-foreground [a]:hover:bg-muted [a]:hover:text-muted-foreground',
        ghost: 'hover:bg-muted hover:text-muted-foreground dark:hover:bg-muted/50',
        link: 'text-primary underline-offset-4 hover:underline',
        brand: 'bg-(--brand-soft) text-(--text-brand) border-(--border-brand)',
        civic: 'bg-(--civic-soft) text-(--text-civic) border-(--civic-tint)',
        reported: 'bg-(--status-reported-bg) text-(--status-reported-fg) border-(--status-reported-border)',
        verified: 'bg-(--status-verified-bg) text-(--status-verified-fg) border-(--status-verified-border)',
        pending: 'bg-(--status-pending-bg) text-(--status-pending-fg) border-(--status-pending-border)',
        resolved: 'bg-(--status-resolved-bg) text-(--status-resolved-fg) border-(--status-resolved-border)',
        disputed: 'bg-(--status-disputed-bg) text-(--status-disputed-fg) border-(--status-disputed-border)',
        critical: 'bg-(--status-critical-bg) text-(--status-critical-fg) border-(--status-critical-border)',
      },
    },
    defaultVariants: {
      variant: 'default',
    },
  },
);

export type BadgeVariants = VariantProps<typeof badgeVariants>;

@Directive({
  selector: '[hlmBadge],hlm-badge',
  exportAs: 'hlmBadge',
  host: {
    'data-slot': 'badge',
    '[attr.data-variant]': 'variant()',
  },
})
export class HlmBadge {
  public readonly variant = input<BadgeVariants['variant']>('default');

  constructor() {
    classes(() => badgeVariants({ variant: this.variant() }));
  }
}
