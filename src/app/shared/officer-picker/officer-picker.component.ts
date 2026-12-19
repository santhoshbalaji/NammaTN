import { Component, computed, effect, inject, input, linkedSignal, output, signal, ChangeDetectionStrategy } from '@angular/core';
import { LucideSearch, LucideCheckCircle, LucideCircleX } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { AsyncComponent } from '../../ui/async.component';
import { DialogComponent } from '../../ui/dialog.component';
import { FilterChipsComponent, type FilterChipOption } from '../../ui/filter-chips.component';
import { InputDirective } from '../../ui/input.directive';
import { PagerComponent } from '../../ui/pager.component';
import { AIS_SERVICES, AISOfficer, AISService } from '../../core/ais-officers/ais-officer.models';
import { I18nService } from '../../core/i18n/i18n.service';

type ServiceFilter = 'All' | AISService;

/**
 * Dialog (ui-dialog / helm) picker for choosing an AIS officer to map onto a post. Reused by the
 * Departments org tree and the Revenue Jurisdiction officials chain. Stateless
 * about persistence — emits the chosen officer / a clear request to the parent.
 */
@Component({
  selector: 'app-officer-picker',
  imports: [
    HlmBadge, HlmButton, AsyncComponent, DialogComponent, FilterChipsComponent, InputDirective, PagerComponent,
    LucideSearch, LucideCheckCircle, LucideCircleX,
  ],
  templateUrl: './officer-picker.component.html',
  changeDetection: ChangeDetectionStrategy.Eager,
  styleUrl: './officer-picker.component.css'
})
export class OfficerPickerComponent {
  readonly i18n = inject(I18nService);

  open = input(false);
  officers = input<AISOfficer[]>([]);
  targetLabel = input('');
  currentOfficerId = input<number | null>(null);
  /** Optional service the picker should default its filter to when opened. */
  defaultService = input<AISService | null>(null);

  picked = output<AISOfficer>();
  cleared = output<void>();
  closed = output<void>();

  query = signal('');
  serviceFilter = signal<ServiceFilter>('All');
  readonly serviceFilters: ServiceFilter[] = ['All', ...AIS_SERVICES];
  readonly serviceOptions = computed<FilterChipOption[]>(() =>
    this.serviceFilters.map((svc) => ({
      value: svc,
      label: this.i18n.t(svc),
      count: svc === 'All' ? this.officers().length : this.officers().filter((o) => o.service === svc).length,
    }))
  );
  /** Officer list page (30 per page) — back to 1 whenever the search/filter changes. */
  readonly page = linkedSignal(() => { this.filtered(); return 1; });
  readonly view = computed(() => {
    const all = this.filtered();
    const size = 30;
    const pageCount = Math.max(1, Math.ceil(all.length / size));
    const page = Math.min(Math.max(1, this.page()), pageCount);
    return { items: all.slice((page - 1) * size, page * size), page, pageCount };
  });

  constructor() {
    // Reset the search/filter each time the picker is (re)opened.
    effect(() => {
      if (this.open()) {
        this.query.set('');
        this.serviceFilter.set(this.defaultService() ?? 'All');
      }
    });
  }

  filtered = computed(() => {
    const q = this.query().trim().toLowerCase();
    const svc = this.serviceFilter();
    return this.officers().filter((o) => {
      const matchesSvc = svc === 'All' || o.service === svc;
      const matchesQuery =
        !q ||
        o.name.toLowerCase().includes(q) ||
        o.designation.toLowerCase().includes(q) ||
        o.currentPosting.toLowerCase().includes(q);
      return matchesSvc && matchesQuery;
    });
  });

  setQuery(value: string): void {
    this.query.set(value);
  }

  setServiceFilter(svc: ServiceFilter): void {
    this.serviceFilter.set(svc);
  }

  choose(o: AISOfficer): void {
    this.picked.emit(o);
  }

  clear(): void {
    this.cleared.emit();
  }

  close(): void {
    this.closed.emit();
  }

  initials(name: string): string {
    const parts = name.replace(/\b(Dr\.?|Thiru\.?)\b/gi, '').trim().split(/[\s.]+/).filter(Boolean);
    if (!parts.length) return '?';
    return (parts.length > 1 ? parts[0][0] + parts[parts.length - 1][0] : parts[0].slice(0, 2)).toUpperCase();
  }

  serviceClass(service: string): string {
    switch (service) {
      case 'IAS':
        return 'svc--ias';
      case 'IPS':
        return 'svc--ips';
      case 'IFS':
        return 'svc--ifs';
      default:
        return '';
    }
  }
}
