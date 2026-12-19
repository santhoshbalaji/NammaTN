import { Directive, booleanAttribute, input } from '@angular/core';
import { classes } from '@spartan-ng/helm/utils';
import { listVariants } from './hlm-tabs-list';
import { hlmTabsTriggerClasses } from './hlm-tabs-trigger';

/**
 * NammaTN addition — router-link tabs. brain's tabs are in-page tab panels
 * (`button[brnTabsTrigger]`, role=tab); a hub's tab bar navigates between
 * routes, so it stays a `<nav>` of real links (crawlable, middle-clickable,
 * `aria-current="page"`) wearing the helm tabs recipe.
 *
 *   <nav hlmTabsNav variant="line" [attr.aria-label]="…">
 *     <a hlmTabsLink routerLink="/government/departments" routerLinkActive
 *        #rla="routerLinkActive" [active]="rla.isActive" ariaCurrentWhenActive="page">…</a>
 *   </nav>
 */
@Directive({
  selector: 'nav[hlmTabsNav]',
  host: {
    'data-slot': 'tabs-nav',
    // The trigger recipe keys off a horizontal `group/tabs` ancestor.
    'data-orientation': 'horizontal',
    '[attr.data-variant]': 'variant()',
  },
})
export class HlmTabsNav {
  public readonly variant = input<'default' | 'line'>('line');
  constructor() {
    classes(() => ['group/tabs', listVariants({ variant: this.variant() }), 'h-auto max-w-full flex-wrap justify-start']);
  }
}

@Directive({
  selector: 'a[hlmTabsLink]',
  host: {
    'data-slot': 'tabs-trigger',
    '[attr.data-active]': 'active() ? "" : null',
  },
})
export class HlmTabsLink {
  /** Whether this link is the current route (bind `routerLinkActive.isActive`). */
  public readonly active = input(false, { transform: booleanAttribute });
  constructor() {
    classes(() => [...hlmTabsTriggerClasses, 'h-auto flex-none no-underline']);
  }
}
