/**
 * The electricity board's own ways to report a power cut, from its official
 * contact page (checked 1 January 2027; the same number is on tnpdcl.org's home
 * page and on the complaint site). One statewide number, like 112: if it ever
 * changes, change it here and in `seoMinnagam` (backend seo_police.go).
 */
export const MINNAGAM = '94987 94987';
export const POWER_LINKS = {
  contact: 'https://www.tnpdcl.org/en/tnpdcl/reach-us/contact-information/',
  plannedCuts: 'https://www.tnebltd.gov.in/outages/viewshutdown.xhtml',
  complaint: 'https://ccms.tangedco.org/tangedco-public/',
} as const;
