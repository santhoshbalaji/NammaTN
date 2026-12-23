package jobdata

import (
	"os"
	"slices"
	"strings"
	"testing"
)

func parseFile(t *testing.T, key, file string) []Notice {
	t.Helper()
	b, err := os.ReadFile("testdata/" + file)
	if err != nil {
		t.Fatal(err)
	}
	ns, err := SourceByKey(key).Parse(string(b))
	if err != nil {
		t.Fatal(err)
	}
	return ns
}

func names(ts []Text) string {
	out := make([]string, len(ts))
	for i, x := range ts {
		out[i] = x.En
	}
	return strings.Join(out, "; ")
}

func TestSources(t *testing.T) {
	seen := map[string]bool{}
	districts := 0
	for _, s := range Sources {
		if seen[s.Key] || s.Name.En == "" || s.Name.Ta == "" || strings.HasPrefix(s.Name.Ta, " ") {
			t.Errorf("%q: used twice, or without a name", s.Key)
		}
		seen[s.Key] = true
		if s.District != "" {
			districts++
		}
	}
	if districts != 38 {
		t.Errorf("%d districts", districts)
	}
}

func TestDistrictPage(t *testing.T) {
	ns := parseFile(t, "district-coimbatore", "coimbatore.html")
	if len(ns) != 5 { // the list of selected nurses is not a job
		t.Fatalf("%d notices: %+v", len(ns), ns)
	}
	n := ns[0]
	if n.Title != "Case Worker Recruitment – Child Helpline 1098, District Child Protection Unit, Coimbatore" || names(n.Posts) != "Case Worker" ||
		n.Group != GroupWelfare || n.Posted != "2026-12-23" || n.LastDate != "2027-01-09" || !n.Contract ||
		!strings.HasPrefix(n.URL, "https://cdn.s3waas.gov.in/") || !strings.HasSuffix(n.FormURL, "17980130729280.pdf") {
		t.Errorf("%+v", n)
	}
	if got := names(ns[3].Posts); ns[3].Group != GroupHealth || got != "Dispenser; Therapeutic Assistant; Multipurpose Worker; Lab cum Store Assistant; Occupational Therapist; Hospital Worker" {
		t.Errorf("%s: %s", ns[3].Group, got)
	}
	if names(ns[4].Posts) != "Jeep Driver" || ns[4].Group != GroupPanchayat {
		t.Errorf("%+v", ns[4])
	}
	again := parseFile(t, "district-coimbatore", "coimbatore.html")
	if again[0].ID != n.ID || ns[1].ID == n.ID {
		t.Error("the id must stay the same, and be one notice's own")
	}
}

func TestDistrictPageWithoutNotices(t *testing.T) {
	s := SourceByKey("district-chennai")
	if ns, err := s.Parse(`<p>Sorry, no notice matched this category.<p>`); err != nil || len(ns) != 0 {
		t.Errorf("%v %v", ns, err)
	}
	if _, err := s.Parse(`<h1>Down for maintenance</h1>`); err == nil {
		t.Error("a page without a list must not empty the district")
	}
}

func row(title, detail, from, to, files string) string {
	return "<table><tr><td>" + title + "</td><td><p>" + detail + "</p></td><td>" + from + "</td><td>" + to + "</td><td>" + files + "</td></tr></table>"
}

func TestDistrictDates(t *testing.T) {
	s := SourceByKey("district-ariyalur")
	one := func(page string) Notice {
		t.Helper()
		ns, err := s.Parse(page)
		if err != nil || len(ns) != 1 {
			t.Fatalf("%v %v", ns, err)
		}
		return ns[0]
	}
	// The notice's own last date and hour win over the table's.
	n := one(row("Recruitment", "Outreach. Last Date for Apply : 28.12.2026 , Time 5.45 PM", "11/12/2026", "31/12/2026", ""))
	if n.LastDate != "2026-12-28" || n.LastTime != "17:45" || n.URL != s.URL {
		t.Errorf("%+v", n)
	}
	// The day a notice leaves the site is not a last date.
	n = one(row("Recruitment", "Driver", "12/10/2026", "12/10/2027", ""))
	if n.LastDate != "" || !n.Open("2026-11-10T09:00") || n.Open("2026-11-12T09:00") {
		t.Errorf("%+v", n)
	}
	// A link to another site is not followed, and a form alone is the notice.
	n = one(row("Recruitment", "", "11/12/2026", "28/12/2026", `<a href="https://example.com/x.pdf">View</a><a href="https://cdn.s3waas.gov.in/a/f.pdf">Application</a>`))
	if n.URL != "https://cdn.s3waas.gov.in/a/f.pdf" || n.FormURL != "" {
		t.Errorf("%+v", n)
	}
}

