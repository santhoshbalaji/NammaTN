// Package holidays lists the public holidays of the Tamil Nadu Government.
package holidays

// Day is one public holiday.
type Day struct {
	Date      string `json:"date"` // YYYY-MM-DD
	Name      string `json:"name"`
	NameLocal string `json:"nameLocal"`
	// Banks: only banks are closed, government offices are open.
	Banks bool `json:"banks,omitempty"`
	// Moon: the day can move by one when the moon is sighted.
	Moon bool `json:"moon,omitempty"`
}

// The order for 2027. Add the order for the next year when it comes out
// (usually October or November).
const (
	Order     = "G.O. (Ms) No. 613, Public (Miscellaneous), 6 October 2026"
	OrderURL  = "https://cms.tn.gov.in/cms_migrated/document/GO/public_e_613_2026.pdf"
	ListUntil = "2027-12-31"
)

// All holidays, in date order. Christmas 2026 is from G.O. (Ms) No. 708 of
// 11 November 2025; the rest are the 24 entries of G.O. 613.
var All = []Day{
	{Date: "2026-12-25", Name: "Christmas", NameLocal: "கிறிஸ்துமஸ்"},
	{Date: "2027-01-01", Name: "New Year’s Day", NameLocal: "ஆங்கிலப் புத்தாண்டு"},
	{Date: "2027-01-15", Name: "Pongal", NameLocal: "பொங்கல்"},
	{Date: "2027-01-16", Name: "Thiruvalluvar Day", NameLocal: "திருவள்ளுவர் நாள்"},
	{Date: "2027-01-17", Name: "Uzhavar Thirunal", NameLocal: "உழவர் திருநாள்"},
	{Date: "2027-01-22", Name: "Thai Poosam", NameLocal: "தைப்பூசம்"},
	{Date: "2027-01-26", Name: "Republic Day", NameLocal: "குடியரசு நாள்"},
	{Date: "2027-03-10", Name: "Ramzan", NameLocal: "ரம்ஜான்", Moon: true},
	{Date: "2027-03-26", Name: "Good Friday", NameLocal: "புனித வெள்ளி"},
	{Date: "2027-04-01", Name: "Banks close their yearly accounts", NameLocal: "வங்கிகளின் ஆண்டுக் கணக்கு முடிவு", Banks: true},
	{Date: "2027-04-07", Name: "Telugu New Year’s Day", NameLocal: "தெலுங்குப் புத்தாண்டு"},
	{Date: "2027-04-14", Name: "Tamil New Year’s Day and Dr. B.R. Ambedkar’s Birthday", NameLocal: "தமிழ்ப் புத்தாண்டு, டாக்டர் பி.ஆர். அம்பேத்கர் பிறந்தநாள்"},
	{Date: "2027-04-19", Name: "Mahaveer Jayanthi", NameLocal: "மகாவீர் ஜெயந்தி"},
	{Date: "2027-05-01", Name: "May Day", NameLocal: "மே நாள்"},
	{Date: "2027-05-17", Name: "Bakrid", NameLocal: "பக்ரீத்", Moon: true},
	{Date: "2027-06-15", Name: "Muharram", NameLocal: "மொகரம்", Moon: true},
	{Date: "2027-08-15", Name: "Independence Day and Milad-un-Nabi", NameLocal: "சுதந்திர நாள், மிலாது நபி"},
	{Date: "2027-08-25", Name: "Krishna Jayanthi", NameLocal: "கிருஷ்ண ஜெயந்தி"},
	{Date: "2027-09-04", Name: "Vinayakar Chathurthi", NameLocal: "விநாயகர் சதுர்த்தி"},
	{Date: "2027-10-02", Name: "Gandhi Jayanthi", NameLocal: "காந்தி ஜெயந்தி"},
	{Date: "2027-10-08", Name: "Ayutha Pooja", NameLocal: "ஆயுத பூஜை"},
	{Date: "2027-10-09", Name: "Vijaya Dasami", NameLocal: "விஜயதசமி"},
	{Date: "2027-10-28", Name: "Deepavali", NameLocal: "தீபாவளி"},
	{Date: "2027-12-25", Name: "Christmas", NameLocal: "கிறிஸ்துமஸ்"},
}

// Coming returns up to n holidays from day on.
func Coming(day string, n int) []Day {
	out := []Day{}
	for _, d := range All {
		if d.Date >= day && len(out) < n {
			out = append(out, d)
		}
	}
	return out
}

// On returns the holiday of a day.
func On(day string) (Day, bool) {
	for _, d := range All {
		if d.Date == day {
			return d, true
		}
	}
	return Day{}, false
}
