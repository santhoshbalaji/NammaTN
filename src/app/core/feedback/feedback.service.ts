import { HttpClient, HttpParams } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import { Endpoints, apiPath } from '../api/generated/endpoints';
import {
  ProductFeedbackAdminItem,
  ProductFeedbackAdminPage,
  ProductFeedbackCreateRequest,
  ProductFeedbackItem,
  ProductFeedbackReceipt,
  ProductFeedbackSummary,
  ProductFeedbackUpdateRequest,
} from '../api/generated/models';
import { FeedbackAdminFilters } from './feedback.models';

@Injectable({ providedIn: 'root' })
export class FeedbackService {
  private readonly http = inject(HttpClient);
  private readonly base = environment.apiUrl;

  submit(payload: ProductFeedbackCreateRequest): Observable<ProductFeedbackReceipt> {
    return this.http.post<ProductFeedbackReceipt>(
      `${this.base}${Endpoints.createProductFeedback.path}`,
      payload,
    );
  }

  mine(): Observable<ProductFeedbackItem[]> {
    return this.http.get<ProductFeedbackItem[]>(
      `${this.base}${Endpoints.listMyProductFeedback.path}`,
    );
  }

  adminList(filters: FeedbackAdminFilters = {}): Observable<ProductFeedbackAdminPage> {
    let params = new HttpParams();
    if (filters.status) params = params.set('status', filters.status);
    if (filters.category) params = params.set('category', filters.category);
    if (filters.rating) params = params.set('rating', filters.rating);
    if (filters.identity) params = params.set('identity', filters.identity);
    if (filters.q?.trim()) params = params.set('q', filters.q.trim());
    params = params.set('limit', filters.limit ?? 40).set('offset', filters.offset ?? 0);
    return this.http.get<ProductFeedbackAdminPage>(
      `${this.base}${Endpoints.adminListProductFeedback.path}`,
      { params },
    );
  }

  adminSummary(): Observable<ProductFeedbackSummary> {
    return this.http.get<ProductFeedbackSummary>(
      `${this.base}${Endpoints.adminGetProductFeedbackSummary.path}`,
    );
  }

  adminUpdate(id: number, payload: ProductFeedbackUpdateRequest): Observable<ProductFeedbackAdminItem> {
    return this.http.patch<ProductFeedbackAdminItem>(
      `${this.base}${apiPath('adminUpdateProductFeedback', { id })}`,
      payload,
    );
  }
}
