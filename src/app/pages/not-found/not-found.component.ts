import { Component, ChangeDetectionStrategy, inject } from '@angular/core';
import { RouterLink } from '@angular/router';
import { LucideTriangleAlert } from '@lucide/angular';
import { HlmButton } from '@spartan-ng/helm/button';

import { I18nService } from '../../core/i18n/i18n.service';
import { EmptyStateComponent } from '../../ui/empty-state.component';

/**
 * Catch-all for unknown app routes. Replaces the old silent redirect to the
 * home page (which made every mistyped or stale link a soft-404 that Google
 * indexed as a copy of /welcome). nginx also answers unknown top-level paths
 * with HTTP 404 and this shell, so crawlers get a real status; the route's
 * `data.robots = 'noindex'` (applied by MetaService) covers paths only the
 * client can recognise as missing.
 */
@Component({
  selector: 'app-not-found',
  imports: [RouterLink, EmptyStateComponent, HlmButton, LucideTriangleAlert],
  template: `
    <main class="nf">
      <ui-empty-state title="Page not found" [titleLevel]="1" message="This page doesn’t exist or may have moved.">
        <svg lucideTriangleAlert aria-hidden="true"></svg>
        <div actions class="nf-actions">
          <a hlmBtn routerLink="/">{{ i18n.t('Go to NammaTN') }}</a>
          <a hlmBtn variant="outline" routerLink="/issues">{{ i18n.t('Citizen issues') }}</a>
        </div>
      </ui-empty-state>
    </main>
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
  styles: [`
    .nf { min-height: 100dvh; display: grid; place-items: center; padding: var(--ds-space-lg); background: var(--surface-page); }
    .nf-actions { display: flex; flex-wrap: wrap; justify-content: center; gap: var(--ds-space-xs); margin-top: var(--ds-space-sm); }
  `],
})
export class NotFoundComponent {
  readonly i18n = inject(I18nService);
}
