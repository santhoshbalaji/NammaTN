import { provideHttpClient, withXhr } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';

import { environment } from '../../../environments/environment';
import { ElectionsService } from './elections.service';

describe('ElectionsService', () => {
  let service: ElectionsService;
  let httpMock: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [ElectionsService, provideHttpClient(withXhr()), provideHttpClientTesting()],
    });
    service = TestBed.inject(ElectionsService);
    httpMock = TestBed.inject(HttpTestingController);
  });

  afterEach(() => httpMock.verify());

  it('syncs the maintained 17th Assembly member roster', () => {
    let result: { received: number; synced: number } | undefined;
    service.syncMlasFromWikipedia().subscribe((value) => (result = value));

    const wiki = httpMock.expectOne((request) =>
      request.url.includes('page=17th%20Tamil%20Nadu%20Assembly')
    );
    expect(wiki.request.method).toBe('GET');
    wiki.flush({
      parse: {
        text: {
          '*': `
            <table class="wikitable">
              <tr><th>District</th><th>Constituency</th><th>Name</th><th>Party</th></tr>
              <tr><td>Tiruvallur</td><td>Gummidipoondi</td><td>S. Vijayakumar</td><td>TVK</td></tr>
              <tr><td>Chengalpattu</td><td>Madurantakam</td><td>Vacant</td><td>DMK</td></tr>
            </table>
          `,
        },
      },
    });

    const sync = httpMock.expectOne(`${environment.apiUrl}/elections/sync-mlas`);
    expect(sync.request.method).toBe('POST');
    expect(sync.request.body).toEqual([
      {
        constituency: 'Gummidipoondi',
        district: 'Tiruvallur',
        name: 'S. Vijayakumar',
        party: 'TVK',
        source: 'https://en.wikipedia.org/wiki/17th_Tamil_Nadu_Assembly',
      },
      {
        constituency: 'Madurantakam',
        district: 'Chengalpattu',
        name: 'Vacant',
        party: '',
        source: 'https://en.wikipedia.org/wiki/17th_Tamil_Nadu_Assembly',
      },
    ]);
    sync.flush({ received: 2, synced: 2 });

    expect(result).toEqual({ received: 2, synced: 2 });
  });
});
