import { Component, OnInit, PLATFORM_ID, inject, ChangeDetectionStrategy, computed } from '@angular/core';
import { isPlatformBrowser } from '@angular/common';
import { RouterOutlet } from '@angular/router';
import { VisitorsService } from './core/visitors/visitors.service';
import { TenantService } from './core/tenant/tenant.service';
import { WelcomeChooserComponent } from './shared/onboarding/welcome-chooser.component';
import { FeedbackOutletComponent } from './ui/feedback-outlet.component';
import { ConfirmService } from './ui/confirm.service';

@Component({
  selector: 'app-root',
  imports: [RouterOutlet, WelcomeChooserComponent, FeedbackOutletComponent],
  // The first-run chooser sits above the router outlet so it greets a brand-new
  // visitor once (anonymous or signed-in) before they dive into the app. It is
  // suppressed on a constituency portal host — that white-label front door has
  // its own focused chrome, and the statewide "Report / Understand TN" chooser
  // is off-brand there.
  // The route-announcer is a visually-hidden polite live region the TitleStrategy
  // writes the page name into on every SPA navigation (screen-reader a11y).
  changeDetection: ChangeDetectionStrategy.Eager,
  template:
    // The chooser is deferred too (helm dialog + buttons stay out of the initial
    // bundle); it is client-only anyway — it needs localStorage.
    '<router-outlet />@if (!isPortalHost()) { @defer (on idle) { <app-welcome-chooser /> } }' +
    '<div id="route-announcer" class="sr-only" aria-live="polite" aria-atomic="true"></div>' +
    // Global toasts + confirm dialogs (ToastService / ConfirmService). Deferred:
    // never rendered during SSR/prerender, loaded once the browser is idle — or
    // immediately if a confirm is requested before that.
    '@defer (on idle; when hasConfirm()) { <ui-feedback-outlet /> }',
})
export class App implements OnInit {
  private readonly visitors = inject(VisitorsService);
  private readonly isBrowser = isPlatformBrowser(inject(PLATFORM_ID));
  protected readonly isPortalHost = inject(TenantService).isPortalHost;
  private readonly confirm = inject(ConfirmService);
  protected readonly hasConfirm = computed(() => this.confirm.current() !== null);

  ngOnInit(): void {
    // Privacy-preserving visit count: records once per browser session (no
    // cookie, no personal data) and loads the public tally for display. Skipped
    // under SSR/prerender — there is no session there to count.
    if (!this.isBrowser) return;
    this.visitors.init();
    // Views of public pages, as totals. An MLA's portal site has its own few
    // pages under the same addresses, so it is left out.
    if (!this.isPortalHost()) this.visitors.countPages();
  }
}
