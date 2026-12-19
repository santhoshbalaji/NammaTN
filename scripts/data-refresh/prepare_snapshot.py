#!/usr/bin/env python3
"""Build the reviewed 2026-10-13 reference snapshot from cached official responses.

No network or database writes. Run with the directory of source responses; sources
and SHA-256 hashes are retained in the generated snapshot for auditability.
"""
import argparse
import hashlib
import html
import json
import re
from pathlib import Path

AS_OF = '2026-10-13'
ROOT = Path(__file__).resolve().parents[2]
BASE = 'https://www.tn.gov.in/'


def text(value):
    return re.sub(r'\s+', ' ', html.unescape(re.sub('<[^>]+>', ' ', value or ''))).strip()


def group(pattern, value):
    match = re.search(pattern, value, re.S | re.I)
    return text(match[1]) if match else ''


def build(cache):
    sources = []
    def read(key, url):
        raw = (cache / (key + '.raw')).read_bytes()
        sources.append({'url': url, 'retrievedOn': AS_OF, 'sha256': hashlib.sha256(raw).hexdigest()})
        return raw.decode('utf-8', errors='replace')

    members = []
    for row in re.findall(r'<tr\b[^>]*>(.*?)</tr>', read('mlas', 'https://assembly.tn.gov.in/17thassembly_members.php'), re.I | re.S):
        cells = [text(c) for c in re.findall(r'<td\b[^>]*>(.*?)</td>', row, re.I | re.S)]
        if len(cells) == 5 and cells[0].isdigit():
            members.append(dict(acNumber=int(cells[0]), constituency=cells[1], name=cells[2], party=cells[3], sourceUrl='https://assembly.tn.gov.in/17thassembly_members.php'))
    assert len(members) == 234 and {m['acNumber'] for m in members} == set(range(1, 235))
    # The Assembly page retains April party labels. Use the newer declared ECI
    # results, not the party's old general-election candidate list.
    for ac, name in [(35, 'K. MARAGATHAM KUMARAVEL'), (101, 'SATHYABAMA.P')]:
        url = f'https://results.eci.gov.in/ResultAcByeOct2026/candidateswise-S22{ac}.htm'
        result = text(read('eci-' + str(ac), url))
        assert 'Tamilaga Vettri Kazhagam' in result and 'won' in result.lower()
        assert re.sub('[^A-Z]', '', name) in re.sub('[^A-Z]', '', result.upper())
        member = next(m for m in members if m['acNumber'] == ac)
        member.update(name=name, party='TVK', sourceUrl=url)

    department_slugs = {'Agriculture - Farmers Welfare Department': 'agriculture', 'Animal Husbandry, Dairying, Fisheries and Fishermen Welfare Department': 'animal-husbandry', 'Artificial Intelligence, Information Technology and Digital Services Department': 'it', 'BC, MBC & Minorities Welfare Department': 'bc-mbc', 'Commercial Taxes and Registration Department': 'commercial-taxes', 'Co-operation, Food and Consumer Protection Department': 'cooperation-food', 'Energy Department': 'energy', 'Environment, Climate Change and Forests Department': 'environment-forests', 'Finance Department': 'finance', 'Handlooms, Handicrafts, Textiles and Khadi Department': 'handlooms', 'Health and Family Welfare Department': 'health', 'Higher Education Department': 'higher-education', 'Highways and Minor Ports Department': 'highways', 'Hindu Religious and Charitable Endowments Department': 'hr-ce', 'Home, Prohibition and Excise Department': 'home', 'Housing and Urban Development Department': 'housing-urban', 'Human Resources Management Department': 'hr-management', 'Industries, Investment Promotion & Commerce Department': 'industries', 'Labour Welfare and Skill Development Department': 'labour', 'Law Department': 'law', 'Micro , Small and Medium Enterprises Department': 'msme', 'Mudalvarin Mugavari Department': 'mudhalvarin-mugavari', 'Municipal Administration and Water Supply Department': 'municipal-admin', 'Natural Resources Department': 'natural-resources', 'Planning and Development Department': 'planning', 'Public Department': 'public', 'Public Works Department': 'public-works', 'Revenue and Disaster Management Department': 'revenue-disaster-management', 'Rural Development and Panchayat Raj Department': 'rural-development', 'School Education Department': 'school-education', 'Social Justice Department': 'social-justice', 'Social Reforms Department': 'social-reforms', 'Social Welfare and Women Empowerment Department': 'social-welfare', 'Special Programme Implementation': 'special-programme', 'Tamil Dev. and Information Department': 'tamil-development', 'Tourism, Culture and Special Initiatives Department': 'tourism-culture', 'Transport Department': 'transport', 'Water Resources Department': 'water-resources', 'Welfare of Differently Abled Persons': 'differently-abled', 'Youth Welfare and Sports Development Department': 'youth-sports'}
    blocks = re.findall("<div class='mb-4 data1'>(.*?)</div>", read('secretaries', BASE + 'secret_to_govt.php'), re.S)
    assert len(blocks) == len(department_slugs)
    secretaries = []
    for b in blocks:
        dept, name = group(r'<strong>(.*?)</strong>', b), group(r'<h4>(.*?)</h4>', b)
        slug = department_slugs[dept]  # unknown or renamed departments require review
        email = group(r"mailto:([^'\"]+)", b).replace('[at]', '@').replace('[dot]', '.')
        # Official directory occasionally publishes a blank incumbent; retain the
        # vacant/unknown office without treating '-' as a person.
        name = '' if name == '-' else name
        secretaries.append(dict(slug=slug, department=dept, name=name,
            designation=group(r'</h4></label><br>(.*?)<br>', b),
            phone=group(r'Phone\s*:\s*(.*?)<br>', b), email=email,
            sourceUrl=BASE + 'secret_to_govt.php'))
    assert 'Artificial Intelligence' in secretaries[2]['department']
    assert secretaries[30]['department'] == 'Social Justice Department'
    assert secretaries[31]['department'] == 'Social Reforms Department'

    collectors = []
    for district, name, phone in re.findall(r"district_name_value'>(.*?)</th>.*?collector_name'>(.*?)</td>\s*<td class='phone'>(.*?)</td>", read('collectors', BASE + 'district_collector.php'), re.S):
        collectors.append(dict(district=text(district), name=group(r'<b>(.*?)</b>', name) or text(name), phone=group(r'Phone\s*:\s*([0-9][0-9,\s]*)', phone), sourceUrl=BASE + 'district_collector.php'))
    assert len(collectors) == 38
    # The central list lags the district's own October appointment update.
    theni_page = text(read('theni', 'https://theni.nic.in/whos-who/'))
    assert 'V. Sivakrishnamurthy' in theni_page and 'District Collector' in theni_page
    theni = next(c for c in collectors if c['district'] == 'Theni')
    theni.update(name='Thiru V. Sivakrishnamurthy, I.A.S.,', phone='9444172000', sourceUrl='https://theni.nic.in/whos-who/')

    heads = [dict(office=text(m[0]), name=text(m[2]), title=text(m[3])) for m in re.findall(r'Honorable\s+(Governor|Chief Minister|Chief Justice)\s*</p>(.*?)<p class="h3[^\"]*">(.*?)</p>\s*<p>(.*?)</p>', read('heads', BASE + 'governor.php'), re.S)]
    assert len(heads) == 3

    police = []
    api = 'https://www.police.tn.gov.in/digigov/contactUs/'
    orgs = json.loads(read('police', api + 'getDistrict'))['responseObject']['data']
    for org in orgs:
        org_id = org['ORGANIZATION_ID']
        url = api + 'getContactUsGrid?unitId=&dsgnId=&psId=&distId=' + org_id
        rows = json.loads(read('police-org-' + org_id, url))['responseObject']['data']
        officers = []
        for row in rows:
            name = text(row.get('empName'))
            if not name or name.lower() in ['null', '-', 'nil'] or re.search(r'VACANT|NOT FILLED|NOTFILLED|NOMINATED|NOT YET|AWAITED|NO INCUMBENT', name, re.I):
                continue
            # Only institutional email addresses are retained. The source also
            # includes personal webmail addresses, which this snapshot omits.
            email = text(row.get('email'))
            if not re.search(r'@[^@\s]+\.(gov\.in|nic\.in)$', email, re.I): email = ''
            phone = re.split(r'[,/]', text(row.get('contactNo')))[0].strip()
            digits = re.sub(r'\D', '', phone)
            if len(digits) < 6 or len(set(digits)) < 2: phone = ''
            officers.append(dict(name=name, designation=text(row.get('designationName')), station=text(row.get('unitName')), policeStation=text(row.get('policeStation')), phone=phone, email=email, address=text(row.get('address'))))
        police.append(dict(orgId=org_id, name=org['ORGANIZATION_NAME'], officers=officers))
    assert len(police) == 93 and sum(len(p['officers']) for p in police) > 3500

    # These are dated delivery events, not a blanket assessment of manifesto
    # fulfilment. Every event is linked to its own government release.
    achievements = [
      dict(key='dipr-2026-816', departmentSlug='environment-forests', title='Wildlife ambulance launched for Chennai and surrounding areas', description='The Forest Minister flagged off a wildlife ambulance at Guindy on 8 October. The release also records publication of a marine-turtle conservation SOP. This records the launch; treatment coverage and outcomes are not established.', achievedDate='2026-10-08', sourceUrl='https://cms.tn.gov.in/cms_migrated/document/press_release/pr091026_e_816.pdf'),
      dict(key='dipr-2026-819', departmentSlug='environment-forests', title='TNPCB opens OCMMS application help desk', description='TNPCB opened its OCMMS help desk at Guindy on 9 October for consent and authorisation applications. Working-day assistance: 10:00–17:45; 044-43722000; helpdesk@tnpcb.gov.in. In-person assistance is offered on Fridays. The release does not measure approval-time improvements.', achievedDate='2026-10-09', sourceUrl='https://cms.tn.gov.in/cms_migrated/document/press_release/pr091026_e_819.pdf'),
      dict(key='dipr-2026-808', departmentSlug='health', title='Tamil Nadu launches the TB-free JOSH volunteer initiative', description='The Health Minister launched the state JOSH initiative on 8 October. Cuddalore, Dharmapuri, Tiruchirappalli, Theni and Thoothukudi were selected for the initial phase. This is a programme launch, not evidence that tuberculosis has been eliminated.', achievedDate='2026-10-08', sourceUrl='https://cms.tn.gov.in/cms_migrated/document/press_release/pr081026_t_808.pdf'),
      dict(key='dipr-2026-809', departmentSlug='youth-sports', title='Dream Olympics scheme launched; athlete incentives distributed', description='The Chief Minister launched Dream Olympics on 8 October. The government reported distributing athlete incentives totalling ₹8.57 crore at the event. This amount is the reported incentive distribution, not the scheme’s annual budget or a measured sporting outcome.', achievedDate='2026-10-08', sourceUrl='https://cms.tn.gov.in/cms_migrated/document/press_release/pr081026_t_809.pdf'),
      dict(key='dipr-2026-811', departmentSlug='housing-urban', title='Building-permit certification and delegation orders issued', description='The 8 October release records third-party certification arrangements for eligible industrial buildings and wider building-permit powers for local bodies. This records issue of the orders; it does not establish approvals granted or construction completed.', achievedDate='2026-10-08', sourceUrl='https://cms.tn.gov.in/cms_migrated/document/press_release/pr081026_t_811.pdf'),
    ]
    for a in achievements:
        read(a['sourceUrl'].split('/')[-1].removesuffix('.pdf'), a['sourceUrl'])

    read('ministers', BASE + 'minister_list.php')
    return dict(version='reference-2026-10-13-v1', checkedOn=AS_OF, sources=sources,
        assembly=members, secretaries=secretaries, collectors=collectors, heads=heads,
        police=police, achievements=achievements)


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('cache', type=Path)
    parser.add_argument('--output', type=Path, default=ROOT / 'backend/internal/store/data/reference-2026-10-13.json')
    args = parser.parse_args()
    snapshot = build(args.cache)
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(json.dumps(snapshot, ensure_ascii=False, indent=2) + '\n')
    print(json.dumps({k: len(snapshot[k]) for k in ['sources','assembly','secretaries','collectors','heads','police','achievements']}))
