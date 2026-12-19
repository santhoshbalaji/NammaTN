// Generator for en.lproj / ta.lproj Localizable.strings (used by the app AND the
// widget extension). MAP below is the single source of truth: never hand-edit
// the .strings files — add the key here and run `node gen_localization.mjs` from
// ios-native/. English key -> Tamil value pulled from the web app's TA dictionary
// (src/app/core/i18n/translations.ts) where the phrase exists.
import { writeFileSync, mkdirSync } from "node:fs";

// English -> Tamil (values copied verbatim from the web TA dictionary where the
// same phrase exists; iOS-specific phrases reuse the closest web Tamil).
const MAP = {
  // ── Brand / shell ──
  "Civic reporting for Tamil Nadu": "தமிழ்நாட்டுக்கான குடிமைப் புகார்",
  "A free platform to report and track civic issues in Tamil Nadu.":
    "தமிழ்நாட்டில் குடிமைப் பிரச்சனைகளைப் புகாரளித்து கண்காணிக்க ஒரு இலவசத் தளம்.",

  // ── Login ──
  "Sign in": "உள்நுழை",
  "Sign in to report civic issues and track government progress. Continuing creates your account automatically.":
    "குடிமைப் பிரச்சனைகளைப் புகாரளிக்கவும் அரசின் முன்னேற்றத்தைக் கண்காணிக்கவும் உள்நுழையுங்கள். தொடர்வது உங்கள் கணக்கைத் தானாக உருவாக்கும்.",
  "Continue with Google": "Google மூலம் தொடரவும்",
  "Signing in…": "உள்நுழைகிறது…",
  "Staff or admin?": "ஊழியர் அல்லது நிர்வாகியா?",
  "Sign in with email": "மின்னஞ்சல் மூலம் உள்நுழை",

  // ── Tab bar ──
  "Feed": "ஊட்டம்",
  "Alerts": "அறிவிப்புகள்",
  "Activity": "செயல்பாடு",
  "Profile": "சுயவிவரம்",
  "Report": "புகார்",
  "Report an issue": "புகார் தெரிவி",

  // ── Feed hero / pulse ──
  "total reports": "மொத்த புகார்கள்",
  "issues near you": "உங்கள் அருகில் புகார்கள்",
  "Constituency": "தொகுதி",

  // ── Issue card / status ──
  "Reported": "புகாரளிக்கப்பட்டது",
  "Verified": "சரிபார்க்கப்பட்டது",
  "Disputed": "மறுக்கப்பட்டது",
  "Fix pending": "சரிசெய்தல் நிலுவையில்",
  "Resolved": "தீர்க்கப்பட்டது",
  "Fix disputed": "சரிசெய்தல் மறுக்கப்பட்டது",

  // ── Notifications ──
  "Notifications": "அறிவிப்புகள்",
  "Mark all read": "அனைத்தையும் படித்ததாகக் குறி",
  "Mark read": "படித்ததாகக் குறி",
  "No notifications": "அறிவிப்புகள் இல்லை",
  "You'll be notified when your reports get verified or followed up.":
    "உங்கள் புகார்கள் சரிபார்க்கப்படும்போதோ தொடரப்படும்போதோ உங்களுக்கு அறிவிக்கப்படும்.",

  // ── Report form ──
  "Cancel": "ரத்து",
  "What's the issue?": "என்ன பிரச்சனை?",
  "Title": "தலைப்பு",
  "e.g. Deep pothole near the bus stop": "எ.கா. பேருந்து நிறுத்தம் அருகே ஆழமான குழி",
  "Description (optional)": "விளக்கம் (விருப்பம்)",
  "Add any detail that helps fix it faster…": "விரைவாகச் சரிசெய்ய உதவும் விவரங்களைச் சேர்க்கவும்…",
  "Public": "பொது",
  "Visible to others who can confirm it": "உறுதிப்படுத்தக்கூடிய மற்றவர்களுக்குத் தெரியும்",
  "Only you can see this report": "இந்தப் புகாரை நீங்கள் மட்டுமே பார்க்க முடியும்",
  "Submitting…": "சமர்ப்பிக்கிறது…",
  "Submit report": "புகாரைச் சமர்ப்பி",
  "No signal? It's saved and sent automatically later.":
    "சிக்னல் இல்லையா? இது சேமிக்கப்பட்டுப் பின்னர் தானாக அனுப்பப்படும்.",
  "Tap to add photo": "புகைப்படம் சேர்க்கத் தட்டவும்",
  "Photo of the issue · GPS auto-tagged": "பிரச்சனையின் புகைப்படம் · GPS தானாகக் குறிக்கப்படும்",
  "Retake": "மீண்டும் எடு",
  "Metadata stripped": "மெட்டாடேட்டா நீக்கப்பட்டது",
  "Set location on map": "வரைபடத்தில் இடத்தை அமை",
  "Locating you…": "உங்களைக் கண்டறிகிறது…",
  "Finding your constituency…": "உங்கள் தொகுதியைக் கண்டறிகிறது…",
  "Similar issues nearby": "அருகில் ஒத்த புகார்கள்",
  "Already reported? Confirming an existing one gets it verified faster.":
    "ஏற்கனவே புகாரளித்தீர்களா? இருக்கும் ஒன்றை உறுதிப்படுத்துவது விரைவாகச் சரிபார்க்க உதவும்.",
  "Call 112": "112-ஐ அழை",

  // ── Report success ──
  "Share with neighbours": "அக்கம்பக்கத்தினருடன் பகிர்",
  "filed": "பதிவானது",
  "View my report": "என் புகாரைப் பார்",
  "Get neighbours to confirm it — sharing your report helps it get verified faster.":
    "அக்கம்பக்கத்தினரை உறுதிப்படுத்தச் செய்யுங்கள் — புகாரைப் பகிர்வது விரைவாகச் சரிபார்க்க உதவும்.",

  // ── Profile ──
  "Location": "இடம்",
  "Reports": "புகார்கள்",
  "Legal": "சட்டம்",
  "Citizen": "குடிமகன்",
  "Detect my location": "என் இருப்பிடத்தைக் கண்டறி",
  "Detecting…": "கண்டறிகிறது…",
  "My reports": "என் புகார்கள்",
  "Privacy & data": "தனியுரிமை & தரவு",
  "Terms of service": "சேவை விதிமுறைகள்",
  "Sign out": "வெளியேறு",
  "Sign out?": "வெளியேறவா?",
  "You can sign back in anytime to keep tracking your reports.":
    "உங்கள் புகார்களைக் கண்காணிக்க எப்போது வேண்டுமானாலும் மீண்டும் உள்நுழையலாம்.",
  "No reports yet": "இன்னும் புகார்கள் இல்லை",
  "Your reported civic issues will appear here.": "நீங்கள் புகாரளித்த குடிமைப் பிரச்சனைகள் இங்கே தோன்றும்.",
  "My Reports": "என் புகார்கள்",
  "Done": "முடிந்தது",
  "Privacy Policy": "தனியுரிமைக் கொள்கை",
  "Disclaimer": "மறுப்பு",
  "Will send automatically when back online.": "மீண்டும் இணையத்தில் வரும்போது தானாக அனுப்பப்படும்.",
  "Retry": "மீண்டும் முயற்சி",
  "Retry now": "இப்போதே மீண்டும் முயற்சி",
  "1 report waiting to send": "அனுப்ப 1 புகார் காத்திருக்கிறது",
  "reports waiting to send": "புகார்கள் அனுப்பக் காத்திருக்கின்றன",

  // ── Activity ──
  "Stats": "புள்ளிவிவரங்கள்",
  "Reports filed": "பதிவான புகார்கள்",
  "Reports verified": "சரிபார்க்கப்பட்ட புகார்கள்",
  "Reports resolved": "தீர்க்கப்பட்ட புகார்கள்",
  "Votes cast": "அளிக்கப்பட்ட வாக்குகள்",
  "Updates posted": "இடப்பட்ட புதுப்பிப்புகள்",
  "Current streak": "தற்போதைய தொடர்ச்சி",
  "Longest streak": "நீளமான தொடர்ச்சி",
  "days": "நாட்கள்",
  "See all my reports": "என் புகார்கள் அனைத்தையும் காண்க",
  "Top contributors": "முன்னணி பங்களிப்பாளர்கள்",
  "Show me on leaderboard": "தரவரிசையில் என்னைக் காட்டு",
  "Badges": "பதக்கங்கள்",
  "Badges appear as you contribute.": "நீங்கள் பங்களிக்கும்போது பதக்கங்கள் தோன்றும்.",
  "No contributors on the board yet — opt in to be first.":
    "இன்னும் பலகையில் பங்களிப்பாளர்கள் இல்லை — முதலில் இருக்கச் சேருங்கள்.",

  // ── Generic / shared ──
  "All": "அனைத்தும்",
  "Near me": "என் அருகில்",
  "Following": "பின்தொடர்கிறீர்கள்",
  "Close": "மூடு",
  "Loading…": "ஏற்றுகிறது…",

  // ── Upgrade gate ──
  "Please update NammaTN": "நம்ம தமிழ்நாடு செயலியைப் புதுப்பிக்கவும்",
  "This version is no longer supported. Update to the latest version to keep reporting and tracking civic issues.":
    "இந்தப் பதிப்பு இனி ஆதரிக்கப்படாது. குடிமைப் பிரச்சனைகளைப் புகாரளித்துக் கண்காணிக்க சமீபத்திய பதிப்பைப் புதுப்பிக்கவும்.",
  "Update now": "இப்போது புதுப்பி",

  // ── Language toggle ──
  "Language": "மொழி",

  // ── Notification actions ──
  "View": "பார்",

  // ── Privacy shield / sensitive content ──
  "Content hidden while screen is being recorded": "திரை பதிவு செய்யப்படும்போது உள்ளடக்கம் மறைக்கப்பட்டுள்ளது",
  "This report contains sensitive details and needs a connection to submit — please try again once you're back online.":
    "இந்தப் புகாரில் முக்கியமான தனிப்பட்ட விவரங்கள் உள்ளன, சமர்ப்பிக்க இணைப்பு தேவை — மீண்டும் இணையத்தில் வரும்போது முயற்சிக்கவும்.",
  "Sensitive reports are submitted online only — they aren't saved on this device.":
    "முக்கியமான புகார்கள் இணையத்தில் மட்டுமே சமர்ப்பிக்கப்படும் — அவை இந்தச் சாதனத்தில் சேமிக்கப்படாது.",
  // ── Recovered: keys that had been hand-added to Localizable.strings. Kept in
  //    MAP so regenerating never drops a shipped translation. ──
  "Home": "முகப்பு",
  "Issue": "புகார்",
  "Progress": "முன்னேற்றம்",
  "Error": "பிழை",
  "OK": "சரி",
  "Private report": "தனிப்பட்ட புகார்",
  "Reported by": "புகாரளித்தவர்",
  "Confidential report": "ரகசியப் புகார்",
  "Community verification is disabled for safety reports — handled confidentially.":
    "பாதுகாப்புப் புகார்களுக்குச் சமூக சரிபார்ப்பு இல்லை — அவை ரகசியமாகக் கையாளப்படும்.",
  "Call 112 Emergency": "அவசரத்திற்கு 112-ஐ அழை",
  "You reported this": "நீங்கள் இதைப் புகாரளித்தீர்கள்",
  "Is this issue real?": "இந்தப் பிரச்சனை உண்மையா?",
  "3 confirmations verify it · 3 disputes contest it · tap again to undo.":
    "3 உறுதிப்படுத்தல்கள் சரிபார்க்கும் · 3 மறுப்புகள் எதிர்க்கும் · மீளச்செய்ய மீண்டும் தட்டவும்.",
  "Confirm": "உறுதிப்படுத்து",
  "Dispute": "மறு",
  "Resolved it?": "தீர்த்துவிட்டீர்களா?",
  "Mark it fixed and the community will verify.": "சரிசெய்யப்பட்டதாகக் குறியுங்கள் — சமூகம் சரிபார்க்கும்.",
  "Mark as fixed": "சரிசெய்யப்பட்டதாகக் குறி",
  "You marked this fixed.": "நீங்கள் இதைச் சரிசெய்யப்பட்டதாகக் குறித்தீர்கள்.",
  "Has it been fixed?": "இது சரிசெய்யப்பட்டதா?",
  "Confirm fix": "சரிசெய்தலை உறுதிப்படுத்து",
  "Dispute fix": "சரிசெய்தலை மறு",
  "Follow": "பின்தொடர்",
  "Routed to": "அனுப்பப்பட்டது",
  "Updates": "புதுப்பிப்புகள்",
  "No updates yet.": "இன்னும் புதுப்பிப்புகள் இல்லை.",
  "Make private": "தனிப்பட்டதாக்கு",
  "Make public": "பொதுவாக்கு",
  "Post an update": "புதுப்பிப்பை இடு",
  "What was done? (optional)": "என்ன செய்யப்பட்டது? (விருப்பம்)",
  "Describe the fix…": "சரிசெய்ததை விவரியுங்கள்…",
  "Evidence photo (optional)": "சான்றுப் புகைப்படம் (விருப்பம்)",
  "Photo attached": "புகைப்படம் இணைக்கப்பட்டது",
  "Add a photo of the fix": "சரிசெய்ததின் புகைப்படத்தைச் சேர்",
  "Remove photo": "புகைப்படத்தை நீக்கு",
  "Update": "புதுப்பிப்பு",
  "What's the latest status?": "சமீபத்திய நிலை என்ன?",
  "Photo (optional)": "புகைப்படம் (விருப்பம்)",
  "Add a photo": "புகைப்படம் சேர்",
  "Post": "இடு",
  "Uploading photo…": "புகைப்படம் பதிவேற்றப்படுகிறது…",
  "Posting…": "இடுகிறது…",
  "Submitted to the public record": "பொதுப் பதிவில் சமர்ப்பிக்கப்பட்டது",
  "Community verification": "சமூகச் சரிபார்ப்பு",
  "Department response": "துறையின் பதில்",
  "Reporter marks it fixed": "புகார்தாரர் சரிசெய்யப்பட்டதாகக் குறிப்பார்",
  "Awaiting a fix": "சரிசெய்தலுக்காகக் காத்திருக்கிறது",
  "Marked fixed — community verifying": "சரிசெய்யப்பட்டதாகக் குறிக்கப்பட்டது — சமூகம் சரிபார்க்கிறது",
  "Confirmed fixed by the community": "சமூகத்தால் சரிசெய்ததாக உறுதிப்படுத்தப்பட்டது",
  "Not yet resolved": "இன்னும் தீர்க்கப்படவில்லை",
  "responsible department": "பொறுப்பான துறை",
  "Try again": "மீண்டும் முயற்சி",
  "No issues yet": "இன்னும் புகார்கள் இல்லை",
  "Be the first to report a civic issue in your area.":
    "உங்கள் பகுதியில் ஒரு குடிமைப் பிரச்சனையை முதலில் புகாரளியுங்கள்.",
  "Search issues…": "புகார்களைத் தேடு…",
  "Scope": "வரம்பு",
  "Staff sign in": "ஊழியர் உள்நுழைவு",
  "Email and password sign-in is for staff and admin accounts only. If you're a citizen, go back and continue with Google.":
    "மின்னஞ்சல் மற்றும் கடவுச்சொல் உள்நுழைவு ஊழியர் மற்றும் நிர்வாகக் கணக்குகளுக்கு மட்டுமே. நீங்கள் ஒரு குடிமகனாக இருந்தால், திரும்பிச் சென்று Google மூலம் தொடரவும்.",
  "Email address": "மின்னஞ்சல் முகவரி",
  "Password": "கடவுச்சொல்",
  "Staff login": "ஊழியர் உள்நுழைவு",
  "day streak": "நாள் தொடர்ச்சி",
  "pts": "புள்ளிகள்",
  "citizens confirmed it": "குடிமக்கள் உறுதிப்படுத்தினர்",
  "of 3 confirmations needed": "/ 3 உறுதிப்படுத்தல்கள் தேவை",
  "confirmed": "உறுதிப்படுத்தினர்",
  "disputed": "மறுத்தனர்",
  "Location locked": "இடம் உறுதிசெய்யப்பட்டது",
  "Location will be tagged after you add a photo": "புகைப்படத்தைச் சேர்த்தபின் இடம் குறிக்கப்படும்",
  "Choose the issue location on the map below":
    "கீழே உள்ள வரைபடத்தில் பிரச்சினையின் இடத்தைத் தேர்ந்தெடுக்கவும்",
  "Constituency will be matched when you're back online.":
    "மீண்டும் இணையத்தில் வரும்போது தொகுதி பொருத்தப்படும்.",
  "Seen this too? Confirm it on NammaTN:": "இதையும் பார்த்தீர்களா? நம்ம தமிழ்நாடு தளத்தில் உறுதிப்படுத்துங்கள்:",
  "I just reported \"%@\" on NammaTN.": "நான் இப்போது \"%@\" பற்றி நம்ம தமிழ்நாடு தளத்தில் புகாரளித்தேன்.",
  "If you've seen this issue too, confirm it so it gets verified faster:":
    "இந்தப் பிரச்சனையை நீங்களும் பார்த்திருந்தால், விரைவாகச் சரிபார்க்க உறுதிப்படுத்துங்கள்:",
  "statewide": "மாநிலம் முழுவதும்",
  "near you": "உங்களுக்கு அருகில்",
  "open nearby": "அருகில் நிலுவையில்",
  "Report in one tap": "ஒரே தட்டலில் புகாரளியுங்கள்",
  "Pothole": "பள்ளம்",
  "Street light": "தெரு விளக்கு",
  "Water": "தண்ணீர்",
  "Garbage": "குப்பை",
  "Power": "மின்சாரம்",
  "Women & child safety": "பெண்கள் & குழந்தைகள் பாதுகாப்பு",
  "My open reports": "எனது நிலுவைப் புகார்கள்",
  "Recent reports": "சமீபத்திய புகார்கள்",
  "Trending issue types": "பரவலாக உள்ள பிரச்சனை வகைகள்",
  "Your representatives": "உங்கள் பிரதிநிதிகள்",
  "Explore": "ஆராயுங்கள்",
  "Security": "பாதுகாப்பு",
  "App Lock": "பயன்பாட்டுப் பூட்டு",
  "Face ID": "ஃபேஸ் ஐடி",
  "Touch ID": "டச் ஐடி",
  "Require Face ID, Touch ID, or your device passcode to open NammaTN.":
    "நம்ம தமிழ்நாடு செயலியைத் திறக்க ஃபேஸ் ஐடி, டச் ஐடி அல்லது உங்கள் சாதனக் குறியீட்டைக் கட்டாயமாக்கும்.",
  "Unlock NammaTN to view your reports": "உங்கள் புகார்களைப் பார்க்க நம்ம தமிழ்நாடு செயலியைத் திறக்கவும்",
  "NammaTN is locked": "நம்ம தமிழ்நாடு பூட்டப்பட்டுள்ளது",
  "Unlock": "திற",
  "Browse and report as a guest": "விருந்தினராகப் பார்த்துப் புகாரளிக்கவும்",
  "Sign in to use this feature": "இந்த வசதியைப் பயன்படுத்த உள்நுழையவும்",
  "Alerts, activity, follows and your profile are tied to an account. Public issues and anonymous reporting remain available without signing in.":
    "அறிவிப்புகள், செயல்பாடு, பின்தொடர்தல் மற்றும் சுயவிவரம் ஆகியவை கணக்குடன் இணைக்கப்பட்டவை. பொதுப் புகார்களையும் பெயரில்லா புகாரளிப்பையும் உள்நுழையாமல் பயன்படுத்தலாம்.",
  "Sign in or create an account": "உள்நுழையவும் அல்லது கணக்கை உருவாக்கவும்",
  "You are reporting without an account. The report will be public unless it is a sensitive safety report. Photos and offline saving require an account.":
    "நீங்கள் கணக்கின்றிப் புகாரளிக்கிறீர்கள். முக்கிய பாதுகாப்புப் புகார்களைத் தவிர இது பொதுவில் தெரியும். புகைப்பட இணைப்பும் இணையமற்ற சேமிப்பும் கணக்கு இருந்தால் மட்டுமே கிடைக்கும்.",
  "Submit anonymous report": "பெயரில்லா புகாரைச் சமர்ப்பிக்கவும்",
  "Anonymous reports need an internet connection and are not saved on this device.":
    "பெயரில்லா புகார்களுக்கு இணைய இணைப்பு தேவை; அவை இந்தச் சாதனத்தில் சேமிக்கப்படாது.",
  "Sign in to confirm, dispute or follow this issue.":
    "இந்தப் புகாரை உறுதிப்படுத்த, மறுக்க அல்லது பின்தொடர உள்நுழையவும்.",

  // ── Mobile release readiness (P0-1 disclosure, F-1 routing, F-6 feedback, F-7
  //    verification meter, F-8 public records, F-10 facilities, C-1 sweep).
  //    Tamil from translations.ts where the phrase exists. ──
  "Relevant department": "தொடர்புடைய துறை",
  "Spam or scam": "ஸ்பேம் அல்லது மோசடி",
  "Harassment or bullying": "தொல்லை அல்லது அச்சுறுத்தல்",
  "Something else": "வேறு ஏதேனும்",
  "We could not send your feedback. Please try again.":
    "உங்கள் கருத்தை அனுப்ப முடியவில்லை. மீண்டும் முயற்சிக்கவும்.",
  "Responsible department": "பொறுப்பான துறை",
  "Photo upload failed. Please try again.": "புகைப்படப் பதிவேற்றம் தோல்வி. மீண்டும் முயற்சிக்கவும்.",
  "Reporting about this quarry / lease": "இந்த குவாரி / குத்தகை பற்றி புகாரளிக்கிறீர்கள்",
  "Reporting about this hospital": "இந்த மருத்துவமனை குறித்து புகார் தெரிவித்தல்",
  "Reporting about this police station": "இந்த காவல் நிலையம் குறித்து புகார் தெரிவித்தல்",
  "View details": "விவரங்களைக் காண்க",
  "Share": "பகிர்",
  "More": "மேலும்",
  "Classified under": "இதன் கீழ் வகைப்படுத்தப்பட்டது:",
  "the relevant department": "தொடர்புடைய துறை",
  "Public classification": "பொது வகைப்படுத்தல்",
  "Classification pending.": "வகைப்படுத்தல் நிலுவையில் உள்ளது.",
  "Call": "அழை",
  "Public accountability": "பொதுப் பொறுப்புக்கூறல்",
  "Related public records": "தொடர்புடைய பொதுப் பதிவுகள்",
  "Open record": "பதிவைத் திற",
  "Classification only": "வகைப்படுத்தல் மட்டும்",
  "These links show public records associated with this report’s location and department. They do not mean an MLA, Minister or department received, acknowledged or acted on the report.":
    "இந்த இணைப்புகள் இந்தப் புகாரின் இடம் மற்றும் துறையுடன் தொடர்புடைய பொதுப் பதிவுகளைக் காட்டுகின்றன. MLA, அமைச்சர் அல்லது துறை இந்தப் புகாரைப் பெற்றது, ஏற்றுக்கொண்டது அல்லது நடவடிக்கை எடுத்தது என்று இதன் பொருள் அல்ல.",
  "Received": "பெறப்பட்டது",
  "Acknowledged": "ஒப்புக்கொள்ளப்பட்டது",
  "In progress": "செயல்பாட்டில்",
  "Closed": "மூடப்பட்டது",
  "On track": "சரியான பாதையில்",
  "Due soon": "விரைவில் காலக்கெடு",
  "SLA breached": "SLA மீறப்பட்டது",
  "Awaiting acknowledgement": "ஒப்புதலுக்குக் காத்திருக்கிறது",
  "Department service": "துறை சேவை",
  "Updated by": "புதுப்பித்தவர்",
  "Escalated to the department lead for breaching the service deadline.":
    "சேவை காலக்கெடுவை மீறியதற்காக துறைத் தலைவருக்கு மேல்முறையீடு செய்யப்பட்டது.",
  "Under investigation": "விசாரணையில்",
  "Action recorded": "நடவடிக்கை பதிவு செய்யப்பட்டது",
  "Resolved by police": "காவல்துறையால் தீர்க்கப்பட்டது",
  "Police status": "காவல்துறை நிலை",
  "FIR/CSR": "FIR/CSR",
  "Official track — recorded by TN Police, separate from community verification above.":
    "அதிகாரப்பூர்வ பதிவு — தமிழ்நாடு காவல்துறையால் பதிவு செய்யப்பட்டது, மேலே உள்ள சமூக சரிபார்ப்பிலிருந்து தனித்தது.",
  "Loading issues…": "புகார்கள் ஏற்றப்படுகின்றன…",
  "Facilities": "வசதிகள்",
  "Report an issue here": "இங்கே புகார் தெரிவி",
  "Unblock": "தடையை நீக்கு",
  "Blocked accounts": "தடுக்கப்பட்ட கணக்குகள்",
  "Why are you reporting this?": "இதை ஏன் புகார் அளிக்கிறீர்கள்?",
  "Feedback is opening soon": "கருத்துப் பகிர்வு விரைவில் திறக்கப்படும்",
  "We are preparing a private way to share ideas and report problems with the platform.":
    "யோசனைகளைப் பகிரவும் தளச் சிக்கல்களைத் தெரிவிக்கவும் ஒரு தனிப்பட்ட வழியைத் தயாரித்து வருகிறோம்.",
  "Share feedback": "கருத்தைப் பகிரவும்",
  "Found a rough edge, an incorrect detail or a useful idea? Send it directly to the team building NammaTN.":
    "பயன்பாட்டில் சிக்கல், தவறான தகவல் அல்லது நல்ல யோசனை உள்ளதா? நம்ம TN உருவாக்கும் குழுவுக்கு நேரடியாக அனுப்புங்கள்.",
  "It is not sent to any government department, Minister, MLA or their office.":
    "இது எந்த அரசுத் துறை, அமைச்சர், சட்டமன்ற உறுப்பினர் அல்லது அவர்களின் அலுவலகத்திற்கும் அனுப்பப்படாது.",
  "What is this about?": "இது எதைப் பற்றியது?",
  "How did NammaTN feel today?": "இன்று நம்ம TN பயன்படுத்திய அனுபவம் எப்படி இருந்தது?",
  "Rate your experience from 1 to 5": "உங்கள் அனுபவத்தை 1 முதல் 5 வரை மதிப்பிடுங்கள்",
  "Tell us what happened, what you expected, or what you would change…":
    "என்ன நடந்தது, நீங்கள் என்ன எதிர்பார்த்தீர்கள் அல்லது எதை மாற்ற விரும்புகிறீர்கள் என்று சொல்லுங்கள்…",
  "What should we know?": "நாங்கள் என்ன தெரிந்துகொள்ள வேண்டும்?",
  "Please avoid passwords, Aadhaar numbers, phone numbers or other sensitive personal information.":
    "கடவுச்சொற்கள், ஆதார் எண்கள், தொலைபேசி எண்கள் அல்லது பிற நுணுக்கமான தனிப்பட்ட தகவல்களைச் சேர்க்க வேண்டாம்.",
  "The NammaTN team may contact me about this feedback":
    "இந்தக் கருத்து குறித்து நம்ம TN குழு என்னைத் தொடர்புகொள்ளலாம்",
  "We will use the email linked to your signed-in account only for this feedback.":
    "உங்கள் கணக்குடன் இணைக்கப்பட்ட மின்னஞ்சலை இந்தக் கருத்துக்காக மட்டும் பயன்படுத்துவோம்.",
  "Submitting anonymously": "அடையாளமின்றி அனுப்பப்படுகிறது",
  "No account or email will be attached. Sign in first if you want status updates and a reply.":
    "கணக்கு அல்லது மின்னஞ்சல் இணைக்கப்படாது. நிலை புதுப்பிப்பும் பதிலும் வேண்டுமெனில் முதலில் உள்நுழையுங்கள்.",
  "Your message is visible only to authorised NammaTN administrators.":
    "உங்கள் செய்தியை அங்கீகரிக்கப்பட்ட நம்ம TN நிர்வாகிகள் மட்டுமே காண முடியும்.",
  "Sending…": "அனுப்பப்படுகிறது…",
  "Send feedback": "கருத்தை அனுப்பவும்",
  "Thank you for helping us improve.": "மேம்படுத்த உதவியதற்கு நன்றி.",
  "Your reference number is": "உங்கள் குறிப்பு எண்",
  "Save this number for your records. Anonymous feedback cannot receive a reply in this first release.":
    "இந்த எண்ணைப் பதிவு செய்து வைத்துக்கொள்ளுங்கள். இந்த முதல் வெளியீட்டில் அடையாளமற்ற கருத்துக்கு பதில் பெற முடியாது.",
  "Share more feedback": "மேலும் கருத்தைப் பகிரவும்",
  "Safety": "பாதுகாப்பு",
  "Download my data": "என் தரவைப் பதிவிறக்கு",
  "Deleting…": "நீக்குகிறது…",
  "Local authority": "உள்ளாட்சி அமைப்பு",
  "Remove": "நீக்கு",
  "— Select —": "— தேர்வு செய்க —",
  "optional": "விருப்பம்",
  "Community verified": "சமூகத்தால் சரிபார்க்கப்பட்டது",
  "Review": "பரிசீலி",
  "Fix reported": "சரிசெய்ததாக அறிவிப்பு",
  "Ward": "வார்டு",
  "Service agency": "சேவை நிறுவனம்",
  "Responsible official": "பொறுப்பு அதிகாரி",
  "Office": "அலுவலகம்",
  "This is a NammaTN classification for public reference. This report was not sent to or acknowledged by the department, Minister, MLA or their offices.":
    "இது பொதுக் குறிப்பிற்கான நம்ம TN வகைப்படுத்தல். இந்தப் புகார் துறை, அமைச்சர், சட்டமன்ற உறுப்பினர் அல்லது அவர்களின் அலுவலகங்களுக்கு அனுப்பப்படவோ அவர்களால் ஏற்றுக்கொள்ளப்படவோ இல்லை.",
  "NammaTN is an independent civic platform, not a government grievance portal. Reports are classified for public tracking and are not sent to or acknowledged by any department, Minister, MLA or their offices.":
    "நம்ம TN ஓர் சுயாதீன குடிமைத் தளம்; இது அரசு குறைதீர்ப்பு இணையதளம் அல்ல. பொதுக் கண்காணிப்பிற்காக புகார்கள் வகைப்படுத்தப்படுகின்றன; அவை எந்தத் துறை, அமைச்சர், சட்டமன்ற உறுப்பினர் அல்லது அவர்களின் அலுவலகங்களுக்கும் அனுப்பப்படுவதோ ஏற்றுக்கொள்ளப்படுவதோ இல்லை.",
  "Assembly constituency": "சட்டமன்றத் தொகுதி",
  "Department public record": "துறையின் பொதுப் பதிவு",
  "Minister portfolio": "அமைச்சுப் பொறுப்பு",
  "Hospitals": "மருத்துவமனைகள்",
  "Police stations": "காவல் நிலையங்கள்",
  "Govt. offices": "அரசு அலுவலகங்கள்",
  "Something is broken": "ஏதோ வேலை செய்யவில்லை",
  "An idea": "ஒரு யோசனை",
  "Content correction": "தகவல் திருத்தம்",
  "Accessibility": "அணுகல்தன்மை",
  "A page or action did not work": "ஒரு பக்கம் அல்லது செயல் இயங்கவில்லை",
  "A way NammaTN could work better": "நம்ம TN இன்னும் சிறப்பாக இயங்க ஒரு வழி",
  "Information looks wrong or outdated": "தகவல் தவறாகவோ பழையதாகவோ தெரிகிறது",
  "Something is difficult to see or use": "எதையாவது பார்க்கவோ பயன்படுத்தவோ கடினமாக உள்ளது",
  "Anything that does not fit above": "மேலே உள்ளவற்றில் சேராதது",
  "Choose a rating": "மதிப்பீட்டைத் தேர்ந்தெடுக்கவும்",
  "Very difficult": "மிகவும் கடினம்",
  "Difficult": "கடினம்",
  "Okay": "பரவாயில்லை",
  "Good": "நன்று",
  "Excellent": "மிகச் சிறப்பு",
  "Please choose a rating.": "ஒரு மதிப்பீட்டைத் தேர்ந்தெடுக்கவும்.",
  "Please share at least a few words.": "குறைந்தது சில சொற்களையாவது பகிரவும்.",
  "Please keep your feedback under 4,000 characters.":
    "உங்கள் கருத்தை 4,000 எழுத்துகளுக்குள் வைத்திருக்கவும்.",
  "Tamil Nadu": "தமிழ்நாடு",
  "Unexpected server response.": "எதிர்பாராத சர்வர் பதில்.",
  "Photo upload failed.": "புகைப்படப் பதிவேற்றம் தோல்வி.",
  "Location access denied. Enable it in Settings › NammaTN › Location.":
    "இருப்பிட அணுகல் மறுக்கப்பட்டது. அமைப்புகள் › NammaTN › இருப்பிடம் என்பதில் இயக்கவும்.",
  "Location access is restricted on this device.":
    "இந்தச் சாதனத்தில் இருப்பிட அணுகல் கட்டுப்படுத்தப்பட்டுள்ளது.",
  "Location services are unavailable.": "இருப்பிடச் சேவைகள் கிடைக்கவில்லை.",
  "Could not get your location. Try again.":
    "உங்கள் இருப்பிடத்தைப் பெற முடியவில்லை. மீண்டும் முயற்சிக்கவும்.",
  "Hate or abusive content": "வெறுப்பு அல்லது இழிவான உள்ளடக்கம்",
  "False or misleading": "பொய்யான அல்லது தவறாக வழிநடத்தும் தகவல்",
  "Shares someone's private information": "ஒருவரின் தனிப்பட்ட தகவலைப் பகிர்கிறது",
  "Missing required fields.": "தேவையான விவரங்கள் நிரப்பப்படவில்லை.",
  "A photo is required.": "புகைப்படம் தேவை.",
  "Reporting about this place": "இந்த இடம் குறித்து புகார் தெரிவித்தல்",
  "Apple did not return an identity token.": "Apple அடையாள டோக்கனை வழங்கவில்லை.",
  "On track · %d days left": "சரியான பாதையில் · %d நாட்கள் உள்ளன",
  "Due in %d days": "%d நாட்களில் காலக்கெடு",
  "Breached · %d days over": "மீறப்பட்டது · %d நாட்கள் கடந்துவிட்டன",
  "Due by": "காலக்கெடு",
  "You rated this service %d/5. Thank you.": "இந்தச் சேவைக்கு நீங்கள் %d/5 மதிப்பீடு அளித்தீர்கள். நன்றி.",
  "Rate this service": "இந்தச் சேவையை மதிப்பிடுங்கள்",
  "Zoom in to see facilities": "வசதிகளைக் காண வரைபடத்தைப் பெரிதாக்கவும்",
  "Issues Map": "புகார்கள் வரைபடம்",
  "Pick location": "இடத்தைத் தேர்ந்தெடு",
  "Tap the map to place the pin": "குறியை வைக்க வரைபடத்தைத் தட்டவும்",
  "Use this location": "இந்த இடத்தைப் பயன்படுத்து",
  "Blocked account": "தடுக்கப்பட்ட கணக்கு",
  "No blocked accounts": "தடுக்கப்பட்ட கணக்குகள் இல்லை",
  "When you block someone, their reports and comments stop showing up for you. You haven't blocked anyone yet.":
    "நீங்கள் ஒருவரைத் தடுத்தால், அவர்களின் புகார்களும் கருத்துகளும் உங்களுக்குத் தெரியாது. நீங்கள் இதுவரை யாரையும் தடுக்கவில்லை.",
  "Couldn't load your blocked accounts.": "தடுக்கப்பட்ட கணக்குகளை ஏற்ற முடியவில்லை.",
  "Couldn't unblock that account. Please try again.":
    "அந்தக் கணக்கின் தடையை நீக்க முடியவில்லை. மீண்டும் முயற்சிக்கவும்.",
  "Thanks — our team will review this.": "நன்றி — எங்கள் குழு இதைப் பரிசீலிக்கும்.",
  "Reason": "காரணம்",
  "Tell us more": "மேலும் சொல்லுங்கள்",
  "Add a note (optional)": "குறிப்பைச் சேர்க்கவும் (விருப்பம்)",
  "Reports are confidential. We remove content that breaks our community rules.":
    "புகார்கள் ரகசியமானவை. எங்கள் சமூக விதிகளை மீறும் உள்ளடக்கத்தை நாங்கள் நீக்குவோம்.",
  "Submit": "சமர்ப்பி",
  "Couldn't submit your report. Please try again.":
    "உங்கள் புகாரைச் சமர்ப்பிக்க முடியவில்லை. மீண்டும் முயற்சிக்கவும்.",
  "We will notify you when the team responds.": "குழு பதிலளிக்கும்போது உங்களுக்கு அறிவிப்போம்.",
  "Delete account?": "கணக்கை நீக்கவா?",
  "Delete account": "கணக்கை நீக்கு",
  "This permanently erases your account and reports. This cannot be undone.":
    "இது உங்கள் கணக்கையும் புகார்களையும் நிரந்தரமாக அழிக்கும். இதைத் திரும்பப் பெற முடியாது.",
  "Something went wrong": "ஏதோ தவறு நடந்தது",
  "About NammaTN": "நம்ம TN பற்றி",
  "Preparing…": "தயாராகிறது…",
  "Your data": "உங்கள் தரவு",
  "Download a copy of everything we hold for you, or permanently delete your account.":
    "உங்களைப் பற்றி நாங்கள் வைத்திருக்கும் அனைத்தின் நகலையும் பதிவிறக்கவும், அல்லது உங்கள் கணக்கை நிரந்தரமாக நீக்கவும்.",
  "In immediate danger? Call 112 now. This report is private by default and isn't open to public voting.":
    "உடனடி ஆபத்தில் உள்ளீர்களா? இப்போதே 112-ஐ அழையுங்கள். இந்தப் புகார் இயல்பாகவே தனிப்பட்டது; பொது வாக்களிப்புக்குத் திறக்கப்படாது.",
  "Describe what happened — the facts and the place. Please don't name or accuse a private individual; this is a civic report, not a police complaint.":
    "என்ன நடந்தது என்பதை — உண்மைகளையும் இடத்தையும் — விவரியுங்கள். தனிப்பட்ட நபரைப் பெயரிட்டுக் குற்றம் சாட்ட வேண்டாம்; இது குடிமைப் புகார், காவல்துறை புகார் அல்ல.",
  "You're offline — showing saved issues.":
    "நீங்கள் இணைப்பில் இல்லை — சேமிக்கப்பட்ட புகார்கள் காட்டப்படுகின்றன.",
  "confirmations": "உறுதிப்படுத்தல்கள்",
  "Needs verification": "சரிபார்ப்பு தேவை",
  "Help verify": "சரிபார்க்க உதவுங்கள்",
  "View report": "புகாரைக் காண்க",
  "Corporation": "மாநகராட்சி",
  "Municipality": "நகராட்சி",
  "Town Panchayat": "பேரூராட்சி",
  // Widget gallery description (widget extension shares these string tables).
  "Your civic reports and what's happening near you.":
    "உங்கள் குடிமைப் புகார்களும் உங்கள் அருகில் நடப்பவையும்.",
  // ── X accountability (issue detail X section, share images, post-report invite) ──
  // Tamil copied verbatim from src/app/core/i18n/translations.ts.
  "7-day follow-up":
    "7-ஆம் நாள் நினைவூட்டல்",
  "Add":
    "சேர்",
  "Add an official’s X handle":
    "அதிகாரியின் X கணக்கைச் சேர்க்கவும்",
  "Add your voice: post that this affects you too":
    "உங்கள் குரலையும் சேர்க்கவும்: இது உங்களையும் பாதிக்கிறது எனப் பதிவிடுங்கள்",
  "Added by you":
    "நீங்கள் சேர்த்தது",
  "Already posted? Paste the link to your post":
    "ஏற்கெனவே பதிவிட்டீர்களா? உங்கள் பதிவின் இணைப்பை ஒட்டுங்கள்",
  "an official’s account?":
    "ஒரு அதிகாரியின் கணக்கா?",
  "An X handle has 1–15 letters, numbers or underscores.":
    "X கணக்கில் 1–15 எழுத்துகள், எண்கள் அல்லது அடிக்கோடுகள் இருக்க வேண்டும்.",
  "Chief Minister":
    "முதலமைச்சர்",
  "Choose whose account this is.":
    "இது யாருடைய கணக்கு எனத் தேர்ந்தெடுக்கவும்.",
  "CITIZEN REPORT · COMMUNITY TRACKED":
    "குடிமக்கள் புகார் · சமூகக் கண்காணிப்பு",
  "Civic issue":
    "குடிமைப் பிரச்சினை",
  "Close the loop: share that it was resolved":
    "நிறைவு செய்யுங்கள்: தீர்க்கப்பட்டதைப் பகிருங்கள்",
  "CM's Office":
    "முதலமைச்சர் அலுவலகம்",
  "Confidential, private or disputed reports are not prepared for X, to protect reporters.":
    "புகாரளிப்பவர்களைப் பாதுகாக்க, ரகசிய, தனிப்பட்ட அல்லது மறுக்கப்பட்ட புகார்கள் X-க்குத் தயாரிக்கப்படுவதில்லை.",
  "Copied":
    "நகலெடுக்கப்பட்டது",
  "Copy text":
    "உரையை நகலெடு",
  "Correct handle (if you know it)":
    "சரியான கணக்கு (தெரிந்தால்)",
  "Day":
    "நாள்",
  "Day 0":
    "நாள் 0",
  "Did an official reply on X? Paste the link to their reply":
    "அதிகாரி X-இல் பதிலளித்தாரா? அவரது பதிலின் இணைப்பை ஒட்டுங்கள்",
  "District administration":
    "மாவட்ட நிர்வாகம்",
  "Due now":
    "இப்போது செய்ய வேண்டியது",
  "e.g. Zone 6 Assistant Engineer, GCC":
    "எ.கா. மண்டலம் 6 உதவிப் பொறியாளர், பெருநகர சென்னை மாநகராட்சி",
  "Escalated to the CM's Office":
    "முதல்வர் அலுவலகத்துக்கு உயர்த்தப்பட்டது",
  "Escalated to the Minister":
    "அமைச்சருக்கு உயர்த்தப்பட்டது",
  "Escalation steps":
    "உயர்நிலைக்குக் கொண்டு செல்லும் படிகள்",
  // Verified X handles next to each authority (issue detail classification card)
  "X accounts shown are verified from official sources.":
    "காட்டப்படும் X கணக்குகள் அதிகாரப்பூர்வ ஆதாரங்களிலிருந்து சரிபார்க்கப்பட்டவை.",
  "Tag them on X":
    "அவர்களை X-இல் குறிப்பிடுக",
  "on X":
    "X-இல்",
  "Hold officials accountable on X":
    "X தளத்தில் அதிகாரிகளைப் பொறுப்பேற்கச் செய்யுங்கள்",
  "Is":
    "",
  "Link removed.":
    "இணைப்பு நீக்கப்பட்டது.",
  "Make the officials see it":
    "அதிகாரிகளின் கவனத்துக்குக் கொண்டு செல்லுங்கள்",
  "Minister":
    "அமைச்சர்",
  "MLA":
    "சட்டமன்ற உறுப்பினர்",
  "NammaTN image for this post":
    "இந்தப் பதிவுக்கான NammaTN படம்",
  "Next:":
    "அடுத்து:",
  "No verified X account on record yet for:":
    "இவர்களுக்கு உறுதிப்படுத்தப்பட்ட X கணக்கு இன்னும் பதிவில் இல்லை:",
  "Note (optional)":
    "குறிப்பு (விருப்பம்)",
  "Office or official":
    "அலுவலகம் அல்லது அதிகாரி",
  "Official reply recorded.":
    "அதிகாரப்பூர்வ பதில் பதிவு செய்யப்பட்டது.",
  "Official response":
    "அதிகாரப்பூர்வ பதில்",
  "official responses":
    "அதிகாரப்பூர்வ பதில்கள்",
  "Officials are tagged publicly by a citizen. A post on X is not an official complaint; the community verifies progress on NammaTN.":
    "அதிகாரிகள் ஒரு குடிமகனால் பொதுவில் குறியிடப்படுகின்றனர். X பதிவு அதிகாரப்பூர்வப் புகார் அல்ல; முன்னேற்றத்தை NammaTN-இல் சமூகம் சரிபார்க்கிறது.",
  "Officials tagged in this post":
    "இந்தப் பதிவில் குறியிடப்பட்ட அதிகாரிகள்",
  "On X":
    "X-இல்",
  "Only public, non-confidential reports without open flags or disputes can be shared on X.":
    "நிலுவை மதிப்பாய்வோ மறுப்போ இல்லாத, ரகசியமற்ற பொதுப் புகார்களை மட்டுமே X-இல் பகிர முடியும்.",
  "Only replies from a known official X account can be recorded as a response.":
    "அறியப்பட்ட அதிகாரப்பூர்வ X கணக்கின் பதில்களை மட்டுமே பதிலாகப் பதிவு செய்ய முடியும்.",
  "Only the person who added this, or an administrator, can remove it.":
    "இதைச் சேர்த்தவர் அல்லது நிர்வாகி மட்டுமே நீக்க முடியும்.",
  "Open to verify or follow":
    "சரிபார்க்க அல்லது பின்தொடரத் திறக்கவும்",
  "Our team checks every suggestion against official sources before anyone is tagged automatically.":
    "யாரையும் தானாகக் குறியிடும் முன், ஒவ்வொரு பரிந்துரையையும் அதிகாரப்பூர்வ ஆதாரங்களுடன் எங்கள் குழு சரிபார்க்கிறது.",
  "Paste the link of a single post on x.com (x.com/handle/status/…).":
    "x.com-இல் உள்ள ஒரு பதிவின் இணைப்பை ஒட்டுங்கள் (x.com/handle/status/…).",
  "Post from your own X account with the responsible officials tagged. The thread is tracked here and escalates if the issue stays unresolved.":
    "பொறுப்பான அதிகாரிகளைக் குறியிட்டு உங்கள் சொந்த X கணக்கிலிருந்து பதிவிடுங்கள். அந்தப் பதிவுத் தொடர் இங்கே கண்காணிக்கப்படும்; பிரச்சினை தீராவிட்டால் உயர்நிலைக்குக் கொண்டு செல்லப்படும்.",
  "Post it on X from your own account with the responsible officials tagged. NammaTN tracks the thread and reminds you to escalate if it stays unresolved.":
    "பொறுப்பான அதிகாரிகளைக் குறியிட்டு உங்கள் சொந்தக் கணக்கிலிருந்து X-இல் பதிவிடுங்கள். NammaTN அந்தப் பதிவுத் தொடரைக் கண்காணித்து, தீர்வு கிடைக்காவிட்டால் உயர்நிலைக்குக் கொண்டு செல்ல நினைவூட்டும்.",
  "Post on X":
    "X-இல் பதிவிடு",
  "Post on X with image":
    "படத்துடன் X-இல் பதிவிடு",
  "Post text":
    "பதிவின் உரை",
  "Post this report on X first; official responses attach to its posts.":
    "முதலில் இந்தப் புகாரை X-இல் பதிவிடுங்கள்; அதிகாரப்பூர்வ பதில்கள் அதன் பதிவுகளுடன் இணைக்கப்படும்.",
  "Posted":
    "பதிவிடப்பட்டது",
  "POSTED BY A CITIZEN ON X":
    "குடிமகனால் X-இல் பதிவிடப்பட்டது",
  "Posted? Paste the link to your post so it is tracked here":
    "பதிவிட்டீர்களா? இங்கே கண்காணிக்க உங்கள் பதிவின் இணைப்பை ஒட்டுங்கள்",
  "posts":
    "பதிவுகள்",
  "PUBLIC ACCOUNTABILITY ON X":
    "X தளத்தில் பொதுப் பொறுப்புணர்வு",
  "PUBLIC ISSUE RECORD":
    "பொது புகார் பதிவு",
  "Record reply":
    "பதிலைப் பதிவு செய்",
  "Remove from this post:":
    "இந்தப் பதிவிலிருந்து நீக்கு:",
  "Remove link":
    "இணைப்பை நீக்கு",
  "Report a wrong account:":
    "தவறான கணக்கைத் தெரிவிக்கவும்:",
  "Report content":
    "உள்ளடக்கத்தைப் புகார் அளி",
  "Reported · responsible officials tagged":
    "புகாரளிக்கப்பட்டது · பொறுப்பான அதிகாரிகள் குறியிடப்பட்டனர்",
  "Reporter":
    "கருத்தளித்தவர்",
  "Responsible office":
    "பொறுப்பான அலுவலகம்",
  "Save link":
    "இணைப்பைச் சேமி",
  "Send to NammaTN":
    "NammaTN-க்கு அனுப்பு",
  "Share on X to tag the officials":
    "அதிகாரிகளைக் குறியிட X-இல் பகிருங்கள்",
  "Share this report on X":
    "இந்தப் புகாரை X-இல் பகிருங்கள்",
  "Skipped":
    "தவிர்க்கப்பட்டது",
  "Someone else":
    "வேறொருவர்",
  "Still unresolved":
    "இன்னும் தீர்க்கப்படவில்லை",
  "still unresolved, time to escalate":
    "இன்னும் தீர்க்கப்படவில்லை; உயர்நிலைக்குக் கொண்டு செல்லும் நேரம்",
  "Suggest an official’s X handle":
    "அதிகாரியின் X கணக்கைப் பரிந்துரைக்கவும்",
  "Suggest their handle":
    "அவர்களின் கணக்கைப் பரிந்துரைக்கவும்",
  "Supporter":
    "ஆதரவாளர்",
  "Tagged on X":
    "X-இல் குறியிடப்பட்டோர்",
  "Tell us whose, so we can tag it for everyone":
    "யாருடையது எனத் தெரிவியுங்கள்; அனைவருக்கும் குறியிட உதவும்",
  "Text only":
    "உரை மட்டும்",
  "Thank you. Our team will check it against official sources.":
    "நன்றி. எங்கள் குழு இதை அதிகாரப்பூர்வ ஆதாரங்களுடன் சரிபார்க்கும்.",
  "That account is not one of the tags suggested for this report.":
    "அந்தக் கணக்கு இந்தப் புகாருக்குப் பரிந்துரைக்கப்பட்டவற்றில் இல்லை.",
  "That did not work. Check the link and try again.":
    "அது வேலை செய்யவில்லை. இணைப்பைச் சரிபார்த்து மீண்டும் முயலுங்கள்.",
  "That step is not open for this report yet.":
    "இந்தப் புகாருக்கு அந்தப் படி இன்னும் தொடங்கவில்லை.",
  "The link’s account does not match the post’s author.":
    "இணைப்பிலுள்ள கணக்கு, பதிவின் ஆசிரியருடன் பொருந்தவில்லை.",
  "This image is attached when you share to the X app.":
    "X செயலியில் பகிரும்போது இந்தப் படம் இணைக்கப்படும்.",
  "This post does not link to this report. Post it with the report link so people can follow it.":
    "இந்தப் பதிவில் இந்தப் புகாரின் இணைப்பு இல்லை. பிறர் பின்தொடர, புகார் இணைப்புடன் பதிவிடுங்கள்.",
  "This X post is already linked to a report.":
    "இந்த X பதிவு ஏற்கெனவே ஒரு புகாருடன் இணைக்கப்பட்டுள்ளது.",
  "This X post is not public or does not exist.":
    "இந்த X பதிவு பொதுவில் இல்லை அல்லது இல்லவே இல்லை.",
  "to link your post so it is tracked on this page.":
    "இந்தப் பக்கத்தில் கண்காணிக்க உங்கள் பதிவை இணைக்க.",
  "View on X":
    "X-இல் பார்க்க",
  "We will remind you when it is time to post again.":
    "மீண்டும் பதிவிட வேண்டிய நேரத்தில் நினைவூட்டுவோம்.",
  "Where did you see it? (optional link)":
    "இதை எங்கே பார்த்தீர்கள்? (இணைப்பு, விருப்பம்)",
  "Where this account is verified":
    "இந்தக் கணக்கு எங்கே உறுதிப்படுத்தப்பட்டது",
  "Whose account is it?":
    "இது யாருடைய கணக்கு?",
  "Wrong account?":
    "தவறான கணக்கா?",
  "X could not confirm this post right now. Try again shortly.":
    "X இப்போது இந்தப் பதிவை உறுதிப்படுத்த முடியவில்லை. சற்று நேரத்தில் மீண்டும் முயலுங்கள்.",
  "X handle":
    "X கணக்கு",
  "You have already sent this suggestion.":
    "இந்தப் பரிந்துரையை ஏற்கெனவே அனுப்பியுள்ளீர்கள்.",
  "You have sent many suggestions today. Please try again tomorrow.":
    "இன்று பல பரிந்துரைகளை அனுப்பியுள்ளீர்கள். நாளை மீண்டும் முயலுங்கள்.",
  "You post from your own account and are responsible for what you say. Keep it factual and leave out personal details. A post on X is not an official complaint or receipt.":
    "நீங்கள் உங்கள் சொந்தக் கணக்கிலிருந்து பதிவிடுகிறீர்கள்; நீங்கள் சொல்வதற்கு நீங்களே பொறுப்பு. உண்மைகளை மட்டும் குறிப்பிடுங்கள்; தனிப்பட்ட விவரங்களைத் தவிர்க்கவும். X பதிவு அதிகாரப்பூர்வப் புகாரோ ஒப்புகையோ அல்ல.",
  "Your post is linked. Thank you for keeping this visible.":
    "உங்கள் பதிவு இணைக்கப்பட்டது. இதைப் பொதுக் கவனத்தில் வைத்திருப்பதற்கு நன்றி.",
};

function escapeStrings(s) {
  return s.replace(/\\/g, "\\\\").replace(/"/g, '\\"').replace(/\n/g, "\\n");
}

function buildEn() {
  // English: key == value (identity table), so a missing ta key still falls back
  // cleanly and English explicitly renders English even if device lang is Tamil.
  return Object.keys(MAP)
    .map((k) => `"${escapeStrings(k)}" = "${escapeStrings(k)}";`)
    .join("\n");
}

function buildTa() {
  return Object.entries(MAP)
    .map(([k, v]) => `"${escapeStrings(k)}" = "${escapeStrings(v)}";`)
    .join("\n");
}

const header = "/* NammaTN — generated from web TA dictionary. Do not hand-edit; regen via gen_localization.mjs. */\n\n";

mkdirSync("NammaTN/Resources/en.lproj", { recursive: true });
mkdirSync("NammaTN/Resources/ta.lproj", { recursive: true });
writeFileSync("NammaTN/Resources/en.lproj/Localizable.strings", header + buildEn() + "\n");
writeFileSync("NammaTN/Resources/ta.lproj/Localizable.strings", header + buildTa() + "\n");
console.log(`Wrote ${Object.keys(MAP).length} keys to en.lproj + ta.lproj`);
