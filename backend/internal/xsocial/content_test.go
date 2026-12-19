package xsocial

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestComposeDraftFitsBudgetAndKeepsMentions(t *testing.T) {
	long := []string{strings.Repeat("Road damage ", 100), strings.Repeat("தெருவிளக்கு பழுதாக உள்ளது ", 100), strings.Repeat("🚧", 300)}
	for _, stage := range []string{StageInitial, StageFollowup, StageEscalationMinister, StageEscalationCM, StageResolution, StageSupporter} {
		for _, lang := range []string{"en", "ta"} {
			for _, title := range long {
				d, err := ComposeDraft(DraftInput{Base: "https://nammatn.in", IssueID: 42, Stage: stage, Lang: lang, Title: title, Place: "Ward 12, Chennai", Days: 14, Mentions: []string{"chennaicorp", "CMOTamilnadu"}})
				if err != nil {
					t.Fatalf("%s/%s: %v", stage, lang, err)
				}
				if d.Weighted > MaxWeighted {
					t.Fatalf("%s/%s over budget: %d", stage, lang, d.Weighted)
				}
				if !strings.Contains(d.Text, "@chennaicorp") || !strings.Contains(d.Text, "@CMOTamilnadu") {
					t.Fatalf("mentions dropped: %q", d.Text)
				}
				if d.URL != "https://nammatn.in/i/42" {
					t.Fatalf("unexpected link %s", d.URL)
				}
				u, _ := url.Parse(d.IntentURL)
				if u.Host != "x.com" || u.Query().Get("url") != d.URL || u.Query().Get("text") != d.Text {
					t.Fatalf("bad intent %s", d.IntentURL)
				}
			}
		}
	}
}

func TestComposeDraftNeutralisesInjectedMentionsAndLinks(t *testing.T) {
	d, err := ComposeDraft(DraftInput{Base: "https://nammatn.in", IssueID: 7, Stage: StageInitial, Title: "Call @random see https://evil.test #spam ‮", Mentions: []string{"bad handle!", "ok_handle", "OK_HANDLE"}})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(d.Text, "@random") || strings.Contains(d.Text, "evil.test") || strings.Contains(d.Text, "#spam") || strings.Contains(d.Text, "‮") {
		t.Fatalf("unsafe text: %q", d.Text)
	}
	if len(d.Mentions) != 1 || d.Mentions[0] != "ok_handle" {
		t.Fatalf("mentions not sanitised: %v", d.Mentions)
	}
	if _, err := ComposeDraft(DraftInput{Base: "https://nammatn.in", IssueID: 7, Stage: "bogus"}); err == nil {
		t.Fatal("unknown stage accepted")
	}
	r, err := ComposeDraft(DraftInput{Base: "https://nammatn.in", IssueID: 7, Stage: StageFollowup, Title: "x", InReplyTo: "123"})
	if err != nil || !strings.Contains(r.IntentURL, "in_reply_to=123") {
		t.Fatalf("reply target missing: %v %s", err, r.IntentURL)
	}
}

func TestParsePostURL(t *testing.T) {
	ok := map[string][2]string{
		"https://x.com/Citizen_1/status/1850000000000000001?s=46&t=abc": {"Citizen_1", "1850000000000000001"},
		"https://twitter.com/citizen/status/123/photo/1":                {"citizen", "123"},
		"https://mobile.twitter.com/citizen/status/123":                 {"citizen", "123"},
		"https://x.com/i/web/status/555":                                {"", "555"},
		"https://x.com/i/status/556":                                    {"", "556"},
	}
	for raw, want := range ok {
		h, id, err := ParsePostURL(raw)
		if err != nil || h != want[0] || id != want[1] {
			t.Fatalf("%s → %q %q %v", raw, h, id, err)
		}
	}
	for _, bad := range []string{"https://evil.test/a/status/1", "https://x.com/a", "javascript:alert(1)", "https://x.com/a/status/abc", "ftp://x.com/a/status/1"} {
		if _, _, err := ParsePostURL(bad); err == nil {
			t.Fatalf("accepted %s", bad)
		}
	}
}

