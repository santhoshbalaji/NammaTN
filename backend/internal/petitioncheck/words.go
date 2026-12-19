package petitioncheck

// The word lists behind the two soft warnings, in one place. Give the plain
// form; forms (check.go) adds the plural and the Tamil case endings.
var (
	// An application or benefit, and someone speaking for themselves.
	benefitWords = []string{
		"patta", "certificate", "pension", "ration card", "scheme", "loan", "subsidy", "compensation", "scholarship",
		"பட்டா", "சான்றிதழ்", "ஓய்வூதியம்", "திட்டம்", "கடன்", "மானியம்", "இழப்பீடு", "உதவித்தொகை",
	}
	firstPersonWords = []string{
		"my", "me", "i applied", "i have applied",
		"enakku", "ennaku", "en magan", "en magal", "en paiyan", "en ponnu", "en kudumbam", "ennudaya",
		"எனக்கு", "எனது", "என்னுடைய", "என் மகன்", "என் மகள்", "என் குடும்ப", "விண்ணப்பித்தேன்",
	}
	// Applying for something, in English, Romanized Tamil and Tamil.
	applicationWords = []string{
		"apply", "applied", "application", "apply panni",
		"விண்ணப்ப",
	}
	// Kept waiting.
	waitingWords = []string{
		"waiting", "pending", "years", "months", "no reply", "no response", "agathu", "aagudhu", "warala", "varala",
		"மாதங்களாக", "ஆண்டுகளாக", "வருடங்களாக", "காத்திருக்கிறேன்", "நிலுவை",
	}
	// A group speaking, which makes waiting a shared grievance.
	collectiveWords = []string{
		"we", "our", "us", "residents", "people", "villagers", "students", "farmers",
		"எங்கள்", "நாங்கள்", "மக்கள்", "மாணவர்கள்", "விவசாயிகள்",
	}

	// Something broken, and where.
	faultWords = []string{
		"broken", "not working", "pothole", "garbage", "leak",
		"பழுது", "குப்பை", "பள்ளம்",
	}
	localityWords = []string{
		"street", "ward", "village",
		"தெரு", "கிராமம்",
	}
)
