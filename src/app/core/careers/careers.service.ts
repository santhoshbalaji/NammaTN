import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import type { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import type { CareerBook } from './careers.models';

/** The posts that government bodies recruit, with who may apply. The answers live in `BenefitsService`, in the browser only. */
@Injectable({ providedIn: 'root' })
export class CareersService {
  private readonly http = inject(HttpClient);

  /** The words of the posts come in this language only, which halves what a phone downloads. */
  book(lang: 'en' | 'ta'): Observable<CareerBook> {
    return this.http.get<CareerBook>(`${environment.apiUrl}/careers`, { params: { lang } });
  }
}