func TestOEmbedFetchAndIssueReference(t *testing.T) {
	tco := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/abc" {
			w.Header().Set("Location", "https://nammatn.in/i/42")
			w.WriteHeader(http.StatusMovedPermanently)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer tco.Close()
	oe := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Query().Get("url"), "/i/status/99") {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"author_name":"A Citizen","author_url":"https://x.com/citizen_a","html":"<blockquote class=\"twitter-tweet\"><p lang=\"en\" dir=\"ltr\">Broken streetlight &amp; dark road <a href=\"https://x.com/chennaicorp\">@chennaicorp</a><br>see <a href=\"https://t.co/abc\">https://t.co/abc</a></p>&mdash; A Citizen (@citizen_a) <a href=\"https://x.com/citizen_a/status/99\">Nov 4, 2026</a></blockquote>"}`))
	}))
	defer oe.Close()
	o := NewOEmbed()
	o.Endpoint = oe.URL
	p, err := o.Fetch(context.Background(), "99")
	if err != nil {
		t.Fatal(err)
	}
	if p.AuthorHandle != "citizen_a" || p.AuthorName != "A Citizen" || !strings.HasPrefix(p.Text, "Broken streetlight & dark road @chennaicorp\nsee") {
		t.Fatalf("parsed %+v", p)
	}
	if _, err := o.Fetch(context.Background(), "100"); err != ErrPostNotFound {
		t.Fatalf("missing post: %v", err)
	}
	// Resolve the wrapped link through the fake shortener.
	tcoURL, _ := url.Parse(tco.URL)
	o.Shortener = tcoURL.Hostname()
	p.Links = []string{tco.URL + "/none", tco.URL + "/abc"}
	if !o.ReferencesIssue(context.Background(), p, "https://nammatn.in", 42) {
		t.Fatal("wrapped issue link not resolved")
	}
	if o.ReferencesIssue(context.Background(), p, "https://nammatn.in", 4) {
		t.Fatal("other issue matched")
	}
	p.Links = []string{"https://nammatn.in/issues/42"}
	if !o.ReferencesIssue(context.Background(), p, "https://nammatn.in", 42) {
		t.Fatal("direct issue link not recognised")
	}
	if !mentionsIssue("see nammatn.in/i/42.", "nammatn.in", 42) || mentionsIssue("nammatn.in/i/420", "nammatn.in", 42) {
		t.Fatal("text reference check wrong")
	}
	if !issueURL("https://nammatn.in/i/42", "nammatn.in", 42) || issueURL("https://nammatn.in.evil.test/i/42", "nammatn.in", 42) {
		t.Fatal("issue URL host check wrong")
	}
}

func TestComposeDraftVersionsLinkPerCardStage(t *testing.T) {
	d, err := ComposeDraft(DraftInput{Base: "https://nammatn.in", IssueID: 9, Stage: StageSupporter, CardStage: StageEscalationCM, Title: "x"})
	if err != nil || d.URL != "https://nammatn.in/i/9?s=escalation_cm" {
		t.Fatalf("stage link: %v %s", err, d.URL)
	}
	if !issueURL(d.URL, "nammatn.in", 9) {
		t.Fatal("versioned link no longer recognised as this issue")
	}
	d, _ = ComposeDraft(DraftInput{Base: "https://nammatn.in", IssueID: 9, Stage: StageInitial, CardStage: StageInitial, Title: "x"})
	if d.URL != "https://nammatn.in/i/9" {
		t.Fatalf("initial link should be bare: %s", d.URL)
	}
}

func TestComposePetitionDraft(t *testing.T) {
	long := strings.Repeat("நீண்ட பொது நூலகக் கோரிக்கை ", 30)
	handles := []string{"abcdefghijklmn1", "abcdefghijklmn2", "abcdefghijklmn3", "abcdefghijklmn4", "abcdefghijklmn5", "abcdefghijklmn6"}
	for _, lang := range []string{"en", "ta"} {
		d, err := ComposePetitionDraft(PetitionInput{Base: "https://nammatn.in/", ID: 12, Lang: lang, Title: long, Place: long, Signatures: 2000, Mentions: handles})
		if err != nil {
			t.Fatalf("%s: %v", lang, err)
		}
		if d.Weighted > MaxWeighted || d.Weighted != WeightedLength(d.Text)+1+LinkWeight {
			t.Fatalf("%s: weighted %d", lang, d.Weighted)
		}
		if len(d.Mentions) != MaxMentions || !strings.Contains(d.Text, "…") || !strings.Contains(d.Text, "2000 ") {
			t.Fatalf("%s: %q", lang, d.Text)
		}
		// Every post says where the people signed: never read as a Government petition.
		if !strings.Contains(d.Text, map[string]string{"en": "signed on NammaTN Makkal Arangam:", "ta": "நம்ம TN மக்கள் அரங்கத்தில் 2000 பேர்"}[lang]) {
			t.Fatalf("%s: does not name NammaTN Makkal Arangam: %q", lang, d.Text)
		}
		for _, h := range d.Mentions {
			if !strings.Contains(d.Text, "@"+h) {
				t.Fatalf("%s: lost tag %s in %q", lang, h, d.Text)
			}
		}
		if d.URL != "https://nammatn.in/makkal-arangam/12" || !strings.Contains(d.IntentURL, "x.com/intent/post") {
			t.Fatalf("%s: link %q", lang, d.URL)
		}
	}

	d, err := ComposePetitionDraft(PetitionInput{Base: "https://nammatn.in", ID: 1, Lang: "en", Signatures: 25,
		Title: "Reply to @random at https://evil.test #now {mentions}.", Mentions: []string{"ok_handle"}})
	if err != nil {
		t.Fatal(err)
	}
	if want := "25 people signed on NammaTN Makkal Arangam: Reply to random at now {mentions}. @ok_handle please respond. #NammaTN"; d.Text != want {
		t.Fatalf("text = %q, want %q", d.Text, want)
	}

	// The longer template still leaves room for a full-length title, a place and
	// three long handles in either language.
	title := "Open every public library in Tamil Nadu on Sundays and on public holidays"
	three := handles[:3]
	for _, lang := range []string{"en", "ta"} {
		d, err := ComposePetitionDraft(PetitionInput{Base: "https://nammatn.in", ID: 123456, Lang: lang, Title: title,
			Place: "Thiruvallur", Signatures: 500000, Mentions: three})
		if err != nil {
			t.Fatalf("%s: %v", lang, err)
		}
		if !strings.Contains(d.Text, title+", Thiruvallur.") || d.Weighted > MaxWeighted {
			t.Fatalf("%s: title or place was cut: %q (%d)", lang, d.Text, d.Weighted)
		}
	}
}
