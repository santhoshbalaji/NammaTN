#!/usr/bin/env python3
"""Build the second reviewed snapshot from cached official public responses.

Civil lists establish service identity/batch only; January postings are never
promoted to October postings. Undated directories remain explicitly labelled.
No personal addresses, dates of birth or private contact details are retained.
"""
import argparse, collections, hashlib, html, json, re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
DAY = '2026-10-13'

def text(s):
    return ' '.join(html.unescape(re.sub('<[^>]+>', ' ', s)).split())

def clean(s):
    s = re.sub(r'\bI\.?[APF]\.?S\.?\b', '', s, flags=re.I)
    s = re.sub(r'\b(?:Thiru|Tmt|Dr|Shri|Selvi)\.?\s*', '', s, flags=re.I)
    return s.strip(' ,.')

def key(s):
    t = re.findall('[a-z]+', clean(s).lower())
    return ' '.join(sorted(x for x in t if len(x) == 1)) + '|' + ' '.join(x for x in t if len(x) > 1)

def build(cache):
    receipts = {}
    for f in sorted(cache.glob('fetch*.log')):
        for line in f.read_text().splitlines():
            r = json.loads(line)
            if 'sha256' in r and 'error' not in r:
                receipts[r['key']] = r
    sources = []
    def read(name, binary=False):
        raw = (cache / (name + '.raw')).read_bytes()
        r = receipts[name]
        assert hashlib.sha256(raw).hexdigest() == r['sha256']
        sources.append(dict(url=r['url'], retrievedOn=DAY, sha256=r['sha256']))
        return raw if binary else raw.decode('utf-8')
    parliament = json.loads(read('sansad-members'))
    assert parliament['metaDatasDto']['totalElements'] == len(parliament['membersDtoList'])
    names = re.findall(r'\{Number: (\d+), Name: "([^"]+)"', (ROOT / 'backend/internal/constituencydata/data.go').read_text())
    pcs = {n: int(i) for i, n in names}
    aliases = {'Viluppuram': 'Villupuram', 'Thoothukkudi': 'Thoothukudi'}
    mps = []
    for m in parliament['membersDtoList']:
        if m['stateName'] != 'Tamil Nadu': continue
        assert m['status'].lower() == 'sitting' and m['lastLoksabha'] == 18
        mps.append(dict(pcNumber=pcs[aliases.get(m['constName'],m['constName'])], constituency=m['constName'], name=m['mpFirstLastName'], party=m['partySname'], sourceURL=f"https://sansad.in/ls/members/biographyM/{m['mpsno']}?from=members"))
    assert len(mps) == len({m['pcNumber'] for m in mps}) == 39
    officers = {}
    # The civil-list extracts retain only professional identity fields.
    civil = {}
    identities = json.loads((Path(__file__).parent/'reviewed-inputs/civil-identities-2026.json').read_text())
    for service, filename in [('IPS','ips'),('IFS','ifs')]:
        rows = identities[service]
        groups = collections.defaultdict(list)
        for r in rows: groups[key(r['name'])].append(r)
        civil[service] = {k: v[0] for k,v in groups.items() if len(v)==1}
        assert len(rows) == (260 if service == 'IPS' else 116)
        read('ips-list' if service == 'IPS' else 'ifs-2026', binary=True)
    for service, filename, slug in [('IPS','police-hod','home'),('IFS','forest-hod','environment-forests')]:
        body = read(filename)
        # tn.gov.in emits malformed <tr><tr> markup; each row still has 4 td cells.
        for row in re.split(r"<tr class=['\"]trow1['\"]>", body)[1:]:
            cells = re.findall(r'<td\b[^>]*>(.*?)</td>', row, re.S)
            if len(cells)<2: continue
            title, name = text(cells[0]), clean(text(cells[1]))
            if service not in text(cells[1]).replace('.', '') or not name: continue
            k = key(name)
            # Explicit newer October release supersedes the old HoFF listing.
            if k == key('Srinivas R Reddy'): continue
            c = civil[service].get(k)
            if not c: continue  # do not infer AIS membership from police rank
            ident = service + ':' + k
            o = officers.setdefault(ident,dict(name=c['name'],service=service,batchYear=c['batchYear'],designation=[],currentPosting='Tamil Nadu Police' if service=='IPS' else 'Tamil Nadu Forest Department',departmentSlug=slug,sourceURL=receipts[filename]['url'],checkedOn=DAY,asOf='',reviewStatus='directory-reported',note='Published official directory; the directory provides no posting update date.'))
            if title not in o['designation']: o['designation'].append(title)
    # Undated HOD pages conflict with newer official records. Keep them as an
    # audit only: they cannot establish current appointments.
    directory_audit = list(officers.values())
    for o in directory_audit: o['designation'] = '; '.join(o['designation'])
    officers = {}
    # Dated primary evidence: government release 816, issued 9 October 2026.
    for name,title,post in [
      ('A. Udhayan','Principal Chief Conservator of Forests and Head of Forest Force','Tamil Nadu Forest Department'),
      ('Rakesh Kumar Dogra','Principal Chief Conservator of Forests and Chief Wildlife Warden','Tamil Nadu Forest Department'),
      ('T. Ritto Cyriac','Director','Arignar Anna Zoological Park, Vandalur'),
      ('Kulal Yogesh Vilas','Wildlife Warden','Chennai Wildlife Division'),
      ('Anurag Mishra','Chairman','Tamil Nadu Pollution Control Board'),
      ('H. Venuprasad','Principal Chief Conservator of Forests (Administration)','Tamil Nadu Forest Department'),
      ('I. Anwardeen','Principal Chief Conservator of Forests (Research and Education)','Tamil Nadu Forest Department'),
      ('V. Karunapriya','Principal Chief Conservator of Forests (Planning and Budget)','Tamil Nadu Forest Department')]:
        c=civil['IFS'].get(key(name))
        officers['IFS:'+key(name)]=dict(name=name,service='IFS',batchYear=c['batchYear'] if c else 0,designation=[title],currentPosting=post,departmentSlug='environment-forests',sourceURL='https://cms.tn.gov.in/cms_migrated/document/press_release/pr091026_e_816.pdf',checkedOn=DAY,asOf='2026-10-08',reviewStatus='dated-primary-source',note='Role identified in the government release covering the 8 October event; this is not a transfer effective date.')
    read('forest-release-816', binary=True)
    read('tnpdcl-board')
    # Cabinet-owned utility pages supply these current executive roles, but do
    # not establish the disputed October chairman appointment.
    for name,title,post in [('M. Govinda Rao','Managing Director','Tamil Nadu Power Generation Corporation Limited (TNPGCL)'),('P. N. Sridhar','Managing Director','Tamil Nadu Green Energy Corporation Limited (TNGECL)'),('I. S. Mercy Ramya','Joint Managing Director (Finance); Managing Director, TANTRANSCO (FAC)','TNPDCL / TANTRANSCO')]:
        officers['IAS:'+key(name)]=dict(name=name,service='IAS',batchYear=0,designation=[title],currentPosting=post,departmentSlug='energy',sourceURL='https://www.tnpdcl.org/en/tnpdcl/about-us/board-director/',checkedOn=DAY,asOf='',reviewStatus='directory-reported',note='Current utility board directory reviewed. Appointment effective date is not supplied.')
    # Current public homepage profile, including an explicit 12 October update.
    dgp = json.loads(read('police-dgp'))['data']
    assert len(dgp) == 1 and dgp[0]['activeFlag'] == 1
    assert 'Mahesh Kumar Aggarwal' in dgp[0]['officerName'] and dgp[0]['lstUpdtDt'].startswith('2026-10-12')
    identity = civil['IPS'][key('Mahesh Kumar Aggarwal')]
    officers['IPS:'+key(identity['name'])] = dict(name=identity['name'],service='IPS',batchYear=identity['batchYear'],designation=['Director General of Police'],currentPosting='Head of Police Force, Tamil Nadu',departmentSlug='home',sourceURL=receipts['police-dgp']['url'],checkedOn=DAY,asOf='2026-10-12',reviewStatus='dated-primary-source',note='Official police homepage profile last updated 12 October. This is the profile update date, not a transfer effective date.')
    for o in officers.values(): o['designation']='; '.join(o['designation'])
    # Persist all accessible IAS listings as an audit, not an unchecked overwrite
    # of newer secretariat/collector postings or active-employment status.
    audit=[]
    for name in ['ias-rr','ias-scs']:
        read(name)
        for row in re.findall(r'<tr\b[^>]*>(.*?)</tr>', (cache/(name+'.raw')).read_text(), re.S):
            cells = re.findall(r'<td\b[^>]*>(.*?)</td>', row, re.S)
            if len(cells)<6 or not text(cells[0]).isdigit(): continue
            n = re.search(r'<b>(.*?)</b>(.*)', cells[2], re.S)
            if not n: continue
            audit.append(dict(name=clean(text(n[1])), service='IAS', batchYear=int(text(cells[1])[:4]), designation=text(n[2]), currentPosting=text(cells[3]), postingStartDate=text(cells[5]), sourceURL=receipts[name]['url']))
    return dict(civilIdentities=[dict(**r,service=service) for service,rows in identities.items() for r in rows],directoryPostingAudit=directory_audit,version='remaining-reference-2026-10-13-v1',checkedOn=DAY,sources=sources,parliament=sorted(mps,key=lambda x:x['pcNumber']),officers=list(officers.values()),iasDirectoryAudit=audit,civilListCoverage={'asOf':'2026-01-01','IPS':260,'IFS':116})

if __name__=='__main__':
    parser=argparse.ArgumentParser(description=__doc__);parser.add_argument('cache',type=Path);args=parser.parse_args()
    result=build(args.cache)
    (ROOT/'backend/internal/store/data/remaining-reference-2026-10-13.json').write_text(json.dumps(result,indent=2,ensure_ascii=False)+'\n')
    print(json.dumps({k:len(result[k]) for k in ['parliament','officers','iasDirectoryAudit']}))
