package api_test

import (
	"net/http"
	"testing"
)

type namingLexiconResponse struct {
	SchemaVersion string `json:"schemaVersion"`
	DataVersion   string `json:"dataVersion"`
	Status        string `json:"status"`
	Notice        string `json:"notice"`
	Counts        struct {
		DraftCharacters     int `json:"draftCharacters"`
		CandidateCharacters int `json:"candidateCharacters"`
		Surnames            int `json:"surnames"`
		SurnameDrafts       int `json:"surnameDrafts"`
	} `json:"counts"`
	Characters []struct {
		Char          string   `json:"char"`
		Pinyin        string   `json:"pinyin"`
		Status        string   `json:"status"`
		NameMeaning   string   `json:"nameMeaning"`
		MeaningTags   []string `json:"meaningTags"`
		KangxiStrokes int      `json:"kangxiStrokes"`
	} `json:"characters"`
	Surnames []struct {
		Surname string `json:"surname"`
		Pinyin  string `json:"pinyin"`
		Type    string `json:"type"`
	} `json:"surnames"`
}

func TestNamingLexiconRequiresSessionAndServesDraftPreview(t *testing.T) {
	env := newTestEnv(t)
	anon := newClient(t)
	status, body := env.do(anon, http.MethodGet, "/api/v1/naming/lexicon", nil, "", nil)
	expectError(t, status, body, http.StatusUnauthorized, "unauthenticated")

	admin, csrf := env.adminLogin()
	env.createUser(admin, csrf, "naming@example.test", "CandidatePassw0rd-2026!", "命名测试用户", []string{"user"})
	user, _ := env.userLogin("naming@example.test", "CandidatePassw0rd-2026!", "user")

	status, body = env.do(user, http.MethodGet, "/api/v1/naming/lexicon", nil, "", nil)
	if status != http.StatusOK {
		t.Fatalf("naming lexicon: %d %s", status, body)
	}
	payload := decode[namingLexiconResponse](t, body)
	if payload.SchemaVersion != "mingli-naming-lexicon-v1" || payload.Status != "draft-preview" {
		t.Fatalf("unexpected envelope: %+v", payload)
	}
	if payload.DataVersion != "2026-12-31.v0.2" || payload.Notice == "" {
		t.Fatalf("version/notice missing: %+v", payload)
	}
	if payload.Counts.DraftCharacters != 240 || payload.Counts.CandidateCharacters != 2535 ||
		payload.Counts.Surnames != 1131 || payload.Counts.SurnameDrafts != 25 {
		t.Fatalf("unexpected counts: %+v", payload.Counts)
	}
	if len(payload.Characters) != 240 || len(payload.Surnames) != 1131 {
		t.Fatalf("unexpected slice lengths: chars=%d surnames=%d", len(payload.Characters), len(payload.Surnames))
	}
	foundWen := false
	for _, character := range payload.Characters {
		if character.Status != "draft" || character.NameMeaning == "" {
			t.Fatalf("non-draft character returned: %+v", character)
		}
		if character.Char == "文" {
			foundWen = character.Pinyin == "wén" && character.KangxiStrokes == 4 && len(character.MeaningTags) > 0
		}
	}
	if !foundWen {
		t.Fatal("expected 文 draft entry in naming lexicon")
	}
	foundWanqi := false
	for _, surname := range payload.Surnames {
		if surname.Surname == "万俟" {
			foundWanqi = surname.Pinyin == "mò qí" && surname.Type == "compound"
		}
	}
	if !foundWanqi {
		t.Fatal("expected 万俟 surname entry in naming lexicon")
	}
}
