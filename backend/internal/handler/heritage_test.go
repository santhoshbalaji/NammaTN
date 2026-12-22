package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// A bad answer is refused before anything is looked up.
func TestRecordConditionRefusesBadAnswers(t *testing.T) {
	h := NewHeritageHandler(nil, nil, nil)
	for _, body := range []string{``, `{}`, `{"item":"toilets"}`, `{"item":"parking","good":true}`, `{"good":false}`, `{"item":"toilets","good":"yes"}`, `{"item":"` + strings.Repeat("x", 2000) + `","good":true}`} {
		w := httptest.NewRecorder()
		h.RecordCondition(w, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))
		if w.Code != http.StatusBadRequest {
			t.Errorf("%.40s: %d", body, w.Code)
		}
	}
}
