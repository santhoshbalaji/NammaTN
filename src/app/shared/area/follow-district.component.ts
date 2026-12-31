import { ChangeDetectionStrategy, Component, computed, inject, input, signal } from '@angular/core';
import { LucideBell, LucideBellRing, LucideCheck } from '@lucide/angular';
import { HlmButton } from '@spartan-ng/helm/button';
import { AreaService, MAX_FOLLOWS } from '../../core/areas/area.service';
import type { FollowedDistrict } from '../../core/areas/area.models';
import { VisitStatsService } from '../../core/visitors/visit-stats.service';
import { ConfirmService } from '../../ui/confirm.service';
import { ToastService } from '../../ui/toast.service';
import { injectAreaI18n } from './area.i18n';

/** A district by its English name; its page address is the name in lower case (the server checks it). */
export function districtRef(name: string): FollowedDistrict {
  return { slug: name.toLowerCase().replace(/[^a-z]+/g, '-'), name };
}

/**
 * "Follow {district}": puts the district on the reader's My Area page and
 * offers alerts on this phone. Works without an account.
 *
 *   <app-follow-district [district]="{ slug, name }" />
 */
@Component({
  selector: 'app-follow-district',
  imports: [HlmButton, LucideBell, LucideBellRing, LucideCheck],
  changeDetection: ChangeDetectionStrategy.OnPush,
  host: { class: 'inline-flex' },
  template: `
    <button hlmBtn class="h-auto min-h-9 max-md:min-h-11" [variant]="on() ? 'secondary' : variant()" [size]="size()" type="button" [disabled]="busy() || areas.turningOn()" [attr.aria-pressed]="on()" (click)="toggle()">
      @if (on()) {
        <!-- The bell only rings when alerts really are on. -->
        @if (areas.alerts() === 'on') { <svg lucideBellRing class="h-4 w-4" aria-hidden="true"></svg> } @else { <svg lucideCheck class="h-4 w-4" aria-hidden="true"></svg> }
        {{ i18n.tf('Following {name}', { name: name() }) }}
      } @else { <svg lucideBell class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.tf('Follow {name}', { name: name() }) }} }
    </button>
  `,
})
export class FollowDistrictComponent {
  protected readonly areas = inject(AreaService);
  private readonly confirm = inject(ConfirmService);
  private readonly toast = inject(ToastService);
  private readonly stats = inject(VisitStatsService);
  readonly i18n = injectAreaI18n();

  readonly district = input.required<FollowedDistrict>();
  readonly variant = input<'default' | 'outline'>('outline');
  readonly size = input<'default' | 'sm'>('sm');
  readonly busy = signal(false);
  readonly on = computed(() => this.areas.following().some((d) => d.slug === this.district().slug));
  readonly name = computed(() => this.i18n.t(this.district().name));

  async toggle(): Promise<void> {
    const d = this.district();
    if (!this.on() && this.areas.full()) {
      this.toast.error(this.i18n.tf('You can follow up to {n} districts. Remove one on the My Area page first.', { n: MAX_FOLLOWS }));
      return;
    }
    this.busy.set(true);
    try {
      if (this.on()) {
        await this.areas.unfollow(d.slug);
        this.toast.info(this.i18n.tf('You no longer follow {name}.', { name: this.name() }));
        return;
      }
      await this.areas.follow(d);
      this.stats.action('Follow a district', '/my-area'); // never which one
    } catch {
      this.toast.error(this.i18n.t('Something went wrong. Please try again.'));
      return;
    } finally {
      this.busy.set(false);
    }
    await this.offerAlerts();
  }

  private async offerAlerts(): Promise<void> {
    const followed = this.i18n.tf('{name} is now on your My Area page.', { name: this.name() });
    if (this.areas.alerts() !== 'off') {
      this.toast.success(followed);
      return;
    }
    const yes = await this.confirm.ask({
      title: this.i18n.tf('Get alerts for {name}?', { name: this.name() }),
      message: this.i18n.t('At most one a day, at about 6 in the evening, and only when something is new: a holiday tomorrow, a dam filling up, a government job, new officers or a new petition.'),
      confirmLabel: this.i18n.t('Turn on alerts'),
      cancelLabel: this.i18n.t('Not now'),
    });
    if (!yes) {
      this.toast.success(followed);
      return;
    }
    try {
      if (await this.areas.alertsOn()) {
        this.stats.action('Turn on alerts', '/my-area');
        this.toast.success(this.i18n.t('Alerts are on.'));
      } else this.toast.info(this.i18n.t('Alerts stay off. You can turn them on later on the My Area page.'));
    } catch {
      this.toast.error(this.i18n.t('Alerts could not be turned on. Please try again on the My Area page.'));
    }
  }
}
