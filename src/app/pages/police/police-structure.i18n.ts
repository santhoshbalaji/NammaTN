import { inject } from '@angular/core';
import { I18nService } from '../../core/i18n/i18n.service';
import { DASHBOARD_TA } from '../../ui/dashboard/dashboard.i18n';
import { DETAIL_TA } from '../../ui/detail/detail.i18n';

/**
 * Tamil strings for the police organisational structure (/police/structure,
 * /police/structure/:slug) and the "Chain of command" panel on station, office
 * and district pages. Lazy, like the other page dictionaries: registered by
 * `injectPoliceStructureI18n()` so the main dictionary does not grow. The
 * dataset's labels (rank titles, published figures, sanctioned posts, unit
 * summaries) are translated here too; unit names stay in English (the note
 * has no Tamil names) and official abbreviations (DGP, IGP, SP, CB-CID…) are
 * never translated. The main `TA` wins on overlap.
 */
export const POLICE_STRUCTURE_TA: Readonly<Record<string, string>> = {
  // ── Officer roster ──
  'Search by name, rank or place': 'பெயர், பதவி அல்லது இடத்தால் தேடுங்கள்',
  '1 officer found': '1 அதிகாரி கிடைத்தார்',
  '{n} officers found': '{n} அதிகாரிகள் கிடைத்தனர்',
  'Show all {n}': 'அனைத்து {n} பேரையும் காட்டு',
  // ── Page chrome ──
  'Police structure': 'காவல்துறை அமைப்பு',
  'The official structure of Tamil Nadu Police: who heads what, from the State headquarters down to each police district, with the sanctioned strength by rank.':
    'தமிழ்நாடு காவல்துறையின் அதிகாரப்பூர்வ அமைப்பு: மாநிலத் தலைமையகம் முதல் ஒவ்வொரு காவல் மாவட்டம் வரை யார் எதற்குத் தலைமை, பதவி வாரியான அனுமதிக்கப்பட்ட பணியிடங்களுடன்.',
  'Data to': 'தரவு',
  'Police Policy Note 2026-27, Home Department': 'காவல்துறைக் கொள்கை விளக்கக் குறிப்பு 2026-27, உள்துறை',
  'Police Policy Note 2026-27': 'காவல்துறைக் கொள்கை விளக்கக் குறிப்பு 2026-27',
  'Structure, ranks and counts as published in the note. Officer names come from police.tn.gov.in and show only where the portal lists a plausible holder.':
    'அமைப்பு, பதவிகள், எண்ணிக்கைகள் குறிப்பில் வெளியிட்டபடி. அதிகாரிகளின் பெயர்கள் police.tn.gov.in-இலிருந்து; அந்தப் பதவியை வகிப்பவர் தெளிவாகத் தெரிந்தால் மட்டுமே காட்டப்படும்.',
  'Find your police station': 'உங்கள் காவல் நிலையத்தைக் கண்டறியுங்கள்',
  // ── Office page roster (officers only from the public Contact Us pages) ──
  'police.tn.gov.in does not publish an officer list for this office. NammaTN lists officers only from the official Contact Us pages.':
    'police.tn.gov.in இந்த அலுவலகத்தின் அதிகாரிகள் பட்டியலை வெளியிடவில்லை. அதிகாரப்பூர்வ தொடர்பு பக்கங்களில் உள்ள அதிகாரிகளை மட்டுமே NammaTN காட்டுகிறது.',
  'No command officers listed.': 'தலைமை அதிகாரிகள் யாரும் பட்டியலில் இல்லை.',
  'Police structure views': 'காவல்துறை அமைப்புப் பார்வைகள்',
  'Police structure in numbers': 'எண்களில் காவல்துறை அமைப்பு',
  'Sanctioned strength': 'அனுமதிக்கப்பட்ட பணியிடங்கள்',
  'Zones (IGP)': 'மண்டலங்கள் (IGP)',
  'Ranges (DIG)': 'சரகங்கள் (DIG)',
  'Police districts (SP)': 'காவல் மாவட்டங்கள் (SP)',
  'Commissionerates': 'மாநகரக் காவல் ஆணையரகங்கள்',
  'Could not load the police structure.': 'காவல்துறை அமைப்பை ஏற்ற முடியவில்லை.',
  'Territorial': 'நிலப்பரப்பு வாரியாக',
  'Wings & specialised units': 'பிரிவுகள் & சிறப்புப் பிரிவுகள்',
  'Ranks & strength': 'பதவிகள் & பணியிடங்கள்',
  'Territorial command.': 'நிலப்பரப்புக் கட்டளை.',
  'The State is divided into 4 zones under Inspectors General, 11 ranges under Deputy Inspectors General and 37 police districts under Superintendents of Police; 277 police sub-divisions (ASP/DSP) sit between districts and stations.':
    'மாநிலம் காவல்துறைத் தலைவர்களின் கீழ் 4 மண்டலங்களாகவும், துணைத் தலைவர்களின் கீழ் 11 சரகங்களாகவும், காவல் கண்காணிப்பாளர்களின் கீழ் 37 காவல் மாவட்டங்களாகவும் பிரிக்கப்பட்டுள்ளது; மாவட்டங்களுக்கும் நிலையங்களுக்கும் இடையே 277 காவல் உட்கோட்டங்கள் (ASP/DSP) உள்ளன.',
  'Police stations by type': 'வகை வாரியான காவல் நிலையங்கள்',
  'page': 'பக்கம்',
  'pages': 'பக்கங்கள்',
  'p.': 'ப.',
  'Chart I': 'வரைபடம் I',
  'Chart II': 'வரைபடம் II',
  'Zones, ranges and police districts': 'மண்டலங்கள், சரகங்கள் மற்றும் காவல் மாவட்டங்கள்',
  'Expand all': 'அனைத்தையும் விரி',
  'Collapse all': 'அனைத்தையும் சுருக்கு',
  'Police commissionerates.': 'மாநகரக் காவல் ஆணையரகங்கள்.',
  'Nine cities are policed by a Commissioner of Police instead of a district SP. Greater Chennai, Tambaram and Avadi are led at DGP/ADGP level; the other six at IGP/DIG level.':
    'ஒன்பது நகரங்களில் மாவட்ட SP-க்குப் பதிலாக காவல் ஆணையர் காவல் பணியை நடத்துகிறார். பெருநகர சென்னை, தாம்பரம், ஆவடி DGP/ADGP நிலையிலும், மற்ற ஆறும் IGP/DIG நிலையிலும் வழிநடத்தப்படுகின்றன.',
  'Sanctioned posts': 'அனுமதிக்கப்பட்ட பணியிடங்கள்',
  'Details': 'விவரங்கள்',
  'Wings and specialised units.': 'பிரிவுகளும் சிறப்புப் பிரிவுகளும்.',
  'Grouped as in Chart II of the note (Units in the Police Force). Each wing shows the rank of its head as published.':
    'குறிப்பின் வரைபடம் II (காவல் படையின் பிரிவுகள்) படி தொகுக்கப்பட்டுள்ளது. ஒவ்வொரு பிரிவும் வெளியிடப்பட்டபடி அதன் தலைவரின் பதவியைக் காட்டுகிறது.',
  'Ranks and sanctioned strength.': 'பதவிகளும் அனுமதிக்கப்பட்ட பணியிடங்களும்.',
  'Sanctioned posts by rank, most senior first. The department also has 9,807 ministerial staff.':
    'பதவி வாரியான அனுமதிக்கப்பட்ட பணியிடங்கள், மூத்தவர் முதலில். துறையில் 9,807 அமைச்சுப் பணியாளர்களும் உள்ளனர்.',
  'Sanctioned strength by rank': 'பதவி வாரியான அனுமதிக்கப்பட்ட பணியிடங்கள்',
  'Abbreviation': 'சுருக்கம்',
  'Sanctioned': 'அனுமதிக்கப்பட்டவை',
  'The note gives no as-on date for this table. Abbreviations are the usual official ones.':
    'இந்த அட்டவணைக்குக் குறிப்பு எந்தத் தேதியையும் குறிப்பிடவில்லை. சுருக்கங்கள் வழக்கமான அதிகாரப்பூர்வ சுருக்கங்கள்.',
  'Related pages': 'தொடர்புடைய பக்கங்கள்',
  '{n} ranges': '{n} சரகங்கள்',
  '{n} districts': '{n} மாவட்டங்கள்',
  '{n} sub-units': '{n} உட்பிரிவுகள்',
  '{n} mapped stations': '{n} இணைக்கப்பட்ட நிலையங்கள்',
  'mapped stations': 'இணைக்கப்பட்ட நிலையங்கள்',
  'Office': 'அலுவலகம்',
  'as of': 'நிலவரம்',
  'officer not published': 'அதிகாரி வெளியிடப்படவில்லை',
  // ── Node page ──
  'This unit is not in the published structure.': 'இந்தப் பிரிவு வெளியிடப்பட்ட அமைப்பில் இல்லை.',
  'Headed by': 'தலைமை:',
  'Police office': 'காவல் அலுவலகம்',
  'Mapped police stations': 'இணைக்கப்பட்ட காவல் நிலையங்கள்',
  'Sub-units': 'உட்பிரிவுகள்',
  'Offices on police.tn.gov.in': 'police.tn.gov.in-இல் உள்ள அலுவலகங்கள்',
  'Officers on record': 'பதிவில் உள்ள அதிகாரிகள்',
  'About this unit': 'இந்தப் பிரிவு பற்றி',
  'Head of this unit': 'இந்தப் பிரிவின் தலைவர்',
  'Post': 'பதவி',
  'The senior-most officer the official portal lists in this post’s rank for this unit.':
    'இந்தப் பிரிவுக்கு, இந்தப் பதவியின் நிலையில் அதிகாரப்பூர்வ இணையதளம் பட்டியலிடும் மூத்த அதிகாரி.',
  'Officer not published: the official portal does not list a clear holder of this post.':
    'அதிகாரி வெளியிடப்படவில்லை: இந்தப் பதவியை வகிப்பவர் யார் என்பதை அதிகாரப்பூர்வ இணையதளம் தெளிவாகப் பட்டியலிடவில்லை.',
  'The note does not state who heads this unit.': 'இந்தப் பிரிவுக்கு யார் தலைமை என்பதைக் குறிப்பு குறிப்பிடவில்லை.',
  'Published figures': 'வெளியிடப்பட்ட எண்ணிக்கைகள்',
  'Live offices from the official citizen portal mapped to this unit by their official ID.':
    'அதிகாரப்பூர்வ குடிமக்கள் இணையதளத்தின் அலுவலகங்கள், அவற்றின் அதிகாரப்பூர்வ அடையாள எண் மூலம் இந்தப் பிரிவுடன் இணைக்கப்பட்டவை.',
  // ── Chain of command ──
  'Chain of command': 'கட்டளைச் சங்கிலி',
  'Police chain of command': 'காவல் கட்டளைச் சங்கிலி',
  'Who this reports to, up to the head of Tamil Nadu Police.': 'இது யாருக்குக் கீழ் வருகிறது — தமிழ்நாடு காவல்துறைத் தலைவர் வரை.',
  'Not yet mapped to a police district or commissionerate.': 'இன்னும் ஒரு காவல் மாவட்டம் அல்லது ஆணையரகத்துடன் இணைக்கப்படவில்லை.',
  'This district’s police are not yet mapped to the structure.': 'இந்த மாவட்டத்தின் காவல்துறை இன்னும் அமைப்புடன் இணைக்கப்படவில்லை.',
  'Ranks are from the policy note; officer names only where the official portal lists a plausible holder.':
    'பதவிகள் கொள்கை விளக்கக் குறிப்பிலிருந்து; அதிகாரப்பூர்வ இணையதளம் தெளிவாகப் பட்டியலிடும் இடங்களில் மட்டுமே அதிகாரிகளின் பெயர்கள்.',
  'This office is a specialised or sub-unit office that the policy note does not place in the structure.':
    'இது கொள்கை விளக்கக் குறிப்பு அமைப்பில் இடம்பெறாத ஒரு சிறப்பு அல்லது உட்பிரிவு அலுவலகம்.',
  'Could not load the chain of command.': 'கட்டளைச் சங்கிலியை ஏற்ற முடியவில்லை.',
  // ── /government/police entry + leadership ──
  'Zones, ranges, districts, commissionerates, wings and sanctioned strength, from the Police Policy Note 2026-27.':
    'மண்டலங்கள், சரகங்கள், மாவட்டங்கள், ஆணையரகங்கள், பிரிவுகள் மற்றும் அனுமதிக்கப்பட்ட பணியிடங்கள் — காவல்துறைக் கொள்கை விளக்கக் குறிப்பு 2026-27-இலிருந்து.',
  'The posts that lead Tamil Nadu Police, from the Police Policy Note 2026-27. A name shows only where an official source names the holder.':
    'தமிழ்நாடு காவல்துறையை வழிநடத்தும் பதவிகள், காவல்துறைக் கொள்கை விளக்கக் குறிப்பு 2026-27-இலிருந்து. அதிகாரப்பூர்வ ஆதாரம் பதவி வகிப்பவரைக் குறிப்பிடும் இடத்தில் மட்டுமே பெயர் காட்டப்படும்.',
  // ── Station counts (/government/police) ──
  'Stations mapped on NammaTN': 'NammaTN-இல் பதிவான காவல் நிலையங்கள்',
  'Official total': 'அதிகாரப்பூர்வ மொத்தம்',
  'Police Policy Note': 'காவல்துறைக் கொள்கை விளக்கக் குறிப்பு',
  'Stations mapped on NammaTN counts the distinct police stations on our map. The official total is the number of police stations the Police Policy Note reports; not every station is on our map yet.':
    'NammaTN-இல் பதிவான காவல் நிலையங்கள் என்பது எங்கள் வரைபடத்தில் உள்ள தனித்தனி நிலையங்களின் எண்ணிக்கை. அதிகாரப்பூர்வ மொத்தம் என்பது காவல்துறைக் கொள்கை விளக்கக் குறிப்பு தெரிவிக்கும் காவல் நிலையங்களின் எண்ணிக்கை; எல்லா நிலையங்களும் இன்னும் எங்கள் வரைபடத்தில் இல்லை.',
  // ── Office page ──
  'stations mapped': 'பதிவான நிலையங்கள்',
  'police.tn.gov.in lists this office twice. This second entry has almost no officers and no stations, so NammaTN shows the main office instead.':
    'police.tn.gov.in இந்த அலுவலகத்தை இருமுறை பட்டியலிடுகிறது. இந்த இரண்டாவது பதிவில் அதிகாரிகள் ஏறக்குறைய இல்லை, நிலையங்களும் இல்லை; எனவே NammaTN முதன்மை அலுவலகத்தைக் காட்டுகிறது.',
  'Open the main office': 'முதன்மை அலுவலகத்தைத் திற',
  // ── Curated holder (e.g. the DGP / HoPF) ──
  'Named in the official record linked here; the date is that record’s own last-updated date.':
    'இங்கு இணைக்கப்பட்ட அதிகாரப்பூர்வ பதிவில் குறிப்பிடப்பட்டவர்; தேதி அந்தப் பதிவு கடைசியாகப் புதுப்பிக்கப்பட்ட தேதி.',
  // ── Unit summaries (Police Policy Note 2026-27) ──
  'Collects, collates and shares information on security, peace and other matters of public importance. It is made up of six units and is led by the Inspector General of Police (Intelligence).':
    'பாதுகாப்பு, அமைதி மற்றும் பொது முக்கியத்துவம் வாய்ந்த விவகாரங்கள் குறித்த தகவல்களைத் திரட்டித் தொகுத்துப் பகிர்கிறது. ஆறு பிரிவுகளைக் கொண்ட இது, காவல்துறைத் தலைவர் (நுண்ணறிவு) தலைமையில் இயங்குகிறது.',
  'Watches for rumours and posts likely to disturb public peace, follows developments among labour, student, farmer and service groups, and shares intelligence in advance so that preventive action can be taken.':
    'பொது அமைதியைக் குலைக்கக்கூடிய வதந்திகளையும் பதிவுகளையும் கண்காணிக்கிறது; தொழிலாளர், மாணவர், விவசாயி மற்றும் பணியாளர் அமைப்புகளின் நிகழ்வுகளைக் கவனிக்கிறது; தடுப்பு நடவடிக்கைக்காக முன்கூட்டியே தகவல்களைப் பகிர்கிறது.',
  'Formed in 1987 by splitting the Special Branch CID. It looks after the security of VIPs, visiting foreign heads and other protected persons.':
    'சிறப்புப் பிரிவு சி.ஐ.டி.யைப் பிரித்து 1987-இல் உருவாக்கப்பட்டது. மிக முக்கியப் பிரமுகர்கள், வருகை தரும் வெளிநாட்டுத் தலைவர்கள் மற்றும் பாதுகாக்கப்பட்ட நபர்களின் பாதுகாப்பைக் கவனிக்கிறது.',
  'Formed in 2024 within the Intelligence Wing. Its units at Chennai, Coimbatore and Madurai are police stations with powers to investigate scheduled offences.':
    'நுண்ணறிவுப் பிரிவில் 2024-இல் உருவாக்கப்பட்டது. சென்னை, கோயம்புத்தூர், மதுரை ஆகிய இடங்களில் உள்ள இதன் பிரிவுகள், பட்டியலிடப்பட்ட குற்றங்களை விசாரிக்கும் அதிகாரம் கொண்ட காவல் நிலையங்களாகும்.',
  'The State’s premier investigating agency for sensitive and complex criminal cases. It takes up cases entrusted by the High Court, the Government and the Director General of Police.':
    'உணர்வுபூர்வமான, சிக்கலான குற்ற வழக்குகளுக்கான மாநிலத்தின் முதன்மை விசாரணை அமைப்பு. உயர் நீதிமன்றம், அரசு மற்றும் காவல்துறைத் தலைமை இயக்குநர் ஒப்படைக்கும் வழக்குகளை விசாரிக்கிறது.',
  'Deals with cyber crime across the State from its headquarters in Chennai, through three divisions: the command centre, the investigation centre and Cyber Arangam.':
    'சென்னைத் தலைமையகத்திலிருந்து மாநிலம் முழுவதும் இணையக் குற்றங்களைக் கையாள்கிறது. கட்டளை மையம், விசாரணை மையம், சைபர் அரங்கம் என மூன்று பிரிவுகளைக் கொண்டது.',
  'First formed at Chennai in 1963. Its units gather intelligence, detect and investigate offences involving narcotic drugs and psychotropic substances.':
    'சென்னையில் 1963-இல் முதன்முதலில் உருவாக்கப்பட்டது. போதைப்பொருள் மற்றும் மனமயக்கப் பொருள் குற்றங்கள் குறித்துத் தகவல் திரட்டி, கண்டறிந்து, விசாரிக்கிறது.',
  'Established in 2017 to enforce intellectual property laws. It has 12 units, three of them in Chennai.':
    'அறிவுசார் சொத்துரிமைச் சட்டங்களைச் செயல்படுத்த 2017-இல் நிறுவப்பட்டது. 12 பிரிவுகள் உள்ளன; அவற்றில் மூன்று சென்னையில் உள்ளன.',
  'Runs the 15 Tamil Nadu Special Police battalions, a training centre and the Small Arms Unit at Avadi. Its personnel are sent for law and order and election duties within and outside the State.':
    '15 தமிழ்நாடு சிறப்புக் காவல் படைப்பிரிவுகள், ஒரு பயிற்சி மையம், ஆவடியில் உள்ள சிறு ஆயுதப் பிரிவு ஆகியவற்றை நிர்வகிக்கிறது. மாநிலத்திற்குள்ளும் வெளியிலும் சட்டம் ஒழுங்கு மற்றும் தேர்தல் பணிகளுக்கு இதன் காவலர்கள் அனுப்பப்படுகின்றனர்.',
  'Reserve battalions based across the State. They reinforce local police during disturbances, festivals and elections, guard vital installations and help in disaster relief.':
    'மாநிலம் முழுவதும் அமைந்துள்ள காவல் படைப்பிரிவுகள். கலவரம், திருவிழா, தேர்தல் காலங்களில் உள்ளூர்க் காவல்துறைக்கு வலுச்சேர்க்கின்றன; முக்கிய நிறுவல்களைக் காக்கின்றன; பேரிடர் நிவாரணத்தில் உதவுகின்றன.',
  'Prevents and detects crime and maintains law and order on the railways, for the safety of passengers. It has two railway police districts, Chennai and Tiruchirappalli.':
    'பயணிகளின் பாதுகாப்பிற்காக இரயில்வேயில் குற்றங்களைத் தடுத்துக் கண்டறிந்து, சட்டம் ஒழுங்கைப் பராமரிக்கிறது. சென்னை, திருச்சிராப்பள்ளி என இரண்டு இரயில்வே காவல் மாவட்டங்கள் உள்ளன.',
  'Has four subdivisions: Chennai Egmore, Central Chennai, Coimbatore and Salem.':
    'சென்னை எழும்பூர், சென்னை சென்ட்ரல், கோயம்புத்தூர், சேலம் என நான்கு உட்கோட்டங்களைக் கொண்டது.',
  'Established in 1932. It has three subdivisions: Tiruchirappalli, Madurai and Tirunelveli.':
    '1932-இல் நிறுவப்பட்டது. திருச்சிராப்பள்ளி, மதுரை, திருநெல்வேலி என மூன்று உட்கோட்டங்களைக் கொண்டது.',
  'Constituted in 1993 to keep armed extremists out of forest areas, secure forest regions and handle special situations that need expert intervention.':
    'வனப்பகுதிகளில் ஆயுதமேந்திய தீவிரவாதிகளின் ஊடுருவலைத் தடுக்கவும், வனப்பகுதிகளைப் பாதுகாக்கவும், சிறப்புச் சூழல்களைக் கையாளவும் 1993-இல் அமைக்கப்பட்டது.',
  'Controls the Tamil Nadu Commando Force, the Tamil Nadu Commando School and the Tamil Nadu Disaster Response Force.':
    'தமிழ்நாடு கமாண்டோ படை, தமிழ்நாடு கமாண்டோ பள்ளி, தமிழ்நாடு பேரிடர் மீட்புப் படை ஆகியவை இதன் கட்டுப்பாட்டில் இயங்குகின்றன.',
  'Set up under the Tamil Nadu Home Guards Act and Rules, 1963. It helps the police with law and order, traffic, first aid, and flood and disaster relief.':
    'தமிழ்நாடு ஊர்க்காவல் படைச் சட்டம் மற்றும் விதிகள், 1963-இன் கீழ் நிறுவப்பட்ட படை. சட்டம் ஒழுங்கு, போக்குவரத்து, முதலுதவி, வெள்ளம் மற்றும் பேரிடர் நிவாரணப் பணிகளில் காவல்துறைக்கு உதவுகிறது.',
  'Established in 1972 to prevent atrocities against Scheduled Castes and Scheduled Tribes and to promote social harmony.':
    'பட்டியல் சாதியினர் மற்றும் பழங்குடியினருக்கு எதிரான வன்கொடுமைகளைத் தடுக்கவும் சமூக நல்லிணக்கத்தை வளர்க்கவும் 1972-இல் நிறுவப்பட்டது.',
  'Formed in 2005 as the State Traffic Planning Cell to reduce road accidents and improve road safety; later renamed.':
    'சாலை விபத்துகளைக் குறைக்கவும் சாலைப் பாதுகாப்பை மேம்படுத்தவும் 2005-இல் மாநிலப் போக்குவரத்துத் திட்டமிடல் பிரிவாக உருவாக்கப்பட்டது; பின்னர் பெயர் மாற்றப்பட்டது.',
  'Improves the crime records system. It consists of the Police Computer Wing, Finger Print Bureau, Modus Operandi Bureau and Statistical Cell.':
    'குற்றப் பதிவேட்டு முறையை மேம்படுத்துகிறது. காவல் கணினிப் பிரிவு, விரல்ரேகைப் பிரிவு, குற்றச் செயல்முறைப் பிரிவு, புள்ளியியல் பிரிவு ஆகியவற்றைக் கொண்டது.',
  'Constituted in 1971 to computerise crime and criminal records. It is the nodal agency for the Crime and Criminal Tracking Network and Systems (CCTNS).':
    'குற்றம் மற்றும் குற்றவாளிகள் பதிவேடுகளைக் கணினிமயமாக்க 1971-இல் அமைக்கப்பட்டது. குற்றம் மற்றும் குற்றவாளிகள் கண்காணிப்பு வலையமைப்பிற்கான (CCTNS) முதன்மை முகமை.',
  'Trains police officers of the rank of Sub-Inspector and above on a 129-acre campus at Oonamancherry, Vandalur. Training began there on 15 March 2008.':
    'வண்டலூர் ஊனமாஞ்சேரியில் 129 ஏக்கர் வளாகத்தில், உதவி ஆய்வாளர் மற்றும் அதற்கு மேற்பட்ட நிலை அதிகாரிகளுக்குப் பயிற்சி அளிக்கிறது. பயிற்சிகள் 15 மார்ச் 2008-இல் தொடங்கின.',
  'A Government company established in 1981 to build housing for police personnel. It now also builds for the police, fire, prisons and forensic departments, among others.':
    'காவலர்களுக்கு வீடுகள் கட்ட 1981-இல் நிறுவப்பட்ட அரசு நிறுவனம். தற்போது காவல், தீயணைப்பு, சிறை, தடய அறிவியல் உள்ளிட்ட துறைகளுக்கும் கட்டடங்கள் கட்டுகிறது.',
  'Follows up important police cases before the Madras High Court, its Madurai Bench and the Supreme Court.':
    'சென்னை உயர் நீதிமன்றம், அதன் மதுரைக் கிளை மற்றும் உச்ச நீதிமன்றத்தில் உள்ள முக்கியக் காவல்துறை வழக்குகளைப் பின்தொடர்கிறது.',
  'Headed by the Commissioner of Police, assisted by 5 Additional, 8 Joint and 31 Deputy Commissioners.':
    'காவல் ஆணையர் தலைமையில் இயங்குகிறது; 5 கூடுதல், 8 இணை மற்றும் 31 துணை ஆணையர்கள் உதவுகின்றனர்.',
  'Formed when the erstwhile Greater Chennai Police was split into three commissionerates.':
    'முந்தைய பெருநகர சென்னைக் காவல்துறை மூன்று ஆணையரகங்களாகப் பிரிக்கப்பட்டபோது உருவாக்கப்பட்டது.',
  'Formed when the Greater Chennai Police was split into three, with some stations added from Tiruvallur district.':
    'பெருநகர சென்னைக் காவல்துறை மூன்றாகப் பிரிக்கப்பட்டு, திருவள்ளூர் மாவட்டத்தின் சில நிலையங்களும் சேர்க்கப்பட்டு உருவாக்கப்பட்டது.',
  // ── Full structure of posts (public contact pages) ──
  'Open a zone to see its ranges, a range to see its districts, and a district to see its sub-divisions. Station counts are the stations on NammaTN mapped to each district.':
    'ஒரு மண்டலத்தைத் திறந்தால் அதன் சரகங்களும், சரகத்தைத் திறந்தால் மாவட்டங்களும், மாவட்டத்தைத் திறந்தால் உட்கோட்டங்களும் தெரியும். நிலைய எண்ணிக்கை என்பது NammaTN-இல் ஒவ்வொரு மாவட்டத்துடனும் இணைக்கப்பட்ட நிலையங்கள்.',
  'Sub-divisions, their officers and vacancies are as each district’s contact page on police.tn.gov.in lists them, so their number can differ from the note’s 277.':
    'உட்கோட்டங்கள், அவற்றின் அதிகாரிகள், காலியிடங்கள் ஆகியவை police.tn.gov.in-இல் ஒவ்வொரு மாவட்டத்தின் தொடர்புப் பக்கம் பட்டியலிடும்படியே காட்டப்படுகின்றன; எனவே அவற்றின் எண்ணிக்கை குறிப்பின் 277-இலிருந்து மாறுபடலாம்.',
  'Full structure of posts': 'பதவிகளின் முழு அமைப்பு',
  'Posts in this unit': 'இந்தப் பிரிவின் பதவிகள்',
  'Command posts': 'தலைமைப் பதவிகள்',
  'Vacant': 'காலியிடம்',
  'Not named': 'பெயர் குறிப்பிடப்படவில்லை',
  'Officer': 'அதிகாரி',
  'Stations by Deputy Commissioner': 'துணை ஆணையர் வாரியாக நிலையங்கள்',
  'Officer in charge': 'பொறுப்பு அதிகாரி',
  'No officer in charge listed': 'பொறுப்பு அதிகாரி பட்டியலிடப்படவில்லை',
  'Sub-division': 'உட்கோட்டம்',
  'Sub-divisions': 'உட்கோட்டங்கள்',
  'Special wing': 'சிறப்புப் பிரிவு',
  'Special wings': 'சிறப்புப் பிரிவுகள்',
  'station': 'நிலையம்',
  'stations': 'நிலையங்கள்',
  'police stations': 'காவல் நிலையங்கள்',
  'posts listed': 'பதவிகள் பட்டியலிடப்பட்டுள்ளன',
  'vacant': 'காலி',
  '{n} sub-divisions': '{n} உட்கோட்டங்கள்',
  '{n} police stations': '{n} காவல் நிலையங்கள்',
  'police.tn.gov.in lists this post as vacant.': 'இந்தப் பதவி காலியாக உள்ளதாக police.tn.gov.in குறிப்பிடுகிறது.',
  'The official page lists no police station under this post.': 'இந்தப் பதவியின் கீழ் அதிகாரப்பூர்வ பக்கம் எந்தக் காவல் நிலையத்தையும் பட்டியலிடவில்லை.',
  'Posts, vacancies and sub-divisions as the official contact page lists them. “Not named” means the page leaves the name blank.':
    'பதவிகள், காலியிடங்கள், உட்கோட்டங்கள் ஆகியவை அதிகாரப்பூர்வ தொடர்புப் பக்கம் பட்டியலிடும்படியே காட்டப்படுகின்றன. “பெயர் குறிப்பிடப்படவில்லை” என்றால் அந்தப் பக்கம் பெயரைக் காலியாக விட்டுள்ளது.',
  // ── Officers the public contact pages list ──
  'Designations are shown as police.tn.gov.in words them.': 'பதவிப் பெயர்கள் police.tn.gov.in குறிப்பிடும் வடிவிலேயே காட்டப்படுகின்றன.',
  'The officer police.tn.gov.in lists for this post on its public contact pages.': 'police.tn.gov.in-இன் பொதுத் தொடர்புப் பக்கங்களில் இந்தப் பதவிக்குப் பட்டியலிடப்பட்டுள்ள அதிகாரி.',
  'The senior-most officer police.tn.gov.in lists for this unit. The Policy Note gives a different rank for the head post.': 'இந்தப் பிரிவுக்கு police.tn.gov.in பட்டியலிடும் மிக மூத்த அதிகாரி. தலைமைப் பதவிக்குக் கொள்கை விளக்கக் குறிப்பு வேறொரு பதவிநிலையைக் குறிப்பிடுகிறது.',
  // ── Undated directory holder (tn.gov.in HOD directory) ──
  'Posting date not published': 'பணியேற்ற தேதி வெளியிடப்படவில்லை',
  'posting date not published': 'பணியேற்ற தேதி வெளியிடப்படவில்லை',
  'Read on': 'படித்த நாள்',
  'read on': 'படித்த நாள்',
  'Listed in the official directory linked here, which does not publish when the officer took up the post. The date shown is when NammaTN last read it.':
    'இங்கு இணைக்கப்பட்ட அதிகாரப்பூர்வ அடைவில் பட்டியலிடப்பட்டவர்; அதிகாரி பதவியேற்ற தேதியை அந்த அடைவு வெளியிடவில்லை. காட்டப்படும் தேதி NammaTN அதைக் கடைசியாகப் படித்த நாள்.',
  // ── Kinds ──
  'State headquarters': 'மாநிலத் தலைமையகம்',
  'Wing': 'பிரிவு',
  'Sub-wing': 'உட்பிரிவு',
  'Zone': 'மண்டலம்',
  'Range': 'சரகம்',
  'Police district': 'காவல் மாவட்டம்',
  'Commissionerate': 'ஆணையரகம்',
  'Law and Order district': 'சட்டம் ஒழுங்கு மாவட்டம்',
  'Railway police district': 'ரயில்வே காவல் மாவட்டம்',
  'Unit': 'அலகு',
  // ── Chart groups ──
  'Law & Order': 'சட்டம் & ஒழுங்கு',
  'Intelligence': 'உளவுத்துறை',
  'Crime': 'குற்றம்',
  'Field': 'களப் பிரிவுகள்',
  'Other Units': 'பிற பிரிவுகள்',
  'Training': 'பயிற்சி',
  'Board / Corporation': 'வாரியம் / கழகம்',
  'Police Head Quarters': 'காவல்துறைத் தலைமையகம்',
  // ── Rank titles (dataset) ──
  'Director General of Police / Head of Police Force': 'காவல்துறை தலைமை இயக்குநர் / காவல் படைத் தலைவர்',
  'Director General of Police': 'காவல்துறை தலைமை இயக்குநர்',
  'Director General of Police (Training)': 'காவல்துறை தலைமை இயக்குநர் (பயிற்சி)',
  'Director General of Police / Additional Director General of Police': 'காவல்துறை தலைமை இயக்குநர் / கூடுதல் தலைமை இயக்குநர்',
  'Director General of Police / Chairman and Managing Director': 'காவல்துறை தலைமை இயக்குநர் / தலைவர் மற்றும் நிர்வாக இயக்குநர்',
  'Director / Additional Director General of Police': 'இயக்குநர் / காவல்துறை கூடுதல் தலைமை இயக்குநர்',
  'Additional Director General of Police': 'காவல்துறை கூடுதல் தலைமை இயக்குநர்',
  'Additional Director General of Police (Operations)': 'காவல்துறை கூடுதல் தலைமை இயக்குநர் (செயல்பாடுகள்)',
  'Additional Director General of Police, Armed Police': 'காவல்துறை கூடுதல் தலைமை இயக்குநர், ஆயுதப்படை',
  'Additional Director (Inspector General of Police rank)': 'கூடுதல் இயக்குநர் (காவல்துறைத் தலைவர் நிலை)',
  'Inspector General of Police': 'காவல்துறைத் தலைவர்',
  'Inspector General of Police (Crime)': 'காவல்துறைத் தலைவர் (குற்றம்)',
  'Inspector General of Police (Intelligence)': 'காவல்துறைத் தலைவர் (உளவுத்துறை)',
  'Inspector General of Police (Training)': 'காவல்துறைத் தலைவர் (பயிற்சி)',
  'Deputy Inspector General of Police': 'காவல்துறைத் துணைத் தலைவர்',
  'Deputy Inspector General of Police (Enforcement)': 'காவல்துறைத் துணைத் தலைவர் (அமலாக்கம்)',
  'Deputy Inspector General of Police (Training)': 'காவல்துறைத் துணைத் தலைவர் (பயிற்சி)',
  'Superintendent of Police': 'காவல் கண்காணிப்பாளர்',
  'Assistant Inspector General of Police (Superintendent of Police rank)': 'உதவி காவல்துறைத் தலைவர் (காவல் கண்காணிப்பாளர் நிலை)',
  'Additional Superintendent of Police': 'கூடுதல் காவல் கண்காணிப்பாளர்',
  'Deputy Superintendent of Police': 'காவல் துணைக் கண்காணிப்பாளர்',
  'Deputy Director (Superintendent of Police rank)': 'துணை இயக்குநர் (காவல் கண்காணிப்பாளர் நிலை)',
  'Deputy Director (Technical)': 'துணை இயக்குநர் (தொழில்நுட்பம்)',
  'Inspector of Police': 'காவல் ஆய்வாளர்',
  'Sub-Inspector of Police': 'காவல் உதவி ஆய்வாளர்',
  'Sub-Inspector of Police (Technical)': 'காவல் உதவி ஆய்வாளர் (தொழில்நுட்பம்)',
  'Commissioner of Police': 'காவல் ஆணையர்',
  'Commissioner of Police (Additional Director General of Police cadre)': 'காவல் ஆணையர் (கூடுதல் தலைமை இயக்குநர் நிலை)',
  'Additional Commissioner of Police': 'கூடுதல் காவல் ஆணையர்',
  'Joint Commissioner of Police': 'இணை காவல் ஆணையர்',
  'Deputy Commissioner of Police': 'காவல் துணை ஆணையர்',
  'Additional Deputy Commissioner of Police': 'கூடுதல் காவல் துணை ஆணையர்',
  'Assistant Commissioner of Police': 'காவல் உதவி ஆணையர்',
  'Deputy Commissioner in Armed Reserve': 'ஆயுதப்படை துணை ஆணையர்',
  'Commandant': 'தளவாய்',
  'Commandant (TSP)': 'தளவாய் (TSP)',
  'Deputy Commandant': 'துணைத் தளவாய்',
  'Deputy Commandant (TSP)': 'துணைத் தளவாய் (TSP)',
  'Assistant Commandant': 'உதவித் தளவாய்',
  'Assistant Commandant (TSP)': 'உதவித் தளவாய் (TSP)',
  'Other Police Personnel': 'பிற காவல் பணியாளர்கள்',
  'Other police personnel': 'பிற காவல் பணியாளர்கள்',
  'Other ranks': 'பிற நிலைகள்',
  'Police personnel': 'காவல் பணியாளர்கள்',
  // ── Station types (dataset) ──
  'Law and Order police stations': 'சட்டம் ஒழுங்கு காவல் நிலையங்கள்',
  'All Women police stations': 'அனைத்து மகளிர் காவல் நிலையங்கள்',
  'Traffic and Investigation police stations': 'போக்குவரத்து மற்றும் புலனாய்வுக் காவல் நிலையங்கள்',
  'Railway police stations': 'ரயில்வே காவல் நிலையங்கள்',
  'Cyber Crime police stations': 'சைபர் குற்றக் காவல் நிலையங்கள்',
  'Cyber crime police stations': 'சைபர் குற்றக் காவல் நிலையங்கள்',
  'Law and Order outposts': 'சட்டம் ஒழுங்கு புறக்காவல் நிலையங்கள்',
  'Marine police stations (Coastal Security Group)': 'கடலோரக் காவல் நிலையங்கள் (கடலோரப் பாதுகாப்புக் குழு)',
  'Marine police stations': 'கடலோரக் காவல் நிலையங்கள்',
  "The note's total of 2,050 covers the first six rows (page 8); marine stations are counted separately under the Coastal Security Group (page 150).":
    'குறிப்பின் மொத்தம் 2,050 முதல் ஆறு வரிசைகளை உள்ளடக்கியது (பக்கம் 8); கடலோரக் காவல் நிலையங்கள் கடலோரப் பாதுகாப்புக் குழுவின் கீழ் தனியாகக் கணக்கிடப்படுகின்றன (பக்கம் 150).',
  // ── Published figures (dataset) ──
  'Ministerial staff': 'அமைச்சுப் பணியாளர்கள்',
  'Police sub-divisions (ASP/DSP)': 'காவல் உட்கோட்டங்கள் (ASP/DSP)',
  'Police sub-divisions': 'காவல் உட்கோட்டங்கள்',
  'Women police officers and personnel (actual)': 'பெண் காவல் அதிகாரிகள் மற்றும் பணியாளர்கள் (தற்போதைய)',
  'Traffic police stations': 'போக்குவரத்துக் காவல் நிலையங்கள்',
  'Specialised units': 'சிறப்புப் பிரிவுகள்',
  'Population served': 'சேவை பெறும் மக்கள்தொகை',
  'nearly 72 lakh': 'சுமார் 72 லட்சம்',
  'Zonal cyber crime police stations': 'மண்டல சைபர் குற்றக் காவல் நிலையங்கள்',
  'Formed by': 'உருவாக்கம்',
  'trifurcating the erstwhile Greater Chennai Police': 'முந்தைய பெருநகர சென்னை காவல்துறையை மூன்றாகப் பிரித்து',
  'Law and Order districts': 'சட்டம் ஒழுங்கு மாவட்டங்கள்',
  'Armed Reserve unit': 'ஆயுதப்படை அலகு',
  'Police officers / personnel on other duty': 'பிற பணியில் உள்ள காவல் அதிகாரிகள் / பணியாளர்கள்',
  'Police officers / personnel': 'காவல் அதிகாரிகள் / பணியாளர்கள்',
  'Detachments': 'பிரிவுகள் (detachments)',
  'Organised Crime Units': 'திட்டமிட்ட குற்றத் தடுப்புப் பிரிவுகள்',
  'Counter Currency Units': 'கள்ள நோட்டுத் தடுப்புப் பிரிவுகள்',
  'Headquarters sanctioned strength': 'தலைமையக அனுமதிக்கப்பட்ட பணியிடங்கள்',
  'Functional zones': 'செயல்பாட்டு மண்டலங்கள்',
  'Units': 'அலகுகள்',
  'ANTF police stations ordered': 'ஆணையிடப்பட்ட ANTF காவல் நிலையங்கள்',
  'Posts sanctioned': 'அனுமதிக்கப்பட்ட பணியிடங்கள் (ANTF)',
  'Battalions': 'படைப்பிரிவுகள்',
  'Sub-divisions (DSP)': 'உட்கோட்டங்கள் (DSP)',
  'Outposts': 'புறக்காவல் நிலையங்கள்',
  'Police circles': 'காவல் வட்டங்கள்',
  'Mobile railway police stations': 'நடமாடும் ரயில்வே காவல் நிலையங்கள்',
  'Zonal offices': 'மண்டல அலுவலகங்கள்',
  'Unit offices': 'அலகு அலுவலகங்கள்',
  'Check posts': 'சோதனைச் சாவடிகள்',
  'Jetties': 'படகுத் துறைகள்',
  'Home Guards sanctioned (men)': 'ஊர்க்காவல் படை அனுமதி (ஆண்கள்)',
  'Home Guards sanctioned (women)': 'ஊர்க்காவல் படை அனுமதி (பெண்கள்)',
  'Home Guards sanctioned (transgender)': 'ஊர்க்காவல் படை அனுமதி (திருநங்கையர்)',
  'SJ&HR units in districts and commissionerates': 'மாவட்டங்கள் மற்றும் ஆணையரகங்களில் SJ&HR அலகுகள்',
  'Permanent Police Training Schools': 'நிரந்தரக் காவல் பயிற்சிப் பள்ளிகள்',
  'Circle offices': 'வட்ட அலுவலகங்கள்',
  'Divisional offices': 'கோட்ட அலுவலகங்கள்',
  'Staff strength': 'பணியாளர் எண்ணிக்கை',
  'Tamil Nadu Government Gazette, 11 June 2025': 'தமிழ்நாடு அரசிதழ், 11 ஜூன் 2025',
  'Tamil Nadu Police (Reforms) Act, 2013': 'தமிழ்நாடு காவல்துறை (சீர்திருத்தங்கள்) சட்டம், 2013',
  'Tamil Nadu Police Welfare Canteen': 'தமிழ்நாடு காவலர் நலன் அங்காடி',
  'Additional Director General of Police (Administration)': 'காவல்துறை கூடுதல் தலைமை இயக்குநர் (நிர்வாகம்)',
  'Inspector General of Police (Administration)': 'காவல்துறைத் தலைவர் (நிர்வாகம்)',
  'Deputy Inspector General of Police (Administration)': 'காவல்துறைத் துணைத் தலைவர் (நிர்வாகம்)',
  'Additional Director General of Police (Headquarters)': 'காவல்துறை கூடுதல் தலைமை இயக்குநர் (தலைமையகம்)',
  'Inspector General of Police (Headquarters)': 'காவல்துறைத் தலைவர் (தலைமையகம்)',
  'Deputy Inspector General of Police (Headquarters)': 'காவல்துறைத் துணைத் தலைவர் (தலைமையகம்)',
  'Additional Director General of Police (Welfare)': 'காவல்துறை கூடுதல் தலைமை இயக்குநர் (நலன்)',
  'Inspector General of Police (Modernisation)': 'காவல்துறைத் தலைவர் (நவீனமயமாக்கல்)',
  'Superintendent of Police (Q Branch CID)': 'காவல் கண்காணிப்பாளர் (கியூ பிரிவு சி.ஐ.டி.)',
  'Superintendent of Police (Finger Print)': 'காவல் கண்காணிப்பாளர் (கைரேகை)',
  'Sub-Inspector of Police (including Technical)': 'காவல் உதவி ஆய்வாளர் (தொழில்நுட்பப் பணியிடங்கள் உட்பட)',
  'Inspector of Police (Training)': 'காவல் ஆய்வாளர் (பயிற்சி)',
  'Head Constable': 'தலைமைக் காவலர்',
  'Police Constable': 'காவலர்',
  'Detachments designated as police stations': 'காவல் நிலையங்களாக அறிவிக்கப்பட்ட அலகுகள்',
  'Special Intelligence Units': 'சிறப்பு உளவுப் பிரிவுகள்',
  'Criminal profiles recorded in OASIS': 'OASIS-இல் பதிவான குற்றவாளி விவரத் தொகுப்புகள்',
  'Cases recorded in OASIS': 'OASIS-இல் பதிவான வழக்குகள்',
  'Life-threat alerts issued, Jan–Jul 2026': 'விடுக்கப்பட்ட உயிருக்கு ஆபத்து குறித்த எச்சரிக்கைகள், ஜன–ஜூலை 2026',
  'Helpline calls received': 'உதவிச் சேவைக்கு வந்த அழைப்புகள்',
  'Helpline calls recorded as complaints': 'புகார்களாகப் பதிவான உதவிச் சேவை அழைப்புகள்',
  'Student interns, Jan–Jul 2026': 'உள்ளகப் பயிற்சி பெற்ற மாணவர்கள், ஜன–ஜூலை 2026',
  'Colleges represented, Jan–Jul 2026': 'உள்ளகப் பயிற்சி மாணவர்கள் வந்த கல்லூரிகள், ஜன–ஜூலை 2026',
  'Personnel attending capacity-building courses': 'திறன் மேம்பாட்டுப் பயிற்சியில் பங்கேற்ற பணியாளர்கள்',
  'Training centres': 'பயிற்சி மையங்கள்',
  'Personnel trained in annual calendar courses': 'ஆண்டுப் பயிற்சித் திட்டத்தில் பயிற்சி பெற்ற பணியாளர்கள்',
  'Personnel trained in ad hoc courses': 'தேவைக்கேற்ப நடத்தப்பட்ட பயிற்சிகளைப் பெற்ற பணியாளர்கள்',
  'Personnel attending disaster management courses': 'பேரிடர் மேலாண்மைப் பயிற்சியில் பங்கேற்ற பணியாளர்கள்',
  'Community awareness programmes': 'சமூக விழிப்புணர்வு நிகழ்ச்சிகள்',
  'Community awareness participants': 'சமூக விழிப்புணர்வு நிகழ்ச்சிகளில் பங்கேற்றோர்',
  'Volunteers trained in 2026': '2026-இல் பயிற்சி பெற்ற தன்னார்வலர்கள்',
  'Single Digit Finger Print Bureaux': 'ஒற்றை விரல் கைரேகைப் பிரிவுகள்',
  'Special unit at the Economic Offences Wing': 'பொருளாதாரக் குற்றப் பிரிவின் சிறப்பு அலகு',
  'Crime scenes examined, Jan–Jul 2026': 'ஆய்வு செய்யப்பட்ட குற்ற இடங்கள், ஜன–ஜூலை 2026',
  'Cases with a fingerprint match, Jan–Jul 2026': 'கைரேகை பொருந்திய வழக்குகள், ஜன–ஜூலை 2026',
  'Cases matched through NAFIS, Jan–Jul 2026': 'NAFIS மூலம் கைரேகை பொருந்திய வழக்குகள், ஜன–ஜூலை 2026',
  'Cases matched manually, Jan–Jul 2026': 'கைமுறையில் கைரேகை பொருந்திய வழக்குகள், ஜன–ஜூலை 2026',
  // ── Unit summaries (dataset) ──
  'Functions under the Home Department. The DGP/HoPF supervises and directs all police activities across the State.':
    'உள்துறையின் கீழ் செயல்படுகிறது. DGP/HoPF மாநிலம் முழுவதும் அனைத்துக் காவல் பணிகளையும் மேற்பார்வையிட்டு வழிநடத்துகிறார்.',
  'Shown on Chart I beside Law & Order, with four branches. Its head is not stated in the note.':
    'வரைபடம் I-இல் சட்டம் & ஒழுங்குக்கு அருகில் நான்கு கிளைகளுடன் காட்டப்பட்டுள்ளது. அதன் தலைவர் குறிப்பில் குறிப்பிடப்படவில்லை.',
  'Redresses the grievances of Non-Resident Tamils and their families.': 'வெளிநாடு வாழ் தமிழர்கள் மற்றும் அவர்களின் குடும்பங்களின் குறைகளைத் தீர்க்கிறது.',
  'Runs the official Tamil Nadu Police social media accounts.': 'தமிழ்நாடு காவல்துறையின் அதிகாரப்பூர்வ சமூக ஊடகக் கணக்குகளை நடத்துகிறது.',
  'Five functional zones (Headquarters Chennai, North, South, West, Central), each headed by a Superintendent of Police, under one ADGP and one IGP.':
    'ஐந்து செயல்பாட்டு மண்டலங்கள் (தலைமையகம் சென்னை, வடக்கு, தெற்கு, மேற்கு, மத்திய), ஒவ்வொன்றும் ஒரு காவல் கண்காணிப்பாளர் தலைமையில், ஒரு ADGP மற்றும் ஒரு IGP-யின் கீழ்.',
  'Formed in 2022 by merging the Prohibition Enforcement Wing units with NIB-CID.': '2022-இல் மதுவிலக்கு அமலாக்கப் பிரிவு அலகுகளை NIB-CID-உடன் இணைத்து உருவாக்கப்பட்டது.',
  'New. Ordered by G.O. (Ms.) No.29, Home, Prohibition & Excise Department, dated 10.05.2026: 65 dedicated ANTF police stations (one in each of the 37 districts, 28 in cities). Units work under district SPs and city Commissioners.':
    'புதியது. உள்துறை, மதுவிலக்கு & ஆயத்தீர்வைத் துறை அ.ஆ. (நிலை) எண் 29, நாள் 10.05.2026: 65 தனி ANTF காவல் நிலையங்கள் (37 மாவட்டங்களில் தலா ஒன்று, நகரங்களில் 28). அலகுகள் மாவட்ட SP-கள் மற்றும் நகர ஆணையர்களின் கீழ் செயல்படும்.',
  'Notified as police stations under the Tamil Nadu Prohibition Act, 1937; supervised by DSPs in districts and ACPs in cities.':
    'தமிழ்நாடு மதுவிலக்குச் சட்டம், 1937-இன் கீழ் காவல் நிலையங்களாக அறிவிக்கப்பட்டவை; மாவட்டங்களில் DSP-களும் நகரங்களில் ACP-களும் மேற்பார்வையிடுகின்றனர்.',
  'Established in 1983 under CB-CID; now an independent unit.': '1983-இல் CB-CID-இன் கீழ் நிறுவப்பட்டது; இப்போது தனி அலகு.',
  'One Superintendent of Police in each of four zones: Chennai, Coimbatore, Tiruchirappalli and Madurai.':
    'சென்னை, கோயம்புத்தூர், திருச்சிராப்பள்ளி, மதுரை ஆகிய நான்கு மண்டலங்களில் தலா ஒரு காவல் கண்காணிப்பாளர்.',
  'All Women Police Stations, Anti-Human Trafficking Units, Investigation Units for Crimes against Women, Special Juvenile Police Units, Child Welfare Police Officers and Anti-Child Trafficking Units work under this wing. One Additional SP in each district.':
    'அனைத்து மகளிர் காவல் நிலையங்கள், ஆள் கடத்தல் தடுப்பு அலகுகள், பெண்களுக்கு எதிரான குற்றப் புலனாய்வு அலகுகள், சிறப்பு சிறார் காவல் அலகுகள், குழந்தைகள் நலக் காவல் அதிகாரிகள், குழந்தைக் கடத்தல் தடுப்பு அலகுகள் இந்தப் பிரிவின் கீழ் செயல்படுகின்றன. ஒவ்வொரு மாவட்டத்திலும் ஒரு கூடுதல் SP.',
  'New. A statewide task force for the safety of women and children.': 'புதியது. பெண்கள் மற்றும் குழந்தைகளின் பாதுகாப்புக்கான மாநிலம் தழுவிய சிறப்புப் படை.',
  'One DIG at Chennai and one SP each at Nagapattinam and Ramanathapuram.': 'சென்னையில் ஒரு DIG, நாகப்பட்டினம் மற்றும் ராமநாதபுரத்தில் தலா ஒரு SP.',
  'The Police Radio Branch, established in 1948, now known as Technical Services.': '1948-இல் நிறுவப்பட்ட காவல் வானொலிக் கிளை, இப்போது தொழில்நுட்பச் சேவைகள் என அழைக்கப்படுகிறது.',
  'At Oonamancherry, Vandaloor. Eight permanent Police Training Schools.': 'ஊனமாஞ்சேரி, வண்டலூரில். எட்டு நிரந்தரக் காவல் பயிற்சிப் பள்ளிகள்.',
  'Established in 1991; recruits for Police, Prisons and Fire & Rescue Services.': '1991-இல் நிறுவப்பட்டது; காவல், சிறை மற்றும் தீயணைப்பு & மீட்புப் பணிகளுக்கு ஆள் சேர்க்கிறது.',
  'The Administration branch is part of Police Head Quarters. Its Additional Director General of Police serves on the Police Establishment Board, which recommends promotions, transfers and postings.':
    'நிர்வாகப் பிரிவு காவல்துறைத் தலைமையகத்தின் ஓர் அங்கம். இதன் காவல்துறை கூடுதல் தலைமை இயக்குநர், பதவி உயர்வுகள், பணியிட மாற்றங்கள் மற்றும் பணியமர்த்தல்களைப் பரிந்துரைக்கும் காவல்துறைப் பணியமைப்பு வாரியத்தில் உறுப்பினராக உள்ளார்.',
  'The Head Quarters branch is part of Police Head Quarters. Its Additional Director General of Police is one of the officers named in law as members of the Police Establishment Board.':
    'தலைமையகப் பிரிவு காவல்துறைத் தலைமையகத்தின் ஓர் அங்கம். இதன் காவல்துறை கூடுதல் தலைமை இயக்குநர், காவல்துறைப் பணியமைப்பு வாரிய உறுப்பினராகச் சட்டத்தில் குறிப்பிடப்பட்ட அதிகாரிகளில் ஒருவர்.',
  'The Welfare branch is part of Police Head Quarters. Police welfare programmes support personnel and their families through services such as subsidised education, healthcare and housing. The department also provides welfare canteens.':
    'நலன்புரிப் பிரிவு காவல்துறைத் தலைமையகத்தின் ஓர் அங்கம். காவல் பணியாளர்களுக்கும் அவர்களது குடும்பங்களுக்கும் கல்வி, மருத்துவம், வீட்டு வசதி போன்ற சேவைகள் மானியத்துடன் வழங்கப்படுகின்றன. காவல்துறை நலன் அங்காடிகளையும் நடத்துகிறது.',
  'The Modernisation branch is part of Police Head Quarters. The Policy Note describes upgrades to police equipment and communications through a joint State and Central Government scheme and state-funded projects.':
    'நவீனமயமாக்கல் பிரிவு காவல்துறைத் தலைமையகத்தின் ஓர் அங்கம். மாநில மற்றும் மத்திய அரசுகளின் கூட்டுத் திட்டம் மற்றும் மாநில அரசு நிதியளிக்கும் திட்டங்கள் மூலம் காவல்துறை உபகரணங்களும் தகவல்தொடர்பு வசதிகளும் மேம்படுத்தப்படுவதாகக் கொள்கைக் குறிப்பு தெரிவிக்கிறது.',
  'Avadi is one of two Law and Order districts under the Avadi Police Commissionerate. The other district is Red Hills (Sengunram).':
    'ஆவடி காவல் ஆணையரகத்தின் கீழுள்ள இரண்டு சட்டம் ஒழுங்கு மாவட்டங்களில் ஆவடியும் ஒன்று. மற்றொரு மாவட்டம் செங்குன்றம் (ரெட் ஹில்ஸ்).',
  'Red Hills (Sengunram) is one of two Law and Order districts under the Avadi Police Commissionerate. The other district is Avadi.':
    'ஆவடி காவல் ஆணையரகத்தின் கீழுள்ள இரண்டு சட்டம் ஒழுங்கு மாவட்டங்களில் செங்குன்றமும் (ரெட் ஹில்ஸ்) ஒன்று. மற்றொரு மாவட்டம் ஆவடி.',
  'Originally formed to monitor Naxalite activity, the unit took the name Q Branch CID in 1976. It gained investigative powers in 1993 and registers and investigates cases through its detachments.':
    'நக்சலைட் நடவடிக்கைகளைக் கண்காணிக்க உருவாக்கப்பட்ட இந்தப் பிரிவு 1976-இல் கியூ பிரிவு சி.ஐ.டி. எனப் பெயர் பெற்றது. 1993-இல் புலனாய்வு அதிகாரம் பெற்றது. இதன் அலகுகள் வழக்குகளைப் பதிவு செய்து விசாரிக்கின்றன.',
  'Formed in 1998, the Special Division gathers intelligence on religious extremist and terrorist groups to help prevent incidents and maintain communal harmony.':
    '1998-இல் உருவாக்கப்பட்ட சிறப்புப் பிரிவு, அசம்பாவிதங்களைத் தடுக்கவும் சமூக நல்லிணக்கத்தைப் பேணவும் மதத் தீவிரவாத மற்றும் பயங்கரவாத அமைப்புகள் குறித்த உளவுத் தகவல்களைச் சேகரிக்கிறது.',
  'Formed in 2010, the unit gathers intelligence on organised crime and gangs. It alerts local police to threats and offences including trafficking, money laundering and counterfeiting.':
    '2010-இல் உருவாக்கப்பட்ட இந்தப் பிரிவு, திட்டமிட்ட குற்றங்கள் மற்றும் குற்றக் கும்பல்கள் குறித்த உளவுத் தகவல்களைச் சேகரிக்கிறது. கடத்தல், சட்டவிரோதப் பணப் பரிவர்த்தனை, கள்ளநோட்டுப் புழக்கம் உள்ளிட்ட குற்றங்கள் மற்றும் அச்சுறுத்தல்கள் குறித்து உள்ளூர்க் காவல்துறைக்கு எச்சரிக்கை அளிக்கிறது.',
  'The centre operates the statewide cyber crime helpline around the clock. It helps trace lost or stolen phones, coordinates action against unlawful online activity and maintains a cyber forensics laboratory.':
    'மாநில அளவிலான சைபர் குற்ற உதவிச் சேவையை இந்த மையம் 24 மணி நேரமும் இயக்குகிறது. தொலைந்த அல்லது திருடப்பட்ட கைப்பேசிகளைக் கண்டறிய உதவுகிறது. சட்டவிரோத இணையச் செயல்பாடுகளுக்கு எதிரான நடவடிக்கைகளை ஒருங்கிணைப்பதுடன் சைபர் தடயவியல் ஆய்வகத்தையும் பராமரிக்கிறது.',
  'Based at Cyber Crime Wing headquarters in Chennai, the centre investigates complex and significant cyber crime cases, including cases that span multiple police jurisdictions or require coordination with other states or countries.':
    'சென்னையில் உள்ள சைபர் குற்றப் பிரிவின் தலைமையகத்தில் இந்த மையம் செயல்படுகிறது. பல காவல் எல்லைகளுக்கு உட்பட்டவை அல்லது பிற மாநிலங்களுடனும் நாடுகளுடனும் ஒருங்கிணைப்பு தேவைப்படுபவை உள்ளிட்ட சிக்கலான, முக்கியமான சைபர் குற்ற வழக்குகளை விசாரிக்கிறது.',
  'Cyber Arangam raises public awareness of cyber crime and the cyber crime helpline. It trains officers in cyber crime and law and order police stations to handle cyber offences.':
    'சைபர் குற்றங்கள் மற்றும் சைபர் குற்ற உதவிச் சேவை குறித்து சைபர் அரங்கம் பொதுமக்களிடம் விழிப்புணர்வு ஏற்படுத்துகிறது. சைபர் குற்றங்களைக் கையாள சைபர் குற்றக் காவல் நிலையங்கள் மற்றும் சட்டம் ஒழுங்கு காவல் நிலையங்களில் பணியாற்றும் காவலர்களுக்குப் பயிற்சி அளிக்கிறது.',
  'The force operates under the Operations Wing. It responds to terrorism and hijacking incidents and provides security during visits by dignitaries and at major events.':
    'இந்தப் படை செயல்பாடுகள் பிரிவின் கீழ் இயங்குகிறது. பயங்கரவாதம் மற்றும் வாகனக் கடத்தல் சம்பவங்களை எதிர்கொள்வதுடன், முக்கியப் பிரமுகர்களின் வருகைகளிலும் பெரிய நிகழ்ச்சிகளிலும் பாதுகாப்புப் பணிகளை மேற்கொள்கிறது.',
  'The school operates under the Operations Wing and provides specialised training for police personnel through five training centres.':
    'இந்தப் பள்ளி செயல்பாடுகள் பிரிவின் கீழ் இயங்குகிறது. ஐந்து பயிற்சி மையங்கள் மூலம் காவல் பணியாளர்களுக்குச் சிறப்புப் பயிற்சி அளிக்கிறது.',
  'The force operates under the Operations Wing. It carries out disaster preparedness and response duties and provides community awareness programmes and training for volunteers.':
    'இந்தப் படை செயல்பாடுகள் பிரிவின் கீழ் இயங்குகிறது. பேரிடர் முன்னெச்சரிக்கை மற்றும் மீட்புப் பணிகளை மேற்கொள்வதுடன், பொதுமக்களுக்கான விழிப்புணர்வு நிகழ்ச்சிகளையும் தன்னார்வலர்களுக்கான பயிற்சிகளையும் நடத்துகிறது.',
  'Established in 1895, the bureau supports investigations through fingerprint examination. Its single-digit fingerprint units collect prints at crime scenes and compare them with records, including the national fingerprint database.':
    '1895-இல் நிறுவப்பட்ட இந்தப் பிரிவு, கைரேகைப் பரிசோதனை மூலம் புலனாய்வுக்கு உதவுகிறது. அதன் ஒற்றை விரல் கைரேகைப் பிரிவுகள் குற்றம் நடந்த இடங்களிலிருந்து கைரேகைகளைச் சேகரித்து, தேசியக் கைரேகைத் தரவுத்தளம் உள்ளிட்ட பதிவுகளுடன் ஒப்பிடுகின்றன.',
  'The bureau collects and shares records on crimes and offenders. The Inspector General of Police, State Crime Records Bureau, has administrative oversight. The Superintendent of Police, State Crime Records Bureau, monitors its work.':
    'இந்தப் பிரிவு குற்றங்கள் மற்றும் குற்றவாளிகள் குறித்த பதிவுகளைச் சேகரித்துப் பகிர்கிறது. மாநிலக் குற்ற ஆவணக் காப்பகத்தின் காவல்துறைத் தலைவர் இதன் நிர்வாகத்தை மேற்பார்வையிடுகிறார். அதே காப்பகத்தின் காவல் கண்காணிப்பாளர் இதன் பணிகளைக் கண்காணிக்கிறார்.',
  'The Statistical Cell is part of the State Crime Records Bureau. The Superintendent of Police of the bureau monitors its work.':
    'புள்ளிவிவரப் பிரிவு மாநிலக் குற்ற ஆவணக் காப்பகத்தின் ஓர் அங்கம். அந்தக் காப்பகத்தின் காவல் கண்காணிப்பாளர் இதன் பணிகளைக் கண்காணிக்கிறார்.',
};

