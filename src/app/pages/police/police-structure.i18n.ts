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
  'Open a zone to see its ranges, and a range to see its districts. Station counts are the stations on NammaTN mapped to each district.':
    'ஒரு மண்டலத்தைத் திறந்தால் அதன் சரகங்கள், ஒரு சரகத்தைத் திறந்தால் அதன் மாவட்டங்கள் தெரியும். நிலைய எண்ணிக்கை என்பது ஒவ்வொரு மாவட்டத்துடனும் நம்ம TN இணைத்துள்ள நிலையங்கள்.',
  'Expand all': 'அனைத்தையும் விரி',
  'Collapse all': 'அனைத்தையும் சுருக்கு',
  'Sub-divisions and circles are not shown: the note publishes only their number, not which stations they hold.':
    'உட்கோட்டங்களும் வட்டங்களும் காட்டப்படவில்லை: குறிப்பு அவற்றின் எண்ணிக்கையை மட்டுமே வெளியிடுகிறது, எந்த நிலையங்கள் அவற்றின் கீழ் என்பதை அல்ல.',
  'Police commissionerates.': 'மாநகரக் காவல் ஆணையரகங்கள்.',
  'Nine cities are policed by a Commissioner of Police instead of a district SP. Greater Chennai, Tambaram and Avadi are led at DGP/ADGP level; the other six at IGP/DIG level.':
    'ஒன்பது நகரங்களில் மாவட்ட SP-க்குப் பதிலாக காவல் ஆணையர் காவல் பணியை நடத்துகிறார். பெருநகர சென்னை, தாம்பரம், ஆவடி DGP/ADGP நிலையிலும், மற்ற ஆறும் IGP/DIG நிலையிலும் வழிநடத்தப்படுகின்றன.',
  'Sanctioned posts': 'அனுமதிக்கப்பட்ட பணியிடங்கள்',
  'The note lists this commissionerate but does not publish its internal structure.':
    'குறிப்பு இந்த ஆணையரகத்தைப் பட்டியலிடுகிறது, ஆனால் அதன் உள் அமைப்பை வெளியிடவில்லை.',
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
