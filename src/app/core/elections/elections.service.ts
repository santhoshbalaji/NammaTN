import { Injectable, inject } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable, of, map, switchMap } from 'rxjs';
import { ElectionRecord, ElectionSyncResult } from './election.models';
import { environment } from '../../../environments/environment';

interface WikiApiResponse {
  parse?: { text?: { '*'?: string } };
}

/**
 * Pulls elected representatives from Wikipedia, parses the per-constituency roster
 * table client-side, and posts the holders to the backend, which matches them to
 * the seeded constituency structure by name. Mirrors GovernmentService's
 * "ministers from Wikipedia" sync.
 *
 * MLAs come from the current term-specific Assembly article's member table (the
 * live roster — it includes VACANT seats), whose
 * columns are: District · No. · Constituency · Name · Party · Alliance · Remarks.
 * That table groups rows by district using rowspans, so the parser reconstructs the
 * grid (expanding rowspans/colspans) instead of reading fixed cell indices.
 */
@Injectable({ providedIn: 'root' })
export class ElectionsService {
  private readonly http = inject(HttpClient);
  private readonly base = `${environment.apiUrl}/elections`;

  /** Current TN Legislative Assembly members (MLAs), including vacant seats. */
  syncMlasFromWikipedia(): Observable<ElectionSyncResult> {
    // The generic Assembly article no longer carries the member roster; its
    // section is currently empty. The term-specific page is the maintained
    // 234-seat source and keeps the sync from silently returning zero rows.
    return this.sync(
      '17th Tamil Nadu Assembly',
      'sync-mlas',
      'https://en.wikipedia.org/wiki/17th_Tamil_Nadu_Assembly'
    );
  }

  /** Latest Lok Sabha results in Tamil Nadu → MP names. */
  syncMpsFromWikipedia(): Observable<ElectionSyncResult> {
    return this.sync('2024 Indian general election in Tamil Nadu', 'sync-mps', 'Wikipedia: 2024 Indian general election in Tamil Nadu');
  }

  private sync(page: string, endpoint: string, source: string): Observable<ElectionSyncResult> {
    const url =
      'https://en.wikipedia.org/w/api.php' +
      `?action=parse&page=${encodeURIComponent(page)}&prop=text&format=json&origin=*`;
    return this.http.get<WikiApiResponse>(url).pipe(
      map((res) => this.parseResults(res.parse?.text?.['*'] ?? '', source)),
      switchMap((records) =>
        records.length === 0
          ? of({ synced: 0, received: 0 } as ElectionSyncResult)
          : this.http.post<ElectionSyncResult>(`${this.base}/${endpoint}`, records)
      )
    );
  }

  /**
   * Picks the largest wikitable that has a Constituency + a Name/Member/Winner column
   * and extracts {constituency, holder, party} per row. Vacant seats (holder text
   * "Vacant") are emitted with name "Vacant" and no party so the UI can flag them.
   */
  private parseResults(html: string, source: string): ElectionRecord[] {
    if (!html) return [];
    const doc = new DOMParser().parseFromString(html, 'text/html');
    const clean = (s: string | null | undefined): string =>
      (s ?? '').replace(/\[[^\]]*\]/g, '').replace(/\s+/g, ' ').trim();

    let best: ElectionRecord[] = [];
    // Priority 2: table has a dedicated winner/member/elected column (authoritative results).
    // Priority 1: table only has a generic "name" column (may be a candidates/detail table).
    // When priorities differ, the higher-priority table always wins regardless of row count.
    let bestPriority = 0;

    for (const table of Array.from(doc.querySelectorAll<HTMLTableElement>('table.wikitable'))) {
      const grid = this.tableToGrid(table, clean);
      if (grid.length < 2) continue;

      const headers = grid[0].map((h) => (h || '').toLowerCase());
      const idxC = headers.findIndex((h) => /constituenc|\bseat\b/.test(h));
      const idxN = headers.findIndex((h) => /winner|member|elected|\bmla\b|\bmp\b|representative|\bname\b/.test(h));
      // Wikipedia pairs each "Party"/"Alliance" header with an empty colour-swatch
      // column, so collect every party-labelled column and take the first non-empty value.
      const partyCols = headers.map((h, i) => (/party/.test(h) ? i : -1)).filter((i) => i >= 0);
      const idxD = headers.findIndex((h) => /district/.test(h));
      if (idxC === -1 || idxN === -1) continue;

      const priority = /winner|member|elected|\bmla\b|\bmp\b/.test(headers[idxN]) ? 2 : 1;

      // A seat that has been vacated lists two rows: the elected member, then a
      // "Vacant" row (with a resignation remark). The "Vacant" row reflects the
      // CURRENT status, so it overrides an earlier member row for the same seat.
      // Keyed by district+constituency so same-named seats in different districts
      // (e.g. the two "Tirupattur" ACs) are kept separate, not deduped together.
      const byCons = new Map<string, ElectionRecord>();
      for (let r = 1; r < grid.length; r++) {
        const row = grid[r];
        // Strip a trailing reservation tag like "(SC)"/"(ST)" from the constituency.
        const constituency = (row[idxC] || '').replace(/\s*\([^)]*\)\s*$/, '').trim();
        const holder = (row[idxN] || '').trim();
        if (!constituency || !holder || /^\d+$/.test(constituency) || /^\d+$/.test(holder)) continue;
        const district = idxD !== -1 ? (row[idxD] || '').trim() : '';
        const key = (district + '|' + constituency).toLowerCase();
        const vacant = /^vacant/i.test(holder);
        if (byCons.has(key) && !vacant) continue; // keep first member row; let a vacant row win
        const party = vacant ? '' : (partyCols.map((i) => (row[i] || '').trim()).find((v) => v) || '');
        byCons.set(key, { constituency, district, name: vacant ? 'Vacant' : holder, party, source });
      }
      const recs = [...byCons.values()];
      // Prefer a table with a dedicated winner/member/elected column over a generic "name"
      // column; break ties by row count. This prevents a large candidates/detail table
      // (274+ rows, priority 1) from beating the authoritative results table (priority 2).
      if (priority > bestPriority || (priority === bestPriority && recs.length > best.length)) {
        best = recs;
        bestPriority = priority;
      }
    }
    return best;
  }

  /**
   * Reconstructs a table into a dense string grid, expanding rowspan/colspan so every
   * logical (row, column) cell is filled — needed because the MLA roster rowspans the
   * District (and sometimes Party/Alliance) columns across consecutive rows.
   */
  private tableToGrid(table: HTMLTableElement, clean: (s: string | null | undefined) => string): string[][] {
    const grid: string[][] = [];
    const carry: Record<number, { text: string; rows: number }> = {};

    for (const tr of Array.from(table.rows)) {
      const cells = Array.from(tr.cells);
      const row: string[] = [];
      let ci = 0;
      let col = 0;
      while (ci < cells.length || (carry[col] && carry[col].rows > 0)) {
        if (carry[col] && carry[col].rows > 0) {
          row[col] = carry[col].text;
          carry[col].rows--;
          col++;
          continue;
        }
        const cell = cells[ci++];
        const text = clean(cell.textContent);
        const rs = parseInt(cell.getAttribute('rowspan') || '1', 10) || 1;
        const cs = parseInt(cell.getAttribute('colspan') || '1', 10) || 1;
        for (let k = 0; k < cs; k++) {
          row[col] = text;
          if (rs > 1) carry[col] = { text, rows: rs - 1 };
          col++;
        }
      }
      grid.push(row);
    }
    return grid;
  }
}
