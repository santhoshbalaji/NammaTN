import { TestBed } from '@angular/core/testing';
import { provideHttpClient, withXhr } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest';

import { DataRightsService } from './data-rights.service';
import { environment } from '../../../environments/environment';

/**
 * DataRightsService under test: the erasure call hits `DELETE /me`, and the
 * data export fetches the endpoint with credentials and hands a named JSON Blob
 * to the browser as a download. `fetch`, `URL.createObjectURL`/`revokeObjectURL`
 * and the anchor click are stubbed so no real network or DOM download occurs.
 */
describe('DataRightsService', () => {
  let service: DataRightsService;
  let httpMock: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [DataRightsService, provideHttpClient(withXhr()), provideHttpClientTesting()],
    });
    service = TestBed.inject(DataRightsService);
    httpMock = TestBed.inject(HttpTestingController);
  });

  afterEach(() => {
    httpMock.verify();
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
  });

  it('deleteMyAccount() issues DELETE /me', () => {
    let done = false;
    service.deleteMyAccount().subscribe(() => (done = true));

    const req = httpMock.expectOne(`${environment.apiUrl}/me`);
    expect(req.request.method).toBe('DELETE');
    req.flush({ ok: true });

    expect(done).toBe(true);
  });

  it('downloadMyData() fetches the export with credentials and downloads a JSON file', async () => {
    const payload = { profile: { id: 'u1' }, reports: [] };
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      status: 200,
      json: () => Promise.resolve(payload),
    });
    vi.stubGlobal('fetch', fetchMock);

    const createUrl = vi.fn().mockReturnValue('blob:fake');
    const revokeUrl = vi.fn();
    vi.stubGlobal('URL', { createObjectURL: createUrl, revokeObjectURL: revokeUrl });

    const clickSpy = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {});

    await service.downloadMyData();

    // Called the authed export endpoint with the session cookie.
    expect(fetchMock).toHaveBeenCalledTimes(1);
    const [url, opts] = fetchMock.mock.calls[0];
    expect(url).toBe(`${environment.apiUrl}/me/data-export`);
    expect(opts.credentials).toBe('include');

    // Built a blob URL and clicked an anchor to save it.
    expect(createUrl).toHaveBeenCalledTimes(1);
    const blobArg = createUrl.mock.calls[0][0] as Blob;
    expect(blobArg.type).toBe('application/json');
    expect(clickSpy).toHaveBeenCalledTimes(1);
  });

  it('downloadMyData() throws when the export request fails', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue({ ok: false, status: 401, json: () => Promise.resolve({}) }),
    );
    await expect(service.downloadMyData()).rejects.toThrow();
  });
});
