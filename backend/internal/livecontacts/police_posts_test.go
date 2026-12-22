package livecontacts

import (
	"reflect"
	"testing"
)

func TestParsePolicePosts(t *testing.T) {
	page := `<table><tr><th>S.No</th><th>Officer Name</th><th>District Name</th><th>Contact Number</th></tr>
<tr><td colspan="4">SUPERINTENDENT OF POLICE - SP</td></tr>
<tr><td>1</td><td>Thiru Officer Anil Kumar</td><td>Fixture</td><td>1000000001</td></tr>
<tr><td colspan="4">DEPUTY SUPERINTENDENT OF POLICE - DSP</td></tr>
<tr><td>1</td><td>Vaccant</td><td>North</td><td></td></tr>
<tr><td>2</td><td>South</td><td>Thiru Officer Two</td><td></td></tr>
</table><table>
<tr><th>S.No</th><th>Officer Name</th><th>Police Station</th><th>Contact Number</th></tr>
<tr><td colspan="4">NORTH SUB DIVISION POLICE STATIONS</td></tr>
<tr><td>1</td><td>Officer Three</td><td>Fixture Town</td><td>1000000002</td></tr>
<tr><td>2</td><td></td><td>Fixture Taluk</td><td>1000000003</td></tr></table>`
	const dsp = "DEPUTY SUPERINTENDENT OF POLICE"
	want := []PolicePost{
		{Post: "SUPERINTENDENT OF POLICE", Place: "Fixture", Holder: "Officer Anil Kumar"},
		{Post: dsp, Place: "North", Vacant: true},
		{Post: dsp, Place: "South", Holder: "Officer Two"},
		{Post: StationHeadPost, Place: "Fixture Town", SubDivision: "NORTH", Holder: "Officer Three", Station: true},
		{Post: StationHeadPost, Place: "Fixture Taluk", SubDivision: "NORTH", Station: true},
	}
	got := ParsePolicePosts(page)
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}

// "NIL" is a blank cell; Anil and Sunil are people.
func TestIsVacantName(t *testing.T) {
	for _, n := range []string{"NIL", "-NIL-", "Vacant", "Vaccant", "VACANT"} {
		if !IsVacantName(n) {
			t.Errorf("%q should be vacant", n)
		}
	}
	for _, n := range []string{"Anil Kumar", "R. SUNIL", "Akshay Anil", "Vanila"} {
		if IsVacantName(n) {
			t.Errorf("%q is a name", n)
		}
	}
}
