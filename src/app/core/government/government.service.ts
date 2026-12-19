import { Injectable, inject } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable, switchMap, map } from 'rxjs';
import { GovernmentOfficial } from './government.models';
import { environment } from '../../../environments/environment';

interface WikiApiResponse {
  parse: {
    text: { '*': string };
  };
}

@Injectable({ providedIn: 'root' })
export class GovernmentService {
  private readonly http = inject(HttpClient);
  private readonly base = `${environment.apiUrl}/government`;

  officials(): Observable<GovernmentOfficial[]> {
    return this.http.get<GovernmentOfficial[]>(`${this.base}/officials`);
  }

  getOfficial(id: number): Observable<GovernmentOfficial> {
    return this.http.get<GovernmentOfficial>(`${this.base}/officials/${id}`);
  }

  /**
   * Fetches the Council of Ministers section from Wikipedia,
   * parses the wikitable into structured records, and sends them
   * to the backend sync endpoint which replaces the DB contents.
   */
  syncFromWikipedia(): Observable<{ synced: number }> {
    // Source page requested by the product: the Tamil Nadu Council of Ministers article.
    const wikiUrl =
      'https://en.wikipedia.org/w/api.php' +
      '?action=parse&page=Tamil_Nadu_Council_of_Ministers&prop=text&format=json&origin=*';

    return this.http.get<WikiApiResponse>(wikiUrl).pipe(
      map(res => this.parseOfficialsFromHtml(res.parse.text['*'])),
      switchMap(officials => this.http.post<{ synced: number }>(`${this.base}/sync`, officials))
    );
  }

  /**
   * Parses the Council of Ministers wikitable. The columns are:
   * Sr.No · Name · Portrait · Constituency · Designation · Portfolio(s) · Party · Term.
   * Full-width rows like "Chief Minister" / "Cabinet ministers" switch the current position.
   * Parsing is index-tolerant: image-only and colour-only cells (no text) are dropped first.
   */
  private parseOfficialsFromHtml(html: string): Partial<GovernmentOfficial>[] {
    const doc = new DOMParser().parseFromString(html, 'text/html');
    const tables = Array.from(doc.querySelectorAll<HTMLTableElement>('table.wikitable'));
    const table =
      tables.find(t => /portfolio|constituency/i.test(t.textContent ?? '')) ?? tables[0];
    if (!table) return [];

    const clean = (s: string | null | undefined): string =>
      (s ?? '').replace(/\[[^\]]*\]/g, '').replace(/\s+/g, ' ').trim();

    const officials: Partial<GovernmentOfficial>[] = [];
    const seen = new Set<string>();
    let lastParty = '';
    let currentPosition = 'Cabinet Minister';
    const sortCounters: Record<string, number> = {
      'Chief Minister': 1,
      'Deputy Chief Minister': 2,
      'Cabinet Minister': 10,
      'Minister of State': 100,
    };

    for (const row of Array.from(table.querySelectorAll('tr'))) {
      const cells = Array.from(row.querySelectorAll<HTMLTableCellElement>('th, td'));
      if (cells.length === 0) continue;

      // Section header row (one wide cell labelling the group that follows).
      if (cells.length === 1) {
        const label = clean(cells[0].textContent).toLowerCase();
        if (/chief minister/.test(label) && !/deputy|cabinet/.test(label)) {
          currentPosition = 'Chief Minister';
        } else if (/deputy/.test(label)) {
          currentPosition = 'Deputy Chief Minister';
        } else if (/minister of state|\bstate\b/.test(label)) {
          currentPosition = 'Minister of State';
        } else if (/cabinet|minister/.test(label)) {
          currentPosition = 'Cabinet Minister';
        }
        continue;
      }

      // Keep only cells carrying text — drops the portrait image and party-colour cells.
      const textCells = cells.filter(c => clean(c.textContent).length > 0);
      if (textCells.length < 5) continue;

      // [0]=Sr.No [1]=Name [2]=Constituency [3]=Designation [4]=Portfolio(s) [5]=Party
      if (!/^\d+$/.test(clean(textCells[0].textContent))) continue;

      const name = clean(textCells[1].textContent);
      if (!name || seen.has(name)) continue;
      seen.add(name);

      const constituency = clean(textCells[2]?.textContent);
      const designation = clean(textCells[3]?.textContent);

      const portfolioCell = textCells[4];
      const liItems = portfolioCell ? Array.from(portfolioCell.querySelectorAll('li')) : [];
      const portfolios =
        liItems.length > 0
          ? liItems.map(li => clean(li.textContent)).filter(Boolean).join(', ')
          : clean(portfolioCell?.textContent);
      // Prefer the detailed portfolio list; fall back to the designation if empty.
      const ministry = portfolios || designation;

      // The party column uses a rowspan'd colour cell covering consecutive same-party
      // ministers, so inheriting rows lack the cell and the slot picks up the term/date.
      // Carry the last seen party forward; only a short alpha token starts a new group.
      let party = clean(textCells[5]?.textContent);
      if (party && !/\d/.test(party) && party.length <= 8) {
        lastParty = party;
      } else {
        party = lastParty;
      }

      const sortOrder = sortCounters[currentPosition] ?? 999;
      sortCounters[currentPosition] = sortOrder + 1;

      officials.push({ name, position: currentPosition, ministry, party, constituency, sortOrder });
    }

    return officials;
  }
}
