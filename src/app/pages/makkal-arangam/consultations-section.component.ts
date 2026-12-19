import { ChangeDetectionStrategy, Component, OnInit, computed, inject, signal } from '@angular/core';
import { LucideThumbsDown, LucideThumbsUp } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { AuthService } from '../../core/auth/auth.service';
import { Consultation, ParticipationService } from '../../core/participation/participation.service';
import { ListCardComponent } from '../../ui/list-card.component';
import { pageSlice, urlListState } from '../../ui/list-query';
import { PagerComponent } from '../../ui/pager.component';
import { ToastService } from '../../ui/toast.service';
import { injectPetitionsI18n } from './petitions.i18n';

const SIZES = [10, 25] as const;

/**
 * Open policy consultations, as a `dp-section` of the Makkal Arangam page. It
 * renders nothing until there is at least one. Paged on `?cpage=&csize=`.
 */
@Component({
  selector: 'app-consultations-section',
  imports: [HlmBadge, HlmButton, ListCardComponent, PagerComponent, LucideThumbsUp, LucideThumbsDown],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    @if (items().length) {
      <section class="dp-section" aria-labelledby="cs-head">
        <h2 class="dp-section-title" id="cs-head">{{ i18n.t('Open consultations') }}</h2>
        <p class="dp-section-note">{{ i18n.t('Weigh in on open consultations with support or oppose.') }}</p>
        <ul class="dp-grid" data-grid="people">
          @for (c of view().items; track c.id) {
            <li>
              <ui-list-card [title]="c.title" [level]="3" [description]="c.body || ''">
                <ng-container badges>
                  <span hlmBadge [variant]="c.closed ? 'secondary' : 'resolved'">{{ c.closed ? i18n.t('Closed') : i18n.t('Open') }}</span>
                </ng-container>
                <ng-container stats>
                  <span><strong>{{ c.support }}</strong> {{ i18n.t('support') }}</span>
                  <span><strong>{{ c.oppose }}</strong> {{ i18n.t('oppose') }}</span>
                  <span><strong>{{ c.responses }}</strong> {{ i18n.t('responses') }}</span>
                </ng-container>
                @if (!c.closed && auth.isAuthenticated()) {
                  <div class="cs-act">
                    <button hlmBtn variant="outline" size="sm" type="button" (click)="respond(c, 'support')">
                      <svg lucideThumbsUp class="h-3.5 w-3.5" aria-hidden="true"></svg>{{ i18n.t('Support') }}
                    </button>
                    <button hlmBtn variant="outline" size="sm" type="button" (click)="respond(c, 'oppose')">
                      <svg lucideThumbsDown class="h-3.5 w-3.5" aria-hidden="true"></svg>{{ i18n.t('Oppose') }}
                    </button>
                  </div>
                }
              </ui-list-card>
            </li>
          }
        </ul>
        @if (view().pageCount > 1 || list.pageSize() !== sizes[0]) {
          <ui-pager class="dp-pager" [page]="view().page" [hasMore]="view().page < view().pageCount" [lastPage]="view().pageCount"
            [pageSize]="list.pageSize()" [pageSizes]="sizes" [sizeLabel]="i18n.t('Consultations per page')"
            (first)="list.go(1)" (prev)="list.go(view().page - 1)" (next)="list.go(view().page + 1)"
            (last)="list.go(view().pageCount)" (pageSizeChange)="list.setPageSize($event)" />
        }
      </section>
    }
  `,
  styles: [`
    .cs-act { display: flex; flex-wrap: wrap; gap: var(--ds-space-xs); margin-top: var(--ds-space-sm); }
  `],
})
export class ConsultationsSectionComponent implements OnInit {
  protected readonly auth = inject(AuthService);
  protected readonly i18n = injectPetitionsI18n();
  private readonly api = inject(ParticipationService);
  private readonly toast = inject(ToastService);

  protected readonly sizes = SIZES;
  readonly items = signal<Consultation[]>([]);
  readonly list = urlListState({}, { pageSize: SIZES[0], pageSizes: SIZES, pageKey: 'cpage', sizeKey: 'csize' });
  readonly view = computed(() => pageSlice(this.items(), this.list.page(), this.list.pageSize()));

  ngOnInit(): void {
    this.api.listConsultations().subscribe({ next: (c) => this.items.set(c ?? []), error: () => {} });
  }

  respond(c: Consultation, stance: string): void {
    this.api.respondConsultation(c.id, { stance }).subscribe({
      next: (d) => this.items.update((list) => list.map((x) => (x.id === d.id ? d : x))),
      error: () => this.toast.error(this.i18n.t('Could not record your response.')),
    });
  }
}
