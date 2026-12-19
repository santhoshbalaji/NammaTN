/** One synced election winner posted to the backend to fill an MLA/MP name. */
export interface ElectionRecord {
  constituency: string;
  district?: string; // disambiguates same-named seats (e.g. the two "Tirupattur" ACs)
  name: string;
  party: string;
  source: string;
}

export interface ElectionSyncResult {
  synced: number;
  received: number;
}
