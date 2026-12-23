import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import type { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import type { ExamBook } from './exams.models';

/** The recruitment exams with their rules and next dates. The answers live in `BenefitsService`, in the browser only. */
@Injectable({ providedIn: 'root' })
export class ExamsService {
  private readonly http = inject(HttpClient);

  book(): Observable<ExamBook> {
    return this.http.get<ExamBook>(`${environment.apiUrl}/exams`);
  }
}
