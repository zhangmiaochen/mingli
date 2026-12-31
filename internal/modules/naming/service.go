// Package naming serves the read-only naming-lexicon preview. The embedded
// seed is generated from data/naming and contains only the 240 A-tier draft
// characters plus the 1,131 surname candidates; it is not an approved lexicon
// and performs no persistence.
package naming

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

//go:embed data/lexicon.json
var seed []byte

type Character struct {
	Char               string   `json:"char"`
	Pinyin             string   `json:"pinyin"`
	GenderHint         string   `json:"genderHint"`
	Tier               string   `json:"tier"`
	Status             string   `json:"status"`
	MeaningTags        []string `json:"meaningTags"`
	NameMeaning        string   `json:"nameMeaning"`
	UsageNote          string   `json:"usageNote"`
	KangxiStrokes      int      `json:"kangxiStrokes"`
	SimplifiedStrokes  int      `json:"simplifiedStrokes"`
	TraditionalStrokes int      `json:"traditionalStrokes"`
	Radical            string   `json:"radical"`
	Structure          string   `json:"structure"`
	FiveElementRef     string   `json:"fiveElementRef"`
	FiveElementStatus  string   `json:"fiveElementStatus"`
	PinyinStatus       string   `json:"pinyinStatus"`
	SourceRefs         string   `json:"sourceRefs"`
}

type Surname struct {
	Surname       string   `json:"surname"`
	Pinyin        string   `json:"pinyin"`
	Type          string   `json:"type"`
	Status        string   `json:"status"`
	PinyinStatus  string   `json:"pinyinStatus"`
	Sources       []string `json:"sources"`
	SurnameNote   string   `json:"surnameNote"`
	KangxiStrokes int      `json:"kangxiStrokes"`
}

type Counts struct {
	DraftCharacters     int `json:"draftCharacters"`
	CandidateCharacters int `json:"candidateCharacters"`
	Surnames            int `json:"surnames"`
	SurnameDrafts       int `json:"surnameDrafts"`
}

type Lexicon struct {
	SchemaVersion string      `json:"schemaVersion"`
	DataVersion   string      `json:"dataVersion"`
	GeneratedAt   string      `json:"generatedAt"`
	Status        string      `json:"status"`
	Notice        string      `json:"notice"`
	Counts        Counts      `json:"counts"`
	Characters    []Character `json:"characters"`
	Surnames      []Surname   `json:"surnames"`
}

type Service struct {
	lexicon Lexicon
}

// NewService decodes the embedded draft seed. A corrupt seed is a startup error
// rather than a silently empty feature.
func NewService() (*Service, error) {
	var lexicon Lexicon
	if err := json.Unmarshal(seed, &lexicon); err != nil {
		return nil, fmt.Errorf("decode naming seed: %w", err)
	}
	if lexicon.Status != "draft-preview" {
		return nil, fmt.Errorf("naming seed status = %q, want draft-preview", lexicon.Status)
	}
	if len(lexicon.Characters) == 0 || len(lexicon.Surnames) == 0 {
		return nil, fmt.Errorf("naming seed is empty")
	}
	for _, character := range lexicon.Characters {
		if character.Status != "draft" {
			return nil, fmt.Errorf("naming seed character %q is not a draft", character.Char)
		}
	}
	return &Service{lexicon: lexicon}, nil
}

func (s *Service) Lexicon() Lexicon {
	return s.lexicon
}
