import { isPlatformBrowser } from '@angular/common';
import { HttpClient } from '@angular/common/http';
import { Injectable, PLATFORM_ID, computed, inject, signal } from '@angular/core';
import type { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import type { BenefitBook } from './benefits.models';
import type { Answers } from './benefit-match';

const KEY = 'tn_benefit_answers';

/**
 * The schemes, and one person's answers. Income, community and disability are
 * private: the answers never leave the browser, are not in any address, and
 * are forgotten when the tab is closed.
 */
@Injectable({ providedIn: 'root' })
export class BenefitsService {
  private readonly http = inject(HttpClient);
  private readonly isBrowser = isPlatformBrowser(inject(PLATFORM_ID));
  private readonly given = signal<Answers>(this.read());

  readonly answers = this.given.asReadonly();
  readonly answered = computed(() => Object.keys(this.given()).length > 0);

  book(): Observable<BenefitBook> {
    return this.http.get<BenefitBook>(`${environment.apiUrl}/benefits`);
  }

  set(answers: Answers): void {
    this.given.set(answers);
    if (!this.isBrowser) return;
    try {
      if (this.answered()) sessionStorage.setItem(KEY, JSON.stringify(answers));
      else sessionStorage.removeItem(KEY);
    } catch {
      // Storage is off: the answers live as long as the page.
    }
  }

  private read(): Answers {
    if (!this.isBrowser) return {};
    try {
      const v: unknown = JSON.parse(sessionStorage.getItem(KEY) ?? '{}');
      if (!v || typeof v !== 'object') return {};
      return Object.fromEntries(Object.entries(v).filter((e): e is [string, string[]] => Array.isArray(e[1]) && e[1].every((x) => typeof x === 'string')));
    } catch {
      return {};
    }
  }
}
