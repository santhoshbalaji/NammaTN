/** Normalize district names for matching GeoJSON boundaries to API records. */
export function normalizeDistrictKey(name: string): string {
  const key = name
    .toUpperCase()
    .replace(/[^A-Z\s]/g, ' ')
    .replace(/\s+/g, ' ')
    .trim();

  switch (key) {
    case 'KANCHEEPURAM':
    case 'KANCHIPURAM':
      return 'KANCHIPURAM';
    case 'KANYAKUMARI':
    case 'KANNIYAKUMARI':
      return 'KANNIYAKUMARI';
    case 'NILGIRIS':
    case 'THE NILGIRIS':
      return 'THE NILGIRIS';
    case 'THOOTHUKKUDI':
    case 'TUTICORIN':
      return 'TUTICORIN';
    case 'VILUPPURAM':
    case 'VILLUPURAM':
      return 'VILLUPURAM';
    default:
      return key;
  }
}
