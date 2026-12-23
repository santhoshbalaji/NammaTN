import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import type { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import type { JobBoard } from './jobs.models';

@Injectable({ providedIn: 'root' })
export class JobsService {
  private readonly http = inject(HttpClient);

  board(): Observable<JobBoard> {
    return this.http.get<JobBoard>(`${environment.apiUrl}/jobs`);
  }
}
