import { isPlatformBrowser } from '@angular/common';
import { ChangeDetectionStrategy, Component, PLATFORM_ID, inject, input, signal } from '@angular/core';
import { Router } from '@angular/router';
import { LucideLocateFixed } from '@lucide/angular';
import { HlmButton } from '@spartan-ng/helm/button';
import { WardService } from '../../core/wards/ward.service';
import { ToastService } from '../../ui/toast.service';
import { hitParams } from './ward-text';
import { injectWardI18n } from './wards.i18n';

/** "Use my location": opens the page of the town or village the reader is in, with the ward picked when its outline is known. */
@Component({
  selector: 'app-ward-locate',
  imports: [HlmButton, LucideLocateFixed],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <button hlmBtn [variant]="variant()" type="button" [disabled]="busy()" (click)="locate()">
      <svg lucideLocateFixed class="h-4 w-4" aria-hidden="true"></svg>{{ i18n.t(busy() ? 'Finding you…' : 'Use my location') }}
    </button>
  `,
})
export class WardLocateComponent {
  private readonly wards = inject(WardService);
  private readonly router = inject(Router);
  private readonly toast = inject(ToastService);
  private readonly isBrowser = isPlatformBrowser(inject(PLATFORM_ID));
  readonly i18n = injectWardI18n();
  readonly variant = input<'default' | 'outline'>('default');
  readonly busy = signal(false);

  locate(): void {
    if (!this.isBrowser || !navigator.geolocation) {
      this.toast.error(this.i18n.t('Location is not available on this device.'));
      return;
    }
    this.busy.set(true);
    const fail = (text: string) => { this.busy.set(false); this.toast.error(this.i18n.t(text)); };
    navigator.geolocation.getCurrentPosition(
      (p) => this.wards.locate(p.coords.latitude, p.coords.longitude).subscribe({
        next: (hit) => {
          if (!hit) { fail('No town or village panchayat of Tamil Nadu covers this spot. Search by name instead.'); return; }
          this.busy.set(false);
          void this.router.navigate(['/my-ward', hit.slug], { queryParams: { ...(hitParams(hit) ?? { here: 1 }) } });
        },
        error: () => fail('Something went wrong. Please try again.'),
      }),
      () => fail('Could not get your location. Search by name instead.'),
      { timeout: 10000, maximumAge: 60000, enableHighAccuracy: true },
    );
  }
}
