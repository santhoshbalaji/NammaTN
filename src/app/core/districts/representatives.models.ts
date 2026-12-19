/** One Legislative Assembly constituency (with its current MLA, once synced). */
export interface AssemblyConstituency {
  /** DB id — the `acId` the issue board and report form filter by. */
  id?: number;
  number: number;
  name: string;
  nameLocal?: string;
  reservation: string; // GEN | SC | ST
  mlaName?: string;
  mlaParty?: string;
  mlaSource?: string;
  /** Party-published MLA headshot, served from the app origin (/mla-photos/{number}.jpg). */
  mlaPhotoUrl?: string;
}

/** One Lok Sabha (parliamentary) constituency (with its current MP, once synced). */
export interface ParliamentaryConstituency {
  number: number;
  name: string;
  reservation: string;
  mpName?: string;
  mpParty?: string;
  mpSource?: string;
}

/** A district's elected representatives. */
export interface DistrictRepresentatives {
  assembly: AssemblyConstituency[];
  parliamentary: ParliamentaryConstituency[];
}
