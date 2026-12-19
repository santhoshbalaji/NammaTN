/**
 * Official Tamil Nadu Police citizen e-services and helplines.
 *
 * URLs are the confirmed-live SPA routes on the canonical portal
 * `www.police.tn.gov.in` (the older `eservices.tnpolice.gov.in/CCTNSNICSDC/*`
 * deep-links are stale/404). Surfaced as external links so a citizen can take the
 * official action — register an FIR/complaint, track status — alongside (not
 * instead of) tracking the issue on NammaTN.
 */

export const TN_POLICE_PORTAL = 'https://www.police.tn.gov.in';

export interface PoliceServiceLink {
  label: string;
  url: string;
  desc: string;
}

export const POLICE_ESERVICES: PoliceServiceLink[] = [
  {
    label: 'Register an online complaint',
    url: 'https://www.police.tn.gov.in/onlinecomplaint',
    desc: 'File a petition/complaint with TN Police online.',
  },
  {
    label: 'FIR status',
    url: 'https://www.police.tn.gov.in/firstatus',
    desc: 'Track a registered FIR by number.',
  },
  {
    label: 'CSR status',
    url: 'https://www.police.tn.gov.in/csrstatus',
    desc: 'Track a Community Service Register (non-cognizable) entry.',
  },
  {
    label: 'Lost document report',
    url: 'https://www.police.tn.gov.in/lostdocreport',
    desc: 'Report lost IDs/certificates and get an acknowledgment for duplicates.',
  },
  {
    label: 'Stolen vehicle status',
    url: 'https://www.police.tn.gov.in/vehicleverification',
    desc: 'Check stolen / recovered vehicle status.',
  },
  {
    label: 'Police verification',
    url: 'https://www.police.tn.gov.in/police-verification-request',
    desc: 'Tenant / employee / domestic-help / self verification.',
  },
];

export interface Helpline {
  number: string;
  label: string;
}

/** TN-wide police & safety helplines (call directly). */
export const POLICE_HELPLINES: Helpline[] = [
  { number: '112', label: 'Emergency (police · fire · ambulance)' },
  { number: '100', label: 'Police control room' },
  { number: '1091', label: 'Women Helpline' },
  { number: '181', label: 'Women Helpline (Abhayam)' },
  { number: '1098', label: 'Childline' },
  { number: '1930', label: 'Cyber & financial fraud' },
  { number: '1064', label: 'Anti-corruption (DVAC)' },
];

/** TN Police women & elderly safety app. */
export const KAVALAN_SOS = {
  label: 'Kavalan SOS app',
  android: 'https://play.google.com/store/apps/details?id=com.amtexsystems.kavalansos',
  desc: 'SOS sends your live location + video to the TN Police control room.',
};
