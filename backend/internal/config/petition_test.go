package config

import (
	"slices"
	"testing"
)

func TestPetitionMilestonesFromEnv(t *testing.T) {
	for raw, want := range map[string][]int{
		"":            nil,
		"25,100,500":  {25, 100, 500},
		" 5 , 10 ":    {5, 10},
		"7":           {7},
		"100,100":     nil,
		"500,100":     nil,
		"0,10":        nil,
		"-5":          nil,
		"25,abc":      nil,
		"25,,100":     nil,
		"1,2,3,4,5,6": nil,
		"1,2,3,4,5":   {1, 2, 3, 4, 5},
	} {
		t.Setenv("PETITION_MILESTONES_DISTRICT", raw)
		if got := Load().Petition.MilestonesDistrict; !slices.Equal(got, want) {
			t.Errorf("%q = %v, want %v", raw, got, want)
		}
	}
	t.Setenv("PETITION_MILESTONES_STATEWIDE", "100,500,2000")
	if got := Load().Petition.MilestonesStatewide; !slices.Equal(got, []int{100, 500, 2000}) {
		t.Errorf("statewide = %v", got)
	}
}

func TestOfficialMakkalArangamURLFromEnv(t *testing.T) {
	for raw, want := range map[string]string{
		"":                                  "",
		"  ":                                "",
		"https://makkalarangam.tn.gov.in/":  "https://makkalarangam.tn.gov.in/",
		" https://tn.gov.in/makkal-arangam": "https://tn.gov.in/makkal-arangam",
		"http://makkalarangam.tn.gov.in":    "",
		"javascript:alert(1)":               "",
		"makkalarangam.tn.gov.in":           "",
		"https://":                          "",
		"https://user:pw@tn.gov.in/":        "",
	} {
		t.Setenv("OFFICIAL_MAKKAL_ARANGAM_URL", raw)
		if got := Load().App.OfficialMakkalArangamURL; got != want {
			t.Errorf("%q = %q, want %q", raw, got, want)
		}
	}
}
