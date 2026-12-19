import { Injectable, computed, effect, inject, signal } from '@angular/core';
import { forkJoin } from 'rxjs';
import { AuthService } from '../auth/auth.service';
import { ProfileService } from '../profile/profile.service';
import { DistrictsService } from '../districts/districts.service';

/** The signed-in citizen's saved area — the anchor every "blend" surface reads
 *  from (Home slivers, the place action bar, Explore badges). */
export interface CitizenPlace {
  districtId: number;
  districtName: string;
  /** Resolved from the districts list so we can deep-link to /districts/:slug
   *  and fetch representatives by slug. Empty if no match was found. */
  districtSlug: string;
  acId: number | null;
  acNumber: number | null;
  acName: string;
}

/**
 * Holds the citizen's place once, app-wide. Loaded lazily from the profile +
 * districts list the first time a surface needs it, cleared on sign-out. Keeping
 * it in one root service means Home, Explore and any future cross-link component
 * all read the same `place()` signal instead of each re-fetching the profile.
 */
@Injectable({ providedIn: 'root' })
export class PlaceContextService {
  private readonly auth = inject(AuthService);
  private readonly profile = inject(ProfileService);
  private readonly districts = inject(DistrictsService);

  readonly place = signal<CitizenPlace | null>(null);
  readonly loading = signal(false);
  readonly loaded = signal(false);

  /** True once a district is known — gates the location-aware UI. */
  readonly hasPlace = computed(() => this.place() !== null);

  constructor() {
    // Drop the cached place on sign-out so the next user starts clean and a
    // fresh sign-in re-loads from their own profile.
    effect(() => {
      if (!this.auth.isAuthenticated()) {
        this.place.set(null);
        this.loaded.set(false);
      }
    });
  }

  /** Load the citizen's saved area once. Safe to call from every surface's
   *  ngOnInit — it no-ops if already loaded, loading, or signed out. */
  ensureLoaded(): void {
    if (this.loaded() || this.loading() || !this.auth.isAuthenticated()) return;
    this.loading.set(true);
    forkJoin({ profile: this.profile.get(), districts: this.districts.list() }).subscribe({
      next: ({ profile, districts }) => {
        if (profile.districtId) {
          const match = districts.find((d) => d.id === profile.districtId);
          this.place.set({
            districtId: profile.districtId,
            districtName: profile.districtName,
            districtSlug: match?.slug ?? '',
            acId: profile.assemblyConstituencyId,
            acNumber: profile.acNumber || null,
            acName: profile.assemblyConstituencyName
          });
        } else {
          this.place.set(null);
        }
        this.loaded.set(true);
        this.loading.set(false);
      },
      error: () => {
        this.loaded.set(true);
        this.loading.set(false);
      }
    });
  }
}
