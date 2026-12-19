#!/usr/bin/env python3
"""Merge the second source review into the versioned public coverage report."""
from pathlib import Path
import argparse
import json,re,hashlib
parser=argparse.ArgumentParser(description=__doc__);parser.add_argument('cache',type=Path);args=parser.parse_args()
root=Path(__file__).resolve().parents[2];cache=args.cache
s=json.loads((root/'backend/internal/store/data/remaining-reference-2026-10-13.json').read_text())
p=root/'public/data/reference-refresh-2026-10-13.json';r=json.loads(p.read_text())
r['snapshotVersions']=['reference-2026-10-13-v1',s['version']]
r['appointmentPolicy']='Only current official confirmation may update appointments. Undated conflicting directories and news-only transfer reports are review leads, not confirmed postings.'
for c in r['sections']:
 if c['section']=='Departments / IAS portfolios / workforce':
  c['note']='40 secretariat entries and 38 collectors reviewed. Additional confirmed postings: three IAS utility executives, one IPS police chief from the official profile updated 12 October, and eight IFS roles named in the 8 October government event release. Corresponding police/forest department head cards linked. January 2026 civil lists verify identity/batch only. 304 IAS directory rows and 46 undated police/forest directory candidates retained in a separate audit, not applied as current postings.'
  c['confirmedAdditionalPostings']=12;c['identityReview']={'IASDirectoryRows':304,'IPSAsOf20260101':260,'IFSAsOf20260101':116}
 if c['section']=='Tamil Nadu geography / MPs':
  c['section']='Parliamentary representatives / MPs';c['status']='refreshed';c['records']=39;c['note']='All 39 Tamil Nadu sitting Lok Sabha MPs matched to the current Digital Sansad member feed. Names, party abbreviations and individual official biography links updated. Namakkal uses the official DMK affiliation. Rajya Sabha is not currently a separate directory in this app.'
 if c['section']=='Heritage':
  c['status']='partial';c['catalogueRecords']=93;c['siteReferencesChecked']=44;c['visitingSchedulesConfirmed']=4;c['note']='44 site-specific official references reviewed. Gingee updated to its 2025 UNESCO inscription; Pamban records the 6 April 2025 inauguration; unsupported Thanjavur engineering claims removed. Keeladi closes Tuesdays, not Fridays. Published schedules retained for Keeladi, Padmanabhapuram, Fort Museum and Vainu Bappu Observatory. Unsupported visit strips for other sites removed; pending review is visible. Historical descriptions remain curated; source retrieval does not confirm every narrative claim or day-of-visit access.'
# Geography is separate from now-refreshed MPs.
if not any(c['section']=='Tamil Nadu geography / demographic profiles' for c in r['sections']):
 r['sections'].insert(14,dict(section='Tamil Nadu geography / demographic profiles',status='checked_existing_provenance',note='Existing boundary and Census-based profiles retain their original provenance. No new Census results, boundary changes or population estimates established by this review.'))
r['unresolved'][0]['reason']='Official IAS RR/SCS directories retrieved (304 rows), but they include competing and stale postings. The consolidated currentpostings endpoint remained incomplete and the accessible transfer archive stopped in June. The full current IAS roster is not verified.'
r['unresolved']=[u for u in r['unresolved'] if u['subject']!='Undated police / forest directories']
r['unresolved'].append(dict(subject='Undated police / forest directories',reason='46 identity-matched directory candidates retained only in the audit. Conflicts include H. M. Jayaram, G. Karthikeyan and D. Sujatha; undated HOD listings cannot supersede newer evidence. No complete October IPS/IFS posting roster or transfer-order set was found.'))
r['officerAudit']='/data/officer-source-review-2026-10-13.json'
urls={x['url']:x for x in r['sources']}
for x in s['sources']:urls[x['url']]=x
review=(root/'backend/internal/heritagedata/review.go').read_text();heritage_urls=set(re.findall(r'"(https://[^\"]+)"',review))
for f in cache.glob('fetch*.log'):
 for l in f.read_text().splitlines():
  x=json.loads(l)
  if x.get('sha256') and (x['url'] in heritage_urls or x['key']=='keeladi-js'):
   raw=(cache/(x['key']+'.raw')).read_bytes();assert hashlib.sha256(raw).hexdigest()==x['sha256']
   urls[x['url']]=dict(url=x['url'],retrievedOn='2026-10-13',sha256=x['sha256'])
r['sources']=list(urls.values())
r['browserReviewedSources']=[dict(url=u,reviewedOn='2026-10-13',method='Official UNESCO page reviewed with web reader; no local response hash recorded.') for u in ['https://whc.unesco.org/en/list/1739/','https://whc.unesco.org/en/list/250/']]
p.write_text(json.dumps(r,ensure_ascii=False,indent=2)+'\n')
a=dict(reviewedOn='2026-10-13',policy=r['appointmentPolicy'],confirmedPostings=s['officers'],civilListCoverage=s['civilListCoverage'],civilIdentities=s['civilIdentities'],iasDirectoryAudit=s['iasDirectoryAudit'],undatedPostingAudit=s['directoryPostingAudit'],auditWarning='Audit rows are source claims awaiting resolution. They were not applied as current appointments. Civil-list identities describe January 2026 and do not establish current active-service status.',sources=s['sources'])
(root/'public/data/officer-source-review-2026-10-13.json').write_text(json.dumps(a,ensure_ascii=False,indent=2)+'\n')
print('coverage',len(r['sections']),'source receipts',len(r['sources']),'confirmed postings',len(s['officers']))
