import { inject } from '@angular/core';
import { I18nService } from '../../core/i18n/i18n.service';

/**
 * Tamil strings used only by the map frame, the map-page layout and the map
 * pages built on them (/issues, /heritage, /water-resources,
 * /natural-resources, /tamil-nadu/map, budget works, /design-system). Kept
 * out of the main `core/i18n/translations.ts` dictionary so the map work
 * does not grow the initial bundle; every map component and page registers
 * it via `injectMapI18n()` (a field initialiser, before its first render).
 * English text is the key, as in `TA`; the main `TA` wins on overlap.
 */
export const MAP_TA: Readonly<Record<string, string>> = {
  "Streets": "தெருக்கள்",
  "No quarries or leases are listed here yet": "இங்கு இதுவரை குவாரிகளோ குத்தகைகளோ பட்டியலிடப்படவில்லை",
  "We list a quarry or lease only when its details come from the official record. This does not mean there is no mining. The Department of Geology and Mining publishes district survey reports.": "அதிகாரப்பூர்வப் பதிவிலிருந்து விவரங்கள் கிடைத்தால் மட்டுமே ஒரு குவாரியையோ குத்தகையையோ பட்டியலிடுகிறோம். சுரங்கப் பணிகளே இல்லை என்பது இதன் பொருள் அல்ல. புவியியல் மற்றும் சுரங்கத் துறை மாவட்ட வாரியாக ஆய்வு அறிக்கைகளை வெளியிடுகிறது.",
  "Official survey reports": "அதிகாரப்பூர்வ ஆய்வு அறிக்கைகள்",
  "All minerals": "அனைத்து கனிமங்கள்",
  "Any protection": "எந்தப் பாதுகாப்பும்",
  "Protection": "பாதுகாப்பு",
  "Assets per page": "ஒரு பக்கத்துக்கான சொத்துகள்",
  "Avg. reservoir storage": "சராசரி நீர்த்தேக்கக் கொள்ளளவு",
  "Back to the pin": "குறியீட்டுக்குத் திரும்பு",
  "Boundary": "எல்லை",
  "Budget works": "பட்ஜெட் பணிகள்",
  "By number of villages": "கிராமங்களின் எண்ணிக்கை வாரியாக",
  "Constituency boundary": "தொகுதி எல்லை",
  "Districts with the most matching sites": "பொருந்தும் தலங்கள் அதிகமுள்ள மாவட்டங்கள்",
  "Districts with the most open public complaints": "திறந்த பொதுப் புகார்கள் அதிகமுள்ள மாவட்டங்கள்",
  "Era": "காலம்",
  "Flagship site": "முதன்மைத் தலம்",
  "Largest districts": "பெரிய மாவட்டங்கள்",
  "Legal status": "சட்ட நிலை",
  "Map of Tamil Nadu showing quarries and mineral leases; markers are coloured by legal status and highlighted when citizen complaints are open": "குவாரிகள் மற்றும் கனிமக் குத்தகைகளைக் காட்டும் தமிழ்நாடு வரைபடம்; குறியீடுகள் சட்ட நிலைப்படி வண்ணமிடப்பட்டுள்ளன, திறந்த குடிமக்கள் புகார்கள் இருந்தால் முன்னிலைப்படுத்தப்படும்",
  "Most open issues": "அதிக திறந்த பிரச்சனைகள்",
  "No areas listed.": "பகுதிகள் எதுவும் பட்டியலிடப்படவில்லை.",
  "No matches for": "பொருத்தம் இல்லை:",
  "No open issues on these waterbodies.": "இந்த நீர்நிலைகளில் திறந்த பிரச்சனைகள் இல்லை.",
  "No open issues to rank yet.": "தரவரிசைப்படுத்த இன்னும் திறந்த பிரச்சனைகள் இல்லை.",
  "No river lines for this district yet.": "இந்த மாவட்டத்துக்கு இன்னும் ஆற்றுக் கோடுகள் இல்லை.",
  "None / no data": "இல்லை / தரவு இல்லை",
  "Report location": "புகார் இடம்",
  "Reset to Tamil Nadu view": "தமிழ்நாடு பார்வைக்கு மீட்டமை",
  "Search quarries & leases…": "குவாரிகள் & குத்தகைகளைத் தேடுங்கள்…",
  "Search taluks & divisions…": "வட்டங்கள் & கோட்டங்களைத் தேடுங்கள்…",
  "Search villages…": "கிராமங்களைத் தேடுங்கள்…",
  "Search waterbodies…": "நீர்நிலைகளைத் தேடுங்கள்…",
  "Sites by district": "மாவட்ட வாரியாகத் தலங்கள்",
  "Source-backed location": "ஆதாரமுள்ள இடம்",
  "Tamil Nadu district map": "தமிழ்நாடு மாவட்ட வரைபடம்",
  "Tanks & erys": "குளங்கள் & ஏரிகள்",
  "Tanks & erys are listed per district — choose a district to see them.": "குளங்களும் ஏரிகளும் மாவட்ட வாரியாகப் பட்டியலிடப்படுகின்றன — அவற்றைக் காண ஒரு மாவட்டத்தைத் தேர்ந்தெடுங்கள்.",
  "Villages per district": "மாவட்டத்துக்கான கிராமங்கள்",
  "Waterbodies with the most open citizen reports": "திறந்த குடிமக்கள் புகார்கள் அதிகமுள்ள நீர்நிலைகள்",
  "confirmations": "உறுதிப்படுத்தல்கள்",
  "quarries & leases on the map": "வரைபடத்தில் குவாரிகள் & குத்தகைகள்",
  "sites on the map": "வரைபடத்தில் தலங்கள்",
  "waterbodies on the map": "வரைபடத்தில் நீர்நிலைகள்",
  "works on the map": "வரைபடத்தில் பணிகள்",
  "Every public map shares this frame: the bare Tamil Nadu outline (no neighbouring states), count pill top-left, Layers top-right (streets are an opt-in basemap), Legend chip bottom-left, home and zoom bottom-right. Token colours in light and dark.": "ஒவ்வொரு பொது வரைபடமும் இந்தச் சட்டகத்தைப் பகிர்கிறது: அண்டை மாநிலங்கள் இல்லாத தமிழ்நாட்டு எல்லை மட்டும், மேல்-இடதில் எண்ணிக்கை, மேல்-வலதில் அடுக்குகள் (தெரு வரைபடம் விருப்பத் தேர்வு), கீழ்-இடதில் விளக்கக் குறிப்பு, கீழ்-வலதில் முகப்பு மற்றும் பெரிதாக்கல். ஒளி, இருள் இரண்டிலும் டோக்கன் வண்ணங்கள்.",
  "The /issues board layout for map pages: list column (header, KPI tiles, chips, sticky search bar, count, cards, pager) beside a full-height map rail with a ranked companion panel. Below 1024px a List | Map toggle shows one at a time.": "வரைபடப் பக்கங்களுக்கான /issues பலகை அமைப்பு: பட்டியல் நெடுவரிசை (தலைப்பு, KPI ஓடுகள், வடிகட்டிகள், நிலையான தேடல் பட்டை, எண்ணிக்கை, அட்டைகள், பக்கமாற்றி) அருகில் தரவரிசைப் பலகத்துடன் முழு உயர வரைபடம். 1024px-க்குக் கீழ் பட்டியல் | வரைபடம் மாற்றி ஒன்றை மட்டும் காட்டும்.",
  "Map of Tamil Nadu": "தமிழ்நாடு வரைபடம்",
};

/** `inject(I18nService)` that also registers the map dictionary. */
export function injectMapI18n(): I18nService {
  const i18n = inject(I18nService);
  i18n.extend(MAP_TA);
  return i18n;
}
