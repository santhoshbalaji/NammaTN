import { Component, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { NavigationEnd, Router } from '@angular/router';
import { LucideDynamicIcon, LucideMegaphone, LucideLandmark, LucideArrowRight } from '@lucide/angular';
import { HlmButton } from '@spartan-ng/helm/button';
import { DialogComponent } from '../../ui/dialog.component';
import { I18nService } from '../../core/i18n/i18n.service';
import { filter } from 'rxjs';

const ONBOARDED_KEY = 'nammatn-onboarded';

/**
 * First-run orientation. NammaTN does two very different jobs — acting on civic
 * issues, and understanding who governs — and a brand-new visitor can't tell
 * which the app is for. This one-time, dismissible chooser names both jobs in
 * five seconds and routes the visitor to the matching pillar, then never shows
 * again (a localStorage flag, the same cookieless approach as the language
 * preference). Rendered once at the app root; shown only on /welcome, never over
 * a deep page a visitor came to read.
 */
@Component({
  selector: 'app-welcome-chooser',
  imports: [LucideDynamicIcon, HlmButton, DialogComponent],
  // Deferred from the app root (app.ts), so ui-dialog / hlmBtn cost nothing on
  // first load; it reads the current URL on creation as well as on navigation.
  template: `
    <ui-dialog
      [open]="visible()"
      (closed)="dismiss()"
      [title]="i18n.t('What brings you here?')"
      [description]="i18n.t('Pick one — you can always do both later.')"
      [closeLabel]="i18n.t('Skip — just take me in')"
      size="lg"
    >
      <p class="wc-eyebrow">வணக்கம் · {{ i18n.t('Welcome to NammaTN') }}</p>
      <div class="wc-grid">
        <button hlmBtn variant="outline" type="button" class="wc-choice wc-choice--primary" (click)="choose('/report')" uiDialogAutofocus>
          <span class="wc-ic wc-ic--primary"><svg [lucideIcon]="icons.megaphone" class="h-5 w-5" aria-hidden="true"></svg></span>
          <span class="wc-choice-title">{{ i18n.t('Report or track a problem') }}</span>
          <span class="wc-choice-desc">{{ i18n.t('Potholes, water, power, garbage, bribery — raise it and follow it to a fix.') }}</span>
          <span class="wc-choice-cta wc-choice-cta--primary">{{ i18n.t('Start a report') }} <svg [lucideIcon]="icons.arrowRight" class="h-4 w-4" aria-hidden="true"></svg></span>
        </button>

        <button hlmBtn variant="outline" type="button" class="wc-choice" (click)="choose('/government')">
          <span class="wc-ic"><svg [lucideIcon]="icons.landmark" class="h-5 w-5" aria-hidden="true"></svg></span>
          <span class="wc-choice-title">{{ i18n.t('Understand my government & TN') }}</span>
          <span class="wc-choice-desc">{{ i18n.t('Departments, officers, your district and the offices that govern your area.') }}</span>
          <span class="wc-choice-cta">{{ i18n.t('Explore') }} <svg [lucideIcon]="icons.arrowRight" class="h-4 w-4" aria-hidden="true"></svg></span>
        </button>
      </div>
      <div uiDialogFooter>
        <button hlmBtn variant="ghost" size="sm" type="button" (click)="dismiss()">{{ i18n.t('Skip — just take me in') }}</button>
      </div>
    </ui-dialog>
  `,
  changeDetection: ChangeDetectionStrategy.Eager,
  styles: [`
    .wc-eyebrow {
      margin: 0 0 0.85rem; font-size: 0.78rem; font-weight: 600; color: var(--text-brand);
      font-family: var(--font-tamil);
    }
    .wc-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 0.85rem; }
    @media (max-width: 560px) { .wc-grid { grid-template-columns: 1fr; } }

    /* A choice card on the helm outline button: unlayered component CSS
       re-shapes the pill into a left-aligned, wrapping card. */
    .wc-choice {
      height: auto; flex-direction: column; align-items: flex-start; justify-content: flex-start; gap: 0.35rem;
      padding: 1.1rem; border-radius: var(--ds-radius-lg); white-space: normal; text-align: left;
    }
    .wc-choice--primary { border: 2px solid var(--brand); }

    .wc-ic {
      display: inline-grid; place-items: center; width: 2.5rem; height: 2.5rem;
      border-radius: 0.7rem; background: var(--surface-muted); color: var(--text-secondary); margin-bottom: 0.35rem;
    }
    .wc-ic--primary { background: var(--brand-soft); color: var(--brand); }
    .wc-choice-title { font-size: 0.98rem; font-weight: 700; color: var(--text-primary); }
    .wc-choice-desc { font-size: 0.82rem; font-weight: 400; color: var(--text-secondary); line-height: 1.5; }
    .wc-choice-cta { display: inline-flex; align-items: center; gap: 0.35rem; font-size: 0.86rem; font-weight: 700; color: var(--text-secondary); margin-top: 0.3rem; }
    .wc-choice-cta--primary { color: var(--text-brand); }
  `]
})
export class WelcomeChooserComponent {
  private readonly router = inject(Router);
  readonly i18n = inject(I18nService);
  readonly visible = signal(false);

  readonly icons = {
    megaphone: LucideMegaphone,
    landmark: LucideLandmark,
    arrowRight: LucideArrowRight,
  };

  constructor() {
    // Only on the public landing page. Visitors who arrive on a deep page (most
    // of them, from search) get the page they asked for — an interstitial over
    // search landing pages is what Google penalises on mobile. Staff portals were
    // already excluded; they never match /welcome.
    // Deferred: the first navigation has usually finished before this exists.
    this.update(this.router.url);
    this.router.events.pipe(filter((e) => e instanceof NavigationEnd)).subscribe((e) => {
      this.update((e as NavigationEnd).urlAfterRedirects ?? (e as NavigationEnd).url);
    });
  }

  private update(url: string): void {
    this.visible.set(url.split(/[?#]/)[0] === '/welcome' && !this.onboarded());
  }

  private onboarded(): boolean {
    try {
      return !!localStorage.getItem(ONBOARDED_KEY);
    } catch {
      return true; // private mode / storage disabled (or SSR): don't show it
    }
  }

  choose(path: string): void {
    this.dismiss();
    void this.router.navigateByUrl(path);
  }

  dismiss(): void {
    try {
      localStorage.setItem(ONBOARDED_KEY, '1');
    } catch {
      // ignore
    }
    this.visible.set(false);
  }
}
