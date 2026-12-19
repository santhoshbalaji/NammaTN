import { Component, computed, inject, ChangeDetectionStrategy } from '@angular/core';
import { ActivatedRoute } from '@angular/router';
import { toSignal } from '@angular/core/rxjs-interop';
import { map } from 'rxjs';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { IssuesMapComponent } from '../issues/issues-map.component';
import { AssemblyDirectoryComponent } from '../public-dashboards/assembly-directory.component';
import { I18nService } from '../../core/i18n/i18n.service';

/**
 * Chrome-less embeddable widget for press / NGOs to iframe into their own pages.
 * `/embed/map` shows the live issues map; `/embed/accountability` the promise
 * scorecard. It renders WITHOUT the app shell (no sidebar/header) and carries a
 * small attribution back to NammaTN (a helm outline badge link). Framing is
 * allowed only for `/embed/*` by the nginx `location /embed` block (the rest of
 * the app stays frame-denied).
 */
@Component({
  selector: 'app-embed',
  imports: [IssuesMapComponent, AssemblyDirectoryComponent, HlmBadge],
  template: `
    <div class="embed-root">
      @switch (kind()) {
        @case ('accountability') {
          <div class="embed-scroll"><app-assembly-directory /></div>
        }
        @default {
          <!-- The /issues board look: bare TN outline + live open-issue heatmap. -->
          <app-issues-map [fluid]="true" [bare]="true" shade="open" />
        }
      }
      <a hlmBadge variant="outline" class="embed-credit" href="https://nammatn.in" target="_blank" rel="noopener">
        {{ i18n.t('Powered by') }} <strong>NammaTN</strong>
      </a>
    </div>
  `,
  changeDetection: ChangeDetectionStrategy.OnPush,
  styles: [`
    :host { display: block; }
    .embed-root { position: relative; width: 100%; height: 100vh; background: var(--surface-page); }
    .embed-scroll { width: 100%; height: 100%; overflow: auto; padding: var(--ds-space-md); }
    .embed-credit {
      /* Top-centre: the map frame owns the corners (count, Layers, legend, zoom). */
      position: absolute; top: var(--ds-space-sm); left: 50%; transform: translateX(-50%); z-index: 1000;
      background: var(--surface-card); color: var(--text-secondary); box-shadow: var(--ds-shadow-xs); text-decoration: none;
    }
    .embed-credit strong { color: var(--text-brand); }
  `],
})
export class EmbedComponent {
  private readonly route = inject(ActivatedRoute);
  readonly i18n = inject(I18nService);
  private readonly kindParam = toSignal(
    this.route.paramMap.pipe(map((p) => p.get('kind') ?? 'map')),
    { initialValue: 'map' },
  );
  readonly kind = computed(() => this.kindParam());
}
