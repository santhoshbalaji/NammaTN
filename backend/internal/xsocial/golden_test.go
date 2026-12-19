package xsocial

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// Issue drafts are public text already on people's timelines; a change to the
// shared fitting code must not alter a byte of them.
func TestIssueDraftsMatchGolden(t *testing.T) {
	titles := []string{
		"", "Pothole", "Broken streetlight near the bus stand, call @someone see https://evil.test #x",
		strings.Repeat("Very long drainage overflow complaint ", 12),
		strings.Repeat("நீண்ட குடிநீர் குழாய் உடைப்பு புகார் ", 14),
		strings.Repeat("🚧", 200),
	}
	places := []string{"", "Ward 12, Chennai", strings.Repeat("Perungavoor village panchayat ", 9)}
	mentions := [][]string{nil, {"chennaicorp", "CMOTamilnadu"}, {"a_very_long_hand1", "bad handle", "@abcdefghijklmno", "ABCDEFGHIJKLMNO", "h3_abcdefghijkl", "h4_abcdefghijkl", "h5_abcdefghijkl", "h6_abcdefghijkl"}}
	for _, stage := range []string{StageInitial, StageFollowup, StageEscalationMinister, StageEscalationCM, StageResolution, StageSupporter} {
		for _, lang := range []string{"en", "ta"} {
			hash := sha256.New()
			for i, title := range titles {
				for _, place := range places {
					for _, m := range mentions {
						in := DraftInput{Base: "https://nammatn.in/", IssueID: 42, Stage: stage, Lang: lang, Title: title, Place: place, Days: 14, Mentions: m}
						if i%2 == 1 {
							in.InReplyTo, in.CardStage = "1234567890", StageEscalationCM
						}
						d, err := ComposeDraft(in)
						b, _ := json.Marshal(d)
						fmt.Fprintf(hash, "%s|%v\n", b, err)
					}
				}
			}
			key := stage + "/" + lang
			if got := fmt.Sprintf("%x", hash.Sum(nil))[:16]; got != issueDraftHashes[key] {
				t.Errorf("%q: %q,", key, got)
			}
		}
	}
}

// Recorded from ComposeDraft before the fitting loop was shared with petitions.
var issueDraftHashes = map[string]string{
	"initial/en": "71fcc7bd2b75f847", "initial/ta": "53e4f1bd5044aa7f",
	"followup/en": "dfb17fe3ade54971", "followup/ta": "dc23eccb1baf0c0b",
	"escalation_minister/en": "311206a191d6c052", "escalation_minister/ta": "07ae1c1bf241c2a7",
	"escalation_cm/en": "fda13f34d2935035", "escalation_cm/ta": "bcbd8ce73953c620",
	"resolution/en": "c0434026c66b5961", "resolution/ta": "f1bf6be8b2c341b2",
	"supporter/en": "58f18d92f6c7042c", "supporter/ta": "5dc2de0d7f979ad6",
}
