package handler

import (
	"encoding/json"
	"strings"
	"testing"

	"nammatn/backend/internal/damdata"
	"nammatn/backend/internal/holidays"
	"nammatn/backend/internal/store"
	"nammatn/backend/internal/webpush"
)

type alertJSON struct {
	Notification struct {
		Title, Body, Lang string
		Data              struct {
			OnActionClick struct {
				Default struct{ Operation, URL string }
			}
		}
	}
}

func readAlert(t *testing.T, raw []byte) alertJSON {
	t.Helper()
	var a alertJSON
	if err := json.Unmarshal(raw, &a); err != nil {
		t.Fatalf("%v in %s", err, raw)
	}
	return a
}

func TestAreaAlertText(t *testing.T) {
	salem := &store.Area{ID: 22, Slug: "salem", Name: "Salem", NameLocal: "சேலம்"}
	erode := &store.Area{ID: 8, Slug: "erode", Name: "Erode", NameLocal: "ஈரோடு"}
	full := &areaNews{area: salem, fullDams: []*damdata.Entry{damdata.BySlug("mettur-dam")}, pct: map[string]float64{"mettur-dam": 99.7}, officerN: 2}
	quiet := &areaNews{area: erode}
	petition := &areaNews{area: erode, petitionN: 1, petitions: []store.AreaPetition{{Title: "Repair the bus stand"}}}
	pongal, _ := holidays.On("2027-01-15")
	ramzan, _ := holidays.On("2027-03-10")
	banks, _ := holidays.On("2027-04-01")

	for _, c := range []struct {
		name        string
		ta          bool
		holiday     *holidays.Day
		list        []*areaNews
		title, body string
		url         string
	}{
		{"one district", false, nil, []*areaNews{full}, "New in Salem", "Salem: Mettur Dam is 99% full; 2 posts have new officers", "/my-area?district=salem"},
		{"one district, Tamil", true, nil, []*areaNews{full}, "புதிய செய்தி: சேலம்", "சேலம்: மேட்டூர் அணை 99% நிரம்பியுள்ளது; 2 பதவிகளுக்குப் புதிய அலுவலர்கள்", "/my-area?district=salem"},
		{"two districts", false, nil, []*areaNews{quiet, full}, "New in your districts", "Salem: Mettur Dam is 99% full; 2 posts have new officers", "/my-area"},
		{"holiday only", false, &pongal, []*areaNews{quiet}, "Holiday tomorrow: Pongal", "Government offices are closed.", "/my-area?district=erode"},
		{"moon", false, &ramzan, []*areaNews{quiet}, "Holiday tomorrow: Ramzan", "Government offices are closed. The day can move by one when the moon is sighted.", "/my-area?district=erode"},
		{"banks", true, &banks, []*areaNews{quiet}, "நாளை வங்கிகள் மூடப்பட்டிருக்கும்", "அரசு அலுவலகங்கள் திறந்திருக்கும்.", "/my-area?district=erode"},
		{"holiday and news", false, &pongal, []*areaNews{petition}, "Holiday tomorrow: Pongal", "Erode: new petition: Repair the bus stand", "/my-area?district=erode"},
	} {
		n := readAlert(t, areaAlert(c.ta, c.holiday, c.list)).Notification
		if n.Title != c.title || n.Body != c.body || n.Data.OnActionClick.Default.URL != c.url {
			t.Errorf("%s: got %q / %q / %q", c.name, n.Title, n.Body, n.Data.OnActionClick.Default.URL)
		}
	}
	if raw := areaAlert(false, nil, []*areaNews{quiet}); raw != nil {
		t.Errorf("nothing new, but wrote %s", raw)
	}

	// Five districts with long Tamil petition titles still fit in one message.
	var many []*areaNews
	for range store.MaxFollows {
		many = append(many, &areaNews{area: salem, petitionN: 1, petitions: []store.AreaPetition{{Title: strings.Repeat("பேருந்து நிலையம் ", 20)}}})
	}
	if raw := areaAlert(true, &pongal, many); raw == nil || len(raw) > webpush.MaxPayload {
		t.Errorf("the longest alert has %d bytes", len(raw))
	}
}

func TestDamJustFull(t *testing.T) {
	low, high := 80.0, 95.0
	base := store.DamLevel{Day: "2026-12-22", CapacityMcft: 93470, Pct: 91, Peak14: &low}
	for name, c := range map[string]struct {
		edit func(*store.DamLevel)
		want bool
	}{
		"newly full":         {func(*store.DamLevel) {}, true},
		"full all week":      {func(l *store.DamLevel) { l.Peak14 = &high }, false},
		"no earlier reading": {func(l *store.DamLevel) { l.Peak14 = nil }, false},
		"yesterday's report": {func(l *store.DamLevel) { l.Day = "2026-12-21" }, false},
		"small dam":          {func(l *store.DamLevel) { l.CapacityMcft = 90 }, false},
		"not full":           {func(l *store.DamLevel) { l.Pct = 89.9 }, false},
	} {
		l := base
		c.edit(&l)
		if got := damJustFull(&l, "2026-12-22"); got != c.want {
			t.Errorf("%s: %v", name, got)
		}
	}
	if damJustFull(nil, "2026-12-22") {
		t.Error("no reading, but full")
	}
}

func TestDamDistrictsAreTheDistrictPages(t *testing.T) {
	if len(damDistrict) != 38 {
		t.Errorf("%d districts", len(damDistrict))
	}
	for i := range damdata.Dams {
		if e := &damdata.Dams[i]; damDistrict[e.District].Ta == "" {
			t.Errorf("%s: unknown district %q", e.Slug, e.District)
		}
	}
}

func TestSEODamPage(t *testing.T) {
	last := 60.0
	day := &store.DamDay{Day: "2026-12-22", Dams: map[string]*store.DamLevel{
		"mettur-dam": {Day: "2026-12-22", LevelFt: 62.21, FullFt: 120, StorageMcft: 26362, CapacityMcft: 93470, Pct: 28.2, LastYear: &last},
	}}
	for i := range damdata.Dams {
		for _, ta := range []bool{false, true} {
			p := seoDamPage(damdata.Dams[i].Slug, day, seoI18n{ta: ta})
			if p == nil || strings.Contains(p.Title+p.Description, "{") || len([]rune(p.Title)) > 66 || len([]rune(p.Description)) > 158 {
				t.Errorf("%s: %+v", damdata.Dams[i].Slug, p)
			}
		}
	}
	p := seoDamPage("mettur-dam", day, seoI18n{})
	if p.Title != "Mettur Dam water level today" || !strings.Contains(p.Description, "on 22 December 2026: 62.21 ft. It holds 28% of its capacity.") {
		t.Errorf("got %q / %q", p.Title, p.Description)
	}
	if seoDamPage("no-such-dam", day, seoI18n{}) != nil {
		t.Error("a page for an unknown dam")
	}
}
