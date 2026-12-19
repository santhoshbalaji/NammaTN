# Government X and official contact directory

Administrators can maintain government institutions and their X account mappings at `/admin/social/directory`, from **Admin console → Government X directory**. Office-holder accounts (CM's Office, CM, ministers, MLAs) live at `/admin/social/officials`. See [X accountability](x-accountability.md) for how these records are used. The API and page require an administrator account.

## Research snapshot: 21 September 2026

The [seed dataset](../backend/internal/store/data/social-agencies-tamil-nadu.json) contains **672 institutions and agency units**: **46 source-verified handles**, **47 candidates requiring verification**, and **579 unresolved accounts**. Every record includes an institution, official website or government contact listing, department routing choices, jurisdiction, evidence links, research notes, and a verification state. Unknown accounts have empty handles. The agency extension added 387 records to the original 282-record directory; this source audit adds three distinct grievance services (CM Helpline, PUNAL and CPGRAMS). There are **457 source-checked contact channels across 290 institutions**: **288 phone**, **113 email**, **8 portal**, **2 WhatsApp**, and **46 postal** destinations. Of these, **156 are complaint channels** and **301 are general enquiries**. Numbers published for phone calls are never assumed to support WhatsApp.

| Institutions covered | Records |
| --- | ---: |
| Tamil Nadu state departments | 42 |
| Municipal corporations, including Chennai | 25 |
| Municipalities in the published CMA directory | 127 |
| District administrations | 38 |
| District police units (Chennai uses its city commissionerate below) | 37 |
| City police commissionerates | 9 |
| DVAC headquarters and published local units | 45 |
| Other state and Union agencies, ministries, specialist police wings, utilities, boards, commissions, transport operators, constitutional offices and grievance services | 349 |

The starting inventories are the official [Tamil Nadu department directory](https://www.tn.gov.in/department_list.php), [Commissionerate of Municipal Administration municipal website list](https://www.tnurbantree.tn.gov.in/list-of-municipality-websites-ulb-locator/), [Chennai Corporation](https://chennaicorporation.gov.in/gcc/), [Lok Bhavan district directory](https://lokbhavan.tn.gov.in/districts-of-tamil-nadu/), [Tamil Nadu Police contact inventory](https://www.police.tn.gov.in/digigov/contactUs/getDistrict), and [DVAC ranges and detachments](https://www.dvac.tn.gov.in/org-map.html). Verified account attribution uses each institution's official website or a named primary source. Indexed X profiles, public profile mirrors and embedded news posts supply **candidate leads only**. The [latest source-audit manifest](government-directory-source-audit.json) records **1,510 distinct source URLs**, of which **1,309 were retrieved** and **201 were unavailable**, with retrieval timestamps, hashes, errors and a review outcome for every agency. It includes all 93 populated handles (the previous 92 and the newly established Railways account). The earlier [source-check manifest](social-x-source-checks.json) is retained as the historical first pass. A retrieved page alone is not a verified account.

The [agency inventory review](social-x-agency-inventory.json) accounts for 416 HOD/undertaking directory entries representing 409 organization IDs. Duplicate categories and known aliases were merged into existing institutions; 67 facility collections, individual sites and legacy entries remain marked for follow-up rather than receiving misleading statewide mappings. Department placement and legacy names in the source directory can be outdated. Routing remains an initial classification for administrator review, not a legal determination of responsibility.

This is a researched directory, not an exhaustive register of every government institution or X account. The [Tamil Nadu State Finance Commission](https://www.tnsfc.tn.gov.in/) lists 145 municipalities and 479 town panchayats, while the CMA website directory exposes 127 municipal websites. The remaining municipalities and town panchayats need a current authoritative name/website inventory before they can be added. The page supports town panchayats and additional institutions. Individual police stations, every operational police unit, hospitals, schools and other facility-level inventories remain outside this snapshot. Union institutions are selected for civic-report relevance; they are not a complete national inventory.

Some official sites timed out, rejected TLS verification, returned inaccessible pages, or rendered account links dynamically. These are documented research gaps. “Unresolved” does not mean the institution has no X account. A source-verified record establishes website attribution on the research date, not current control of the X account, responsiveness, recipient consent, or government acknowledgement.

Examples of attribution decisions:

- Greater Chennai Corporation: `@chennaicorp`; Coimbatore: `@CbeCorp`; Madurai: `@mdu_corp`, using their respective official websites.
- Shared `@CMAChennai` footer links are not assigned as the individual municipality's account.
- Mayiladuthurai's election-office account is not assigned as its general district administration account.
- TNPDCL's own website still links the legacy `@TANGEDCO_Offcl` account; the record explicitly notes that attribution.
- Historical official publications suggesting `@MoHUA_India` and `@MoRTHIndia` remain candidates pending fresh corroboration.
- The Ministry of Railways homepage now establishes `@RailMinIndia` in its own account links and feed.
- `@MoHFW_INDIA` was downgraded to a candidate: the earlier programme source was unavailable, and the redesigned ministry website embeds numeric post IDs without attributing this exact handle. The old verification is not silently renewed.
- Chennai metropolitan agencies initially route to Chennai district. Wider service areas require additional reviewed jurisdiction mappings.

### Police, DVAC and specialist agencies

- Police coverage represents **all 38 revenue districts** using 37 district police records plus Greater Chennai Police. The nine city commissionerates are Greater Chennai, Avadi, Tambaram, Coimbatore, Madurai, Salem, Tiruchirappalli, Tirunelveli and Tiruppur. The police API's separate `CHENNAI` organization (`70003035`) resolves to Idol Wing contacts; it is not invented as an additional Chennai district superintendent's office.
- **34 district police handles and eight city handles** were found as candidate leads. Perambalur, Ranipet and Tiruvarur district accounts, and Tirunelveli city, remain unresolved. City and district handles remain distinct. A revenue district filters possible recipients; it does not establish police-station or commissionerate boundaries, which can cross revenue and municipal boundaries.
- The statewide `@tnpoliceoffl` handle is source-verified from the official police portal's public application bundle. It is not substituted for a district or specialist unit.
- Greater Chennai Police remains a candidate: the government contact page links `@chennaipolice`, whereas indexed profiles use `@chennaipolice_`. This unresolved spelling conflict is recorded in the editor. Nagapattinam's competing historical/current leads also require review.
- **DVAC** has a headquarters record, **37 district detachments** and **seven Chennai units**, all sourced from its own site. No institutional X account was established from the homepage, contacts and organization pages; no handle is guessed or borrowed from another agency. All 44 local units now include an exact-unit phone number, complaint email and postal address from the detachment table. Headquarters contacts include `dvac@nic.in`; no DVAC WhatsApp number has been inferred.
- Additional institutions include **CB-CID, EOW, Cyber Crime Wing, Coastal Security Group, Railway Police, Q Branch, Fire and Rescue, Forensic Sciences, Prisons, Lokayukta, Information Commission, Human Rights Commission, Women’s Commission, Child Rights Commission, TNPSC, TWAD and TANTRANSCO**, alongside other state directorates and public undertakings. TNPSC's official homepage links `@TNPSC_Office`, which is source-verified. EOW's `@EOWSCAMBUSTER` and Cyber Crime Wing's `@tncybercrimeoff` remain candidates pending current primary-source corroboration.

Use the **Police** type filter for police records, a district filter for geography, or search `DVAC`, `CB-CID`, `EOW` or an institution name. All additions support the same create, edit, verification, archive, history and export controls. Maintaining a policing or anti-corruption institution does not make confidential allegations, victim identities or investigation evidence eligible for public social reporting.

## Maintaining records

1. Search or filter by institution, handle, contact destination, type, verification status, department, government level, district, channel type or contact purpose. Use **Add agency** for new institutions, or select a row to edit it.
2. Enter the institution, HTTPS website, government level and parent institution. Select one or more application departments and the geographic scope. Local records require canonical district and local-body selections before publishing routing is available.
3. Leave an unknown handle unresolved. Use **Candidate** for unconfirmed leads. To verify an account, enter the exact handle, primary-source HTTPS evidence and an explanation, then confirm the source check. Changing a verified handle, website or evidence links requires renewed confirmation. A routine note edit preserves the old verification date.
4. Under **Manage official contact channels**, add or edit the destination, type, purpose, instructions and primary-source evidence. Verified contacts require their own confirmation. Changing the destination, source, label, purpose, instructions or evidence requires a fresh confirmation; editing unrelated notes cannot renew a contact check. Mark a channel inactive or remove it; removals take effect on agency save and remain in history.
5. Save the record. Each successful save stores the administrator, timestamp, revision and complete snapshot. Concurrent edits produce a conflict without overwriting another administrator's changes. The editor shows the latest 30 revisions; older revisions remain in the database.
6. Uncheck **Active record** to archive it and disable its publishing mappings. Reactivation is an explicit edit. **Export JSON** downloads the complete current directory, including unresolved and archived records.

## Publishing integration and persistence

`social_x_agencies` is the master record; `social_x_agency_history` retains edits. Verified, active records with complete department/jurisdiction routing project into `social_x_handles`. Changes disable the previous mappings before activating replacements within the same transaction. A mapping already owned by another agency is rejected. Queued posts recheck their selected mappings before sending.

Seeds are embedded in the backend and imported by stable `seedKey` during startup, after departments and the social schema exist. A content hash refreshes untouched research rows and records a new `research refreshed` history revision when the bundled research changes. Seeds resolve names against the application's district/local-body tables. A missing or ambiguous local match stays incomplete and cannot become a statewide match. Existing administrator edits and archives survive restarts. Previously maintained handles migrate into master records. A durable `admin_edited` marker prevents research from overwriting an administrator’s changes or archives, including after that administrator’s user account is deleted. Existing edit history backfills this marker on upgrade. Administrator-maintained records need deliberate corrections through the master page; source reviews cannot be forged in client payloads and are cleared when the corresponding X identity/evidence changes.

Only **verified, active** records with complete routing are suggested as tags in citizens' pre-filled X posts; candidates are never tagged, but a reply from a candidate account is still recognised as an official response. NammaTN never posts to X itself (see [X accountability](x-accountability.md)). The `mentionsAllowed` field is retained for compatibility and no longer affects suggestions.

Admin API routes:

- `GET /api/v1/admin/social/directory`
- `POST /api/v1/admin/social/directory` (create or update; existing records require their current revision)
- `GET /api/v1/admin/social/directory/{id}/history`

## Official alternatives to X

Contact verification is independent of an agency’s X status. A DVAC office can have source-verified complaint channels while its X account is unresolved. Complaint-channel suggestions for a report are filtered by its department, canonical jurisdiction, active state, complaint purpose and a source check within 90 days. Unmapped locations, general enquiry contacts, emergency lines and stale/candidate channels are excluded from these suggestions. Department matches remain suggestions: confirm service scope and police jurisdiction before using them.

| Service | Published complaint channels | Primary source |
| --- | --- | --- |
| CM Helpline / Mudhalvarin Mugavari | 1100, cmcell@tn.gov.in, grievance portal | [Official FAQ](https://cmhelpline.tnega.org/portal/en/kb/articles/tamil-nadu-cm-helpline-faqs) |
| PUNAL water, drainage and sanitation | 1916, WhatsApp +91 9499991916, portal | [Official FAQ](https://punal.tn.gov.in/faq.html) |
| DVAC | Headquarters and 44 local units: phone, written complaint email and post | [Contact instructions](https://www.dvac.tn.gov.in/contactus.html), [exact detachment contacts](https://www.dvac.tn.gov.in/org-map.html) |
| TNPDCL / Minnagam | +91 9498794987, consumer complaint portal and grievance forum | [TNPDCL](https://www.tnpdcl.org/) |
| Greater Chennai Corporation | 1913 and public grievance portal | [Official PGR](https://erp.chennaicorporation.gov.in/pgr/) |
| Chennai Metrowater | 1916, complaint portal; 14420 for unsafe sewer/septic-tank cleaning complaints | [Complaint redressal](https://cmwssb.tn.gov.in/complaint-redressal) |
| TNPCB | complaint@tnpcb.gov.in and pollution grievance portal | [Contacts](https://tnpcb.gov.in/contact-us.php), [portal](https://tnpcb.gov.in/tnolgprs/) |
| CPGRAMS | Public grievance portal and DARPG postal complaints | [Official FAQ](https://pgportal.gov.in/Home/Faq) |

PUNAL’s correspondence email and Chennai Metrowater’s published WhatsApp contact are labelled **general enquiries**, because their publication alone does not establish complaint registration through those destinations. The CPGRAMS technical-support mailbox is not represented as a grievance inbox. Phone entries accept international numbers, Indian short codes and 1800/1860 service numbers; WhatsApp requires a full international number.

Government catalogue contacts were read from institution-specific headers and **Direct** columns, excluding Residence columns, named personal contacts, shared webmaster details, fax-only contacts and police placeholder emails. Thirty-one district police records carry the Superintendent of Police's office contact as the police portal shows it to the public, on its District / City Offices contact page (`citizenportal/contact-us/dist`, choose the district). Live contacts and officer rosters on unit, station and district pages use the police portal’s public Contact Us sections (`backend/internal/livecontacts/police_public.go`). The catalogue’s High Court contact was not substituted for the Law Department, its prison-related designation was not used as a Police HQ contact, and operational directorate contacts were not substituted for their parent departments. A legacy ISP-domain dairy email was excluded pending fresh institutional confirmation.

**Withheld numbers.** When a holder reports that a number belongs to them instead of the official post, the number is withheld. Matching uses keyed hashes across live contacts, seed imports, admin saves, and stored directory and history reads. A startup scrub also removes matches from stored records.

Links open a phone dialler, blank email composer, WhatsApp conversation or official portal. **They do not transmit report text, attachments or personal details, create a complaint, or establish official receipt.** All sources describe published destinations; no calls, messages, submissions or live-delivery checks were performed. Obtain any complaint acknowledgement from the official service itself.

## Repeating the source audit

```sh
python3 scripts/government-directory/audit_sources.py \
  --seed backend/internal/store/data/social-agencies-tamil-nadu.json \
  --output "$(mktemp -d)/directory-source-audit" --discover
```

The read-only collector checks TLS, bounds transfer size/time and follows a limited set of same-site contact links. Use `--resume` to retain a run’s checkpoint. `--extra-urls reviewed-urls.json --extra-only` checks additional URLs identified in official content. It saves raw public pages to the chosen research folder; the repository manifest retains URLs, hashes and review outcomes. The collector never modifies the seed or automatically verifies an account. Extracted links require institution-level attribution review, particularly on shared government websites. A successful retrieval is not proof that the page’s own information is current.

## Local verification

The Angular compiler and **eight focused UI/routing tests** pass. The Go suite and `go vet ./...` pass; directory integration tests also pass with the race detector against disposable PostgreSQL/PostGIS. Tests cover contact validation and confirmation, persistence/history, source timestamps, all seed records, research refreshes, preservation of admin edits after editor-account removal, archive/revision conflicts, jurisdiction filtering, and exclusion of unsupported contacts from X publishing. Web, iOS and Android clients were regenerated; a second generation is byte-for-byte identical. The repository’s `api:check` compares against Git and reports the uncommitted generated changes in this working tree.

Browser checks covered combined channel/purpose filters, adding and removing a candidate contact with revision history, complaint-only suggestions in the publishing desk, and desktop/mobile layouts without horizontal document overflow. Test edits were reset before capture.

The browser preview uses these actual components and the researched dataset with a simulated API. It does not sign in or save to the application database. A complete production frontend build, deployment, live X delivery and direct government-channel integration are not established by these local checks.