func TestNotJobs(t *testing.T) {
	s := SourceByKey("district-karur")
	for _, title := range []string{
		"Staff Nurse Recruitment –Tentative Provisional List of Selected Candidates", "Staff Nurse Recruitment-Selected Candidates 2026-2027",
		"Submission of the List of Selected Candidates for the 06 Temporary Staff Nurse Posts", "Temporary appointment order for the post of Record Clerk",
		"District Health Society Submission of Pending Documents by Applicants", "Staff Nurse interview call letter", "Driver recruitment cancelled", "Lab Technician – Results",
	} {
		if ns, _ := s.Parse(row(title, title, "22/12/2026", "10/01/2027", "")); len(ns) != 0 {
			t.Errorf("%q is not a job", title)
		}
	}
	for _, title := range []string{
		"Applications are invited from eligible candidates to fill vacant positions", "Notification for Inclusion in the Panel of “Eminent Senior Advocates”",
		"Theni Medical College – temporary lab technician Vacancy 12.12.2026", "Last date extended – Data Entry Operator",
	} {
		if ns, _ := s.Parse(row(title, "", "12/12/2026", "10/01/2027", "")); len(ns) != 1 || strings.HasSuffix(ns[0].Title, "2026") {
			t.Errorf("%q: %+v", title, ns)
		}
	}
}

func TestPosts(t *testing.T) {
	for text, want := range map[string]string{
		"Interns / Naturalists for biodiversity survey":                              "Intern / Naturalist (nature conservation)",
		"ED Secretary (Staff Nurse), Lab Technician Gr-II &amp; Data Entry Operator": "Staff Nurse; Lab Technician; Data Entry Operator",
		"District Child Protection Officer, Second Floor":                            "",
		"Siddha Medical Officer (PG) – 1 post, Ayush Medical Officer – 1 post":       "Siddha Doctor; AYUSH Medical Officer",
		"Assistant-cum-Data Entry Operator – 1 Vacancy":                              "Assistant cum Data Entry Operator",
	} {
		if got := names(postsIn(text)); got != want {
			t.Errorf("%q: %q", text, got)
		}
	}
	for _, x := range posts {
		if !slices.ContainsFunc([]rune(x.name.Ta), func(r rune) bool { return r >= 0x0B80 && r <= 0x0BFF }) {
			t.Errorf("%s has no Tamil name", x.name.En)
		}
	}
}

func TestBoards(t *testing.T) {
	const now = "2026-12-23T20:00"
	ns := parseFile(t, keyTNPSC, "tnpsc.html")
	if len(ns) != 3 || !ns[0].Open(now) || ns[0].LastDate != "2027-01-06" || ns[0].Number != "14/2026" || ns[0].TitleTa == "" ||
		!strings.Contains(ns[0].URL, "/index.aspx?notid=") || !strings.Contains(ns[0].URLTa, "/indextamil.aspx?notid=") {
		t.Errorf("%+v", ns)
	}
	if g4 := ns[1]; g4.Open(now) || !g4.Ahead(now) || g4.Exam != "2027-01-10" || !strings.Contains(g4.TitleTa, "தொகுதி IV") {
		t.Errorf("%+v", g4)
	}
	ns = parseFile(t, keyPlanner, "planner.html")
	if len(ns) != 7 || !ns[0].Planned || ns[0].Posted != "2027-04-05" || ns[0].Exam != "2027-06-20" || ns[0].Open("2027-04-05T09:00") || ns[0].Ahead("2027-04-06T09:00") {
		t.Errorf("%+v", ns)
	}
	for _, n := range ns {
		if n.TitleTa == "" {
			t.Errorf("%q has no Tamil name", n.Title)
		}
	}
	ns = parseFile(t, keyTRB, "trb.html")
	if len(ns) != 14 || ns[0].Exam != "2026-12-20" || ns[0].Ahead(now) || !strings.HasPrefix(ns[0].URL, "https://www.trb.tn.gov.in/morenotification.php?id=02/2026") {
		t.Errorf("%d %+v", len(ns), ns[0])
	}
	ns = parseFile(t, keyUPSC, "upsc.html")
	for _, n := range ns {
		if strings.Contains(n.Title, "LDCE") {
			t.Errorf("%q is for people in the service", n.Title)
		}
	}
	if n := ns[0]; n.LastDate != "2026-12-24" || n.LastTime != "18:00" || !n.Open("2026-12-24T17:59") || n.Open("2026-12-24T18:00") || n.Number != "04/2027" {
		t.Errorf("%+v", n)
	}
	for _, key := range []string{keyTNPSC, keyPlanner, keyTRB, keyUPSC} {
		if _, err := SourceByKey(key).Parse("<html>maintenance</html>"); err == nil {
			t.Errorf("%s: an empty page must be an error", key)
		}
	}
}
