import type { LocalText } from '../../core/heritage/heritage.models';

export interface TripPhoto {
  alt: LocalText;
  author: string;
  license: string;
  /** Absent for a public domain picture. */
  licenseUrl?: string;
  /** Where the original picture is. */
  source: string;
}

/**
 * One free-licence photo per trip, from Wikimedia Commons, cropped by us:
 * `public/visit-photos/<slug>.webp` (640 × 336, cards) and `.jpg` (1200 × 630,
 * the trip page and link previews).
 */
export const TRIP_PHOTOS: Readonly<Record<string, TripPhoto>> = {
  'six-murugan-temples': {
    alt: { en: 'Tiruchendur Murugan temple by the sea', ta: 'கடற்கரையில் திருச்செந்தூர் முருகன் கோயில்' },
    author: 'Ssriram mt', license: 'CC BY-SA 4.0', licenseUrl: 'https://creativecommons.org/licenses/by-sa/4.0',
    source: 'https://commons.wikimedia.org/wiki/File:Thiruchendur11.jpg',
  },
  'navagraha-temples': {
    alt: { en: 'Gopuram of Suriyanar Koil', ta: 'சூரியனார் கோயில் கோபுரம்' },
    author: 'PJeganathan', license: 'CC BY-SA 4.0', licenseUrl: 'https://creativecommons.org/licenses/by-sa/4.0',
    source: 'https://commons.wikimedia.org/wiki/File:Suryanar_Koil_in_Tamil_Nadu_JEG6875.jpg',
  },
  'girivalam-tiruvannamalai': {
    alt: { en: 'The Annamalai hill at Tiruvannamalai, across a lake', ta: 'ஏரிக்கு அப்பால் திருவண்ணாமலை' },
    author: 'Balu 606902', license: 'CC BY-SA 4.0', licenseUrl: 'https://creativecommons.org/licenses/by-sa/4.0',
    source: 'https://commons.wikimedia.org/wiki/File:Tiruvannamalai_Hills.jpg',
  },
  'pancha-bhoota-temples': {
    alt: { en: 'Gopuram of the Nataraja temple, Chidambaram', ta: 'சிதம்பரம் நடராசர் கோயில் கோபுரம்' },
    author: 'Anonymous0006', license: 'CC0', licenseUrl: 'https://creativecommons.org/publicdomain/zero/1.0/deed.en',
    source: 'https://commons.wikimedia.org/wiki/File:Thillai_Nataraja_Temple_(Chidambaram_Nataraja_Temple).jpg',
  },
  'chennai-one-day': {
    alt: { en: 'A wooden catamaran on the beach at Chennai', ta: 'சென்னைக் கடற்கரையில் ஒரு கட்டுமரம்' },
    author: 'Vengatraman', license: 'Public domain',
    source: 'https://commons.wikimedia.org/wiki/File:Chennai_catamaran.jpg',
  },
  'kanchipuram-day-trip': {
    alt: { en: 'Kailasanathar temple, Kanchipuram', ta: 'காஞ்சிபுரம் கைலாசநாதர் கோயில்' },
    author: 'Bikash Das', license: 'CC BY 2.0', licenseUrl: 'https://creativecommons.org/licenses/by/2.0',
    source: 'https://commons.wikimedia.org/wiki/File:7th_century_Sri_Kailashnathar_Temple_Kanchipuram_Tamil_Nadu_India_01_(11).jpg',
  },
  'mamallapuram-day-trip': {
    alt: { en: 'Shore Temple, Mamallapuram', ta: 'மாமல்லபுரம் கடற்கரைக் கோயில்' },
    author: 'Syedashiqpasha', license: 'CC BY-SA 4.0', licenseUrl: 'https://creativecommons.org/licenses/by-sa/4.0',
    source: 'https://commons.wikimedia.org/wiki/File:Shore_Temple_Mahabalipuram_Tamilnadu_IMG_20191218_104514.jpg',
  },
  'chola-temples': {
    alt: { en: 'The Big Temple of Thanjavur at dusk', ta: 'மாலை நேரத்தில் தஞ்சைப் பெரிய கோயில்' },
    author: 'Rainer Halama, UnpetitproleX', license: 'CC BY-SA 4.0', licenseUrl: 'https://creativecommons.org/licenses/by-sa/4.0',
    source: 'https://commons.wikimedia.org/wiki/File:Brihadisvara_Temple_during_Maha_Shivaratri-WUS03611_(edit).jpg',
  },
  'madurai-two-days': {
    alt: { en: 'South gopuram of the Meenakshi temple, Madurai', ta: 'மதுரை மீனாட்சி கோயில் தெற்குக் கோபுரம்' },
    author: 'Madhuranthakan Jagadeesan', license: 'CC BY-SA 4.0', licenseUrl: 'https://creativecommons.org/licenses/by-sa/4.0',
    source: 'https://commons.wikimedia.org/wiki/File:S-TN-34_Meenakshi_Amman_Temple_South_Gopuram_enriched_with_delicate_Stucco_works.jpg',
  },
  'rameswaram-two-days': {
    alt: { en: 'The road and rail bridges at Pamban', ta: 'பாம்பன் சாலைப் பாலமும் இரயில் பாலமும்' },
    author: 'Rudolph.A.furtado', license: 'CC0', licenseUrl: 'https://creativecommons.org/publicdomain/zero/1.0/deed.en',
    source: 'https://commons.wikimedia.org/wiki/File:%27Pamban_road_%26_rail_bridge%27.JPG',
  },
  'kanyakumari-two-days': {
    alt: { en: 'Vivekananda Rock Memorial, Kanyakumari', ta: 'கன்னியாகுமரி விவேகானந்தர் பாறை நினைவிடம்' },
    author: 'N M Kowlagi', license: 'CC BY-SA 4.0', licenseUrl: 'https://creativecommons.org/licenses/by-sa/4.0',
    source: 'https://commons.wikimedia.org/wiki/File:DSC016480_Vivekanand_Rock,_Kanyakumari,_India.jpg',
  },
  'coromandel-shrines': {
    alt: { en: 'Basilica of Our Lady of Good Health, Velankanni', ta: 'வேளாங்கண்ணி ஆரோக்கிய அன்னை பேராலயம்' },
    author: 'Krrishnah, Rabanus Flavus', license: 'CC BY-SA 3.0', licenseUrl: 'https://creativecommons.org/licenses/by-sa/3.0',
    source: 'https://commons.wikimedia.org/wiki/File:Basilica_of_Velankanni.jpg',
  },
  'jain-heritage': {
    alt: { en: 'Jain carvings on the hill at Kazhugumalai', ta: 'கழுகுமலையில் சமணச் சிற்பங்கள்' },
    author: 'KARUPPASAMY26', license: 'CC BY-SA 4.0', licenseUrl: 'https://creativecommons.org/licenses/by-sa/4.0',
    source: 'https://commons.wikimedia.org/wiki/File:Jain%27s_Carving.jpg',
  },
};
