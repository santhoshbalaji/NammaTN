package heritagedata

// VisitInfo contains only schedules or fees supported by a reviewed official
// site. Empty values mean unverified, not closed or free. Display the source
// review date and remind visitors to confirm availability before travelling.
type VisitInfo struct{ Hours, Entry, Access string }

func VisitFor(slug string) VisitInfo { return reviewedVisitInfo[slug] }

// Schedules published by the responsible institution or official Tourism page,
// reviewed on 13 October 2026. No promise of day-of-visit availability.
var reviewedVisitInfo = map[string]VisitInfo{
	"keeladi-excavation-site": {Hours: "Monday, Wednesday–Friday 10:00–18:00; Saturday–Sunday 10:00–19:00. Closed Tuesdays and national holidays.", Entry: "Indian adults ₹15; children aged 5–12 ₹10; students ₹5. Foreign adults ₹50; children aged 5–12 ₹25."},
	"padmanabhapuram-palace":  {Hours: "09:00–12:30 and 14:00–16:30. Closed Mondays."},
	"fort-st-george-chennai":  {Hours: "Fort Museum 09:00–17:00. Closed Fridays.", Entry: "Ticketed museum"},
	"vainu-bappu-observatory": {Hours: "Public visits every Saturday, 14:00–21:00. Evening stargazing depends on clear skies.", Entry: "₹50 per person; children under 12 free. Tickets 14:00–16:30; evening-only tickets 18:30–19:15."},
}
