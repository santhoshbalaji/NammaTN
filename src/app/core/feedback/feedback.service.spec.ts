import { provideHttpClient, withXhr } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { environment } from '../../../environments/environment';
import { FeedbackService } from './feedback.service';

describe('FeedbackService', () => {
  let service: FeedbackService;
  let httpMock: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [FeedbackService, provideHttpClient(withXhr()), provideHttpClientTesting()],
    });
    service = TestBed.inject(FeedbackService);
    httpMock = TestBed.inject(HttpTestingController);
  });

  afterEach(() => httpMock.verify());

  it('submits the private feedback contract', () => {
    const payload = {
      category: 'suggestion',
      rating: 5,
      message: 'Please add a compact map legend.',
      pagePath: '/issues',
      locale: 'en',
      idempotencyKey: '11111111-1111-4111-8111-111111111111',
    };
    service.submit(payload).subscribe();
    const req = httpMock.expectOne(`${environment.apiUrl}/feedback`);
    expect(req.request.method).toBe('POST');
    expect(req.request.body).toEqual(payload);
    req.flush({ id: 1, referenceCode: 'FB-123', status: 'new', createdAt: '', signedIn: false });
  });

  it('loads only the signed-in user feedback history', () => {
    service.mine().subscribe();
    const req = httpMock.expectOne(`${environment.apiUrl}/feedback/mine`);
    expect(req.request.method).toBe('GET');
    req.flush([]);
  });

  it('serializes admin queue filters', () => {
    service
      .adminList({ status: 'reviewing', category: 'bug', rating: 2, identity: 'signed_in', q: 'map', limit: 20, offset: 40 })
      .subscribe();
    const req = httpMock.expectOne((request) => request.url === `${environment.apiUrl}/admin/feedback`);
    expect(req.request.params.get('status')).toBe('reviewing');
    expect(req.request.params.get('category')).toBe('bug');
    expect(req.request.params.get('rating')).toBe('2');
    expect(req.request.params.get('identity')).toBe('signed_in');
    expect(req.request.params.get('q')).toBe('map');
    expect(req.request.params.get('limit')).toBe('20');
    expect(req.request.params.get('offset')).toBe('40');
    req.flush({ items: [], total: 0, limit: 20, offset: 40 });
  });

  it('patches one feedback record through the generated path helper', () => {
    service.adminUpdate(42, { status: 'resolved', adminResponse: 'Fixed.' }).subscribe();
    const req = httpMock.expectOne(`${environment.apiUrl}/admin/feedback/42`);
    expect(req.request.method).toBe('PATCH');
    expect(req.request.body).toEqual({ status: 'resolved', adminResponse: 'Fixed.' });
    req.flush({});
  });
});
