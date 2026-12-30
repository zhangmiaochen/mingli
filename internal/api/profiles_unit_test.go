package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestProfileRoutesUnavailableWithoutEncryptionService(t *testing.T) {
	h := &handler{}
	request := httptest.NewRequest(http.MethodGet, "/api/v1/profiles", nil)
	recorder := httptest.NewRecorder()
	h.listProfiles(recorder, request)
	if recorder.Code != http.StatusServiceUnavailable || !strings.Contains(recorder.Body.String(), "profile_encryption_unavailable") {
		t.Fatalf("unexpected unavailable response: status=%d body=%s", recorder.Code, recorder.Body.String())
	}
}
