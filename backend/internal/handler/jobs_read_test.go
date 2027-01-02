package handler

import (
	"encoding/json"
	"testing"

	"nammatn/backend/internal/jobdata"
	"nammatn/backend/internal/store"
)

func TestJobRowSaysWhoCanApply(t *testing.T) {
	n := &store.JobRow{Notice: jobdata.Notice{ID: "a", Source: "district-karur"}}
	if jobRowOf(n, "2027-01-02").Read != nil {
		t.Error("nobody has read it")
	}
	n.Reading = &jobdata.Reading{Kind: jobdata.ReadPosts, Posts: []jobdata.Post{{Name: jobdata.Text{En: "Driver", Ta: "ஓட்டுநர்"}, Age: &jobdata.Age{Others: 42}}}}
	raw, err := json.Marshal(jobRowOf(n, "2027-01-02").Read)
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Posts []struct {
			Name jobdata.Text
			Age  struct {
				SC   int
				Text jobdata.Text
			}
		}
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if p := got.Posts[0]; p.Name.En != "Driver" || p.Age.SC != 42 || p.Age.Text.En != "Age up to 41" {
		t.Errorf("%s", raw)
	}
}

func TestJobQuestions(t *testing.T) {
	keys := ""
	for _, q := range jobQuestions() {
		keys += q.Key + " "
	}
	if keys != "age passed ug pg phd speciality training years gender community " {
		t.Error(keys)
	}
}
