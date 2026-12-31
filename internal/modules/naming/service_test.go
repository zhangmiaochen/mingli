package naming

import "testing"

func TestSeedIsDraftPreviewWithExpectedCoverage(t *testing.T) {
	service, err := NewService()
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}
	lexicon := service.Lexicon()
	if lexicon.Status != "draft-preview" {
		t.Fatalf("status = %q", lexicon.Status)
	}
	if lexicon.Counts.DraftCharacters != 240 || lexicon.Counts.CandidateCharacters != 2535 {
		t.Fatalf("character counts = %+v", lexicon.Counts)
	}
	if lexicon.Counts.Surnames != 1131 || lexicon.Counts.SurnameDrafts != 25 {
		t.Fatalf("surname counts = %+v", lexicon.Counts)
	}
	if len(lexicon.Characters) != lexicon.Counts.DraftCharacters || len(lexicon.Surnames) != lexicon.Counts.Surnames {
		t.Fatalf("slice/count mismatch: chars=%d surnames=%d", len(lexicon.Characters), len(lexicon.Surnames))
	}
	if lexicon.Notice == "" || lexicon.DataVersion != "2026-12-31.v0.2" {
		t.Fatalf("notice/version missing: version=%q notice=%q", lexicon.DataVersion, lexicon.Notice)
	}
}

func TestSeedContainsNamedDraftEntriesAndSurnames(t *testing.T) {
	service, err := NewService()
	if err != nil {
		t.Fatalf("NewService: %v", err)
	}
	lexicon := service.Lexicon()
	characters := make(map[string]Character, len(lexicon.Characters))
	for _, character := range lexicon.Characters {
		if character.Status != "draft" || character.NameMeaning == "" {
			t.Fatalf("character %q is not an authored draft", character.Char)
		}
		characters[character.Char] = character
	}
	wen, ok := characters["文"]
	if !ok || wen.Pinyin != "wén" || wen.KangxiStrokes != 4 || len(wen.MeaningTags) == 0 || wen.GenderHint != "neutral" {
		t.Fatalf("unexpected 文 entry: %+v", wen)
	}
	ying, ok := characters["颖"]
	if !ok || ying.Pinyin != "yǐng" {
		t.Fatalf("unexpected 颖 entry: %+v", ying)
	}
	surnames := make(map[string]Surname, len(lexicon.Surnames))
	for _, surname := range lexicon.Surnames {
		surnames[surname.Surname] = surname
	}
	if surnames["万俟"].Pinyin != "mò qí" || surnames["万俟"].Type != "compound" {
		t.Fatalf("unexpected 万俟: %+v", surnames["万俟"])
	}
	if surnames["爱新觉罗"].Pinyin == "" || surnames["爱新觉罗"].Type != "compound" {
		t.Fatalf("unexpected 爱新觉罗: %+v", surnames["爱新觉罗"])
	}
	if surnames["王"].SurnameNote == "" || surnames["王"].Status != "draft" {
		t.Fatalf("unexpected 王: %+v", surnames["王"])
	}
}