/** Kind → English label (keys of POLICE_STRUCTURE_TA). */
export function policeKindLabel(kind: string): string {
  switch (kind) {
    case 'state_hq': return 'State headquarters';
    case 'wing': return 'Wing';
    case 'sub_wing': return 'Sub-wing';
    case 'zone': return 'Zone';
    case 'range': return 'Range';
    case 'district': return 'Police district';
    case 'commissionerate': return 'Commissionerate';
    case 'cp_district': return 'Law and Order district';
    case 'railway_district': return 'Railway police district';
    case 'battalion': return 'Battalions';
    default: return 'Unit';
  }
}

/** Chart II group key → English label. */
export function policeGroupLabel(key: string): string {
  switch (key) {
    case 'law_and_order': return 'Law & Order';
    case 'intelligence': return 'Intelligence';
    case 'crime': return 'Crime';
    case 'field': return 'Field';
    case 'other_units': return 'Other Units';
    case 'training': return 'Training';
    case 'board_corporation': return 'Board / Corporation';
    default: return 'Police Head Quarters';
  }
}

/** `inject(I18nService)` that also registers the police-structure (and detail/dashboard) dictionaries. */
export function injectPoliceStructureI18n(): I18nService {
  const i18n = inject(I18nService);
  i18n.extend(DASHBOARD_TA);
  i18n.extend(DETAIL_TA);
  i18n.extend(POLICE_STRUCTURE_TA);
  return i18n;
}
