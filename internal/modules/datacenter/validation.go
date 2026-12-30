package datacenter

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Seven classification keys from DATA-04. Only these values are accepted in
// hanzi.categories; they are exposed as options in the seeded schema.
var hanziCategories = []string{
	"high_frequency", "name_common", "general", "low_frequency", "rare", "variant", "compatibility_risk",
}

var hanziCategorySet = func() map[string]bool {
	out := make(map[string]bool, len(hanziCategories))
	for _, value := range hanziCategories {
		out[value] = true
	}
	return out
}()

// Five wuxing determination methods from DATA-03. Both the canonical English
// keys and the Chinese names are accepted on input and normalized to English.
var wuxingMethodAliases = map[string]string{
	"meaning": "meaning", "shape": "shape", "sound": "sound", "strokes": "strokes", "dictionary": "dictionary",
	"字义": "meaning", "字形": "shape", "字音": "sound", "笔画": "strokes", "字典": "dictionary",
}

var wuxingElements = map[string]bool{"金": true, "木": true, "水": true, "火": true, "土": true}

var wuxingStatuses = map[string]bool{"pending": true, "verified": true, "disputed": true}

var strokeSystems = map[string]bool{"modern": true, "kangxi": true, "other": true}

// Hanzi list fields that are expected to be JSON arrays.
var hanziArrayFields = map[string]bool{
	"readings": true, "meanings": true, "frequency": true, "variants": true, "compatibilityRisk": true,
}

// knowledgeRelationDatasets mirrors the seven seeded datasets that a
// knowledge.relatedEntries item may target (see migration 0007 schema help).
var knowledgeRelationDatasets = map[string]bool{
	DatasetHanzi: true, DatasetDictionary: true, DatasetClassics: true,
	DatasetAstronomy: true, DatasetAstrology: true, DatasetCalendar: true, DatasetKnowledge: true,
}

func singleHan(value string) bool {
	runes := []rune(value)
	return len(runes) == 1 && unicode.Is(unicode.Han, runes[0])
}

// validateRecordKey trims and validates a record key. Hanzi keys must be one
// Han character; other datasets accept a stable key of at most 128 characters.
func validateRecordKey(datasetKey, key string) (string, []FieldError) {
	trimmed := strings.TrimSpace(key)
	var errs []FieldError
	if trimmed == "" {
		return trimmed, []FieldError{fieldError("key", "missing_required", "记录 key 为必填项")}
	}
	if utf8.RuneCountInString(trimmed) > 128 {
		errs = append(errs, fieldError("key", "invalid_value", "记录 key 不能超过 128 个字符"))
	}
	for _, r := range trimmed {
		if unicode.IsControl(r) {
			errs = append(errs, fieldError("key", "invalid_value", "记录 key 不能包含控制字符"))
			break
		}
	}
	if datasetKey == DatasetHanzi && !singleHan(trimmed) {
		errs = append(errs, fieldError("key", "invalid_value", "hanzi 记录的 key 必须是单个汉字"))
	}
	return trimmed, errs
}

func parseJSONValue(raw []byte) (any, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}
	return value, nil
}

func jsonNumberFloat(value any) (float64, bool) {
	switch typed := value.(type) {
	case json.Number:
		parsed, err := typed.Float64()
		if err != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) {
			return 0, false
		}
		return parsed, true
	case float64:
		if math.IsNaN(typed) || math.IsInf(typed, 0) {
			return 0, false
		}
		return typed, true
	case int:
		return float64(typed), true
	case int64:
		return float64(typed), true
	default:
		return 0, false
	}
}

// normalizePayload validates a payload against the dataset schema and returns
// its canonical JSON with deterministic key order, trimmed strings and
// normalized hanzi enums. The returned errors drive both direct writes and
// import row reports.
func normalizePayload(datasetKey string, fields []FieldSchema, key string, raw json.RawMessage) (json.RawMessage, []FieldError) {
	var errs []FieldError
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, []FieldError{fieldError("payload", "missing_required", "payload 为必填项")}
	}
	decoded, err := parseJSONValue(raw)
	if err != nil {
		return nil, []FieldError{fieldError("payload", "invalid_json", "payload 不是合法的 JSON")}
	}
	object, ok := decoded.(map[string]any)
	if !ok || object == nil {
		return nil, []FieldError{fieldError("payload", "invalid_type", "payload 必须是 JSON 对象")}
	}

	schema := make(map[string]FieldSchema, len(fields))
	for _, field := range fields {
		schema[field.Key] = field
	}
	unknown := make([]string, 0)
	for name := range object {
		if _, exists := schema[name]; !exists {
			unknown = append(unknown, name)
		}
	}
	sort.Strings(unknown)
	for _, name := range unknown {
		errs = append(errs, fieldError(name, "unknown_field", fmt.Sprintf("字段 %s 不在数据集 %s 的字段 schema 中", name, datasetKey)))
	}

	normalized := make(map[string]any, len(fields))
	for _, field := range fields {
		value, present := object[field.Key]
		if !present || value == nil {
			if field.Required {
				errs = append(errs, fieldError(field.Key, "missing_required", fmt.Sprintf("缺少必填字段：%s（%s）", field.Label, field.Key)))
			}
			continue
		}
		switch field.Type {
		case "text", "textarea", "select":
			text, ok := value.(string)
			if !ok {
				errs = append(errs, fieldError(field.Key, "invalid_type", fmt.Sprintf("字段 %s（%s）必须是字符串", field.Key, field.Label)))
				continue
			}
			text = strings.TrimSpace(text)
			if text == "" {
				if field.Required {
					errs = append(errs, fieldError(field.Key, "missing_required", fmt.Sprintf("缺少必填字段：%s（%s）", field.Label, field.Key)))
				}
				continue
			}
			if field.Type == "select" {
				allowed := make(map[string]bool, len(field.Options))
				for _, option := range field.Options {
					allowed[option.Value] = true
				}
				if !allowed[text] {
					errs = append(errs, fieldError(field.Key, "invalid_enum", fmt.Sprintf("字段 %s（%s）只能取以下值：%s", field.Key, field.Label, optionValues(field.Options))))
					continue
				}
			}
			normalized[field.Key] = text
		case "number":
			number, ok := jsonNumberFloat(value)
			if !ok {
				errs = append(errs, fieldError(field.Key, "invalid_type", fmt.Sprintf("字段 %s（%s）必须是数字", field.Key, field.Label)))
				continue
			}
			normalized[field.Key] = number
		case "json":
			switch field.Key {
			case "parameters":
				objectValue, ok := value.(map[string]any)
				if !ok {
					errs = append(errs, fieldError(field.Key, "invalid_type", fmt.Sprintf("字段 %s（%s）必须是 JSON 对象", field.Key, field.Label)))
					continue
				}
				if len(objectValue) == 0 && !field.Required {
					continue
				}
				normalized[field.Key] = objectValue
			default:
				arrayValue, ok := value.([]any)
				if !ok {
					errs = append(errs, fieldError(field.Key, "invalid_type", fmt.Sprintf("字段 %s（%s）必须是 JSON 数组", field.Key, field.Label)))
					continue
				}
				if len(arrayValue) == 0 && !field.Required {
					continue
				}
				normalized[field.Key] = arrayValue
			}
		default:
			errs = append(errs, fieldError(field.Key, "invalid_type", fmt.Sprintf("字段 %s 的类型不受支持", field.Key)))
		}
	}

	if datasetKey == DatasetHanzi {
		errs = append(errs, validateHanziPayload(key, normalized)...)
	}
	if datasetKey == DatasetKnowledge {
		errs = append(errs, validateKnowledgePayload(key, normalized)...)
	}

	encoded, marshalErr := json.Marshal(normalized)
	if marshalErr != nil {
		return nil, append(errs, fieldError("payload", "invalid_type", "payload 无法序列化为 JSON"))
	}
	return json.RawMessage(encoded), errs
}

func optionValues(options []FieldOption) string {
	values := make([]string, 0, len(options))
	for _, option := range options {
		values = append(values, option.Value)
	}
	return strings.Join(values, "、")
}

// validateHanziPayload enforces the DATA-01/02/03/04 rules for hanzi records:
// key == char and a single Han character, non-empty multi-source strokeSystems
// split by modern/kangxi/other, seven categories only, and multi-school wuxing
// entries with five methods, five elements and no duplicate method+school+source.
func validateHanziPayload(key string, payload map[string]any) []FieldError {
	var errs []FieldError
	keyValid := singleHan(key)
	charText, charOK := payload["char"].(string)
	charValid := charOK && singleHan(charText)
	if charOK && !charValid {
		errs = append(errs, fieldError("char", "invalid_value", "字段 char 必须是单个汉字"))
	}
	if keyValid && charValid && key != charText {
		errs = append(errs, fieldError("key", "key_mismatch", "hanzi 记录的 key 必须与字段 char 完全一致"))
	}

	// strokeSystems: non-empty array; each entry is modern|kangxi|other with
	// positive strokes and a named source. modern and kangxi are separate
	// entries so one system never overwrites the other; multiple sources for
	// the same system are allowed as long as system+source is unique.
	strokeValue, hasStrokes := payload["strokeSystems"]
	if hasStrokes {
		entries, ok := strokeValue.([]any)
		if !ok {
			errs = append(errs, fieldError("strokeSystems", "invalid_type", "字段 strokeSystems 必须是 JSON 数组"))
		} else if len(entries) == 0 {
			errs = append(errs, fieldError("strokeSystems", "invalid_value", "strokeSystems 不能为空，现代规范笔画与康熙笔画应分条保存"))
		} else {
			out := make([]any, 0, len(entries))
			seen := map[string]bool{}
			for index, rawEntry := range entries {
				prefix := fmt.Sprintf("strokeSystems[%d]", index)
				entry, ok := rawEntry.(map[string]any)
				if !ok {
					errs = append(errs, fieldError(prefix, "invalid_type", fmt.Sprintf("%s 必须是对象", prefix)))
					continue
				}
				before := len(errs)
				for _, name := range sortedUnknownKeys(entry, map[string]bool{
					"system": true, "strokes": true, "source": true, "radical": true,
					"extraStrokes": true, "sourceVersion": true, "status": true,
					"updatedAt": true, "note": true,
				}) {
					errs = append(errs, fieldError(prefix+"."+name, "unknown_field", fmt.Sprintf("%s 不支持字段 %s", prefix, name)))
				}
				system, _ := entry["system"].(string)
				system = strings.ToLower(strings.TrimSpace(system))
				if _, present := entry["system"]; !present {
					errs = append(errs, fieldError(prefix+".system", "missing_required", fmt.Sprintf("%s.system 为必填项", prefix)))
				} else if !strokeSystems[system] {
					errs = append(errs, fieldError(prefix+".system", "invalid_enum", fmt.Sprintf("%s.system 必须为 modern、kangxi 或 other", prefix)))
				}
				strokesValue, present := entry["strokes"]
				strokes := 0
				if !present || strokesValue == nil {
					errs = append(errs, fieldError(prefix+".strokes", "missing_required", fmt.Sprintf("%s.strokes 为必填项", prefix)))
				} else if number, ok := jsonNumberFloat(strokesValue); !ok {
					errs = append(errs, fieldError(prefix+".strokes", "invalid_type", fmt.Sprintf("%s.strokes 必须是正整数", prefix)))
				} else if number != math.Trunc(number) || number < 1 || number > 100 {
					errs = append(errs, fieldError(prefix+".strokes", "invalid_value", fmt.Sprintf("%s.strokes 必须是 1 到 100 之间的整数", prefix)))
				} else {
					strokes = int(number)
				}
				source, _ := entry["source"].(string)
				source = strings.TrimSpace(source)
				if _, present := entry["source"]; !present {
					errs = append(errs, fieldError(prefix+".source", "missing_required", fmt.Sprintf("%s.source 为必填项，用于区分多来源", prefix)))
				} else if source == "" {
					errs = append(errs, fieldError(prefix+".source", "missing_required", fmt.Sprintf("%s.source 为必填项，用于区分多来源", prefix)))
				} else if utf8.RuneCountInString(source) > 200 {
					errs = append(errs, fieldError(prefix+".source", "invalid_value", fmt.Sprintf("%s.source 不能超过 200 个字符", prefix)))
				}
				note := ""
				if noteValue, present := entry["note"]; present && noteValue != nil {
					text, ok := noteValue.(string)
					if !ok {
						errs = append(errs, fieldError(prefix+".note", "invalid_type", fmt.Sprintf("%s.note 必须是字符串", prefix)))
					} else if utf8.RuneCountInString(strings.TrimSpace(text)) > 500 {
						errs = append(errs, fieldError(prefix+".note", "invalid_value", fmt.Sprintf("%s.note 不能超过 500 个字符", prefix)))
					} else {
						note = strings.TrimSpace(text)
					}
				}
				radical := ""
				if radicalValue, present := entry["radical"]; present && radicalValue != nil {
					text, ok := radicalValue.(string)
					if !ok {
						errs = append(errs, fieldError(prefix+".radical", "invalid_type", fmt.Sprintf("%s.radical 必须是字符串", prefix)))
					} else if utf8.RuneCountInString(strings.TrimSpace(text)) > 20 {
						errs = append(errs, fieldError(prefix+".radical", "invalid_value", fmt.Sprintf("%s.radical 不能超过 20 个字符", prefix)))
					} else {
						radical = strings.TrimSpace(text)
					}
				}
				extraStrokes := 0
				hasExtraStrokes := false
				if extraValue, present := entry["extraStrokes"]; present && extraValue != nil {
					number, ok := jsonNumberFloat(extraValue)
					if !ok {
						errs = append(errs, fieldError(prefix+".extraStrokes", "invalid_type", fmt.Sprintf("%s.extraStrokes 必须是非负整数", prefix)))
					} else if number != math.Trunc(number) || number < 0 || number > 100 {
						errs = append(errs, fieldError(prefix+".extraStrokes", "invalid_value", fmt.Sprintf("%s.extraStrokes 必须是 0 到 100 之间的整数", prefix)))
					} else {
						extraStrokes = int(number)
						hasExtraStrokes = true
					}
				}
				// DATA-02 asks each dictionary/stroke source to carry its
				// version, verification status and update time. They are
				// optional for backward compatibility with existing snapshots.
				sourceVersion := ""
				if value, present := entry["sourceVersion"]; present && value != nil {
					text, ok := value.(string)
					if !ok {
						errs = append(errs, fieldError(prefix+".sourceVersion", "invalid_type", fmt.Sprintf("%s.sourceVersion 必须是字符串", prefix)))
					} else if utf8.RuneCountInString(strings.TrimSpace(text)) > 80 {
						errs = append(errs, fieldError(prefix+".sourceVersion", "invalid_value", fmt.Sprintf("%s.sourceVersion 不能超过 80 个字符", prefix)))
					} else {
						sourceVersion = strings.TrimSpace(text)
					}
				}
				status := ""
				if value, present := entry["status"]; present && value != nil {
					text, ok := value.(string)
					if !ok {
						errs = append(errs, fieldError(prefix+".status", "invalid_type", fmt.Sprintf("%s.status 必须是字符串", prefix)))
					} else if !wuxingStatuses[strings.TrimSpace(text)] {
						errs = append(errs, fieldError(prefix+".status", "invalid_enum", fmt.Sprintf("%s.status 必须为 pending、verified 或 disputed", prefix)))
					} else {
						status = strings.TrimSpace(text)
					}
				}
				updatedAt := ""
				if value, present := entry["updatedAt"]; present && value != nil {
					text, ok := value.(string)
					if !ok {
						errs = append(errs, fieldError(prefix+".updatedAt", "invalid_type", fmt.Sprintf("%s.updatedAt 必须是 RFC3339 时间字符串", prefix)))
					} else if trimmed := strings.TrimSpace(text); trimmed != "" {
						parsed, parseErr := time.Parse(time.RFC3339, trimmed)
						if parseErr != nil {
							errs = append(errs, fieldError(prefix+".updatedAt", "invalid_value", fmt.Sprintf("%s.updatedAt 必须为 RFC3339 时间，例如 2026-12-30T00:00:00Z", prefix)))
						} else {
							updatedAt = parsed.UTC().Format(time.RFC3339)
						}
					}
				}
				if len(errs) != before {
					continue
				}
				dedupeKey := system + "\x00" + source
				if seen[dedupeKey] {
					errs = append(errs, fieldError(prefix, "invalid_value", fmt.Sprintf("%s 与前面的笔画来源重复：system=%s, source=%s", prefix, system, source)))
					continue
				}
				seen[dedupeKey] = true
				item := map[string]any{"system": system, "strokes": strokes, "source": source}
				if radical != "" {
					item["radical"] = radical
				}
				if hasExtraStrokes {
					item["extraStrokes"] = extraStrokes
				}
				if sourceVersion != "" {
					item["sourceVersion"] = sourceVersion
				}
				if status != "" {
					item["status"] = status
				}
				if updatedAt != "" {
					item["updatedAt"] = updatedAt
				}
				if note != "" {
					item["note"] = note
				}
				out = append(out, item)
			}
			if len(errs) == 0 {
				payload["strokeSystems"] = out
			}
		}
	}

	// categories: non-empty subset of the seven DATA-04 classes.
	if categoryValue, has := payload["categories"]; has {
		entries, ok := categoryValue.([]any)
		if !ok {
			errs = append(errs, fieldError("categories", "invalid_type", "字段 categories 必须是 JSON 数组"))
		} else if len(entries) == 0 {
			errs = append(errs, fieldError("categories", "invalid_value", "categories 至少包含一个用字分类"))
		} else {
			out := make([]any, 0, len(entries))
			seen := map[string]bool{}
			for index, rawEntry := range entries {
				text, ok := rawEntry.(string)
				if !ok {
					errs = append(errs, fieldError(fmt.Sprintf("categories[%d]", index), "invalid_type", fmt.Sprintf("categories[%d] 必须是字符串", index)))
					continue
				}
				text = strings.TrimSpace(text)
				if !hanziCategorySet[text] {
					errs = append(errs, fieldError(fmt.Sprintf("categories[%d]", index), "invalid_enum", fmt.Sprintf("categories 只能取七类：%s", strings.Join(hanziCategories, "、"))))
					continue
				}
				if seen[text] {
					errs = append(errs, fieldError(fmt.Sprintf("categories[%d]", index), "invalid_value", fmt.Sprintf("categories 中 %s 重复", text)))
					continue
				}
				seen[text] = true
				out = append(out, text)
			}
			if len(errs) == 0 {
				payload["categories"] = out
			}
		}
	}

	// wuxing: non-empty array. Multiple schools/sources coexist; method and
	// element must be canonical, school is required, and method+school+source
	// must be unique so conflicting attributions are kept as separate entries.
	if wuxingValue, has := payload["wuxing"]; has {
		entries, ok := wuxingValue.([]any)
		if !ok {
			errs = append(errs, fieldError("wuxing", "invalid_type", "字段 wuxing 必须是 JSON 数组"))
		} else if len(entries) == 0 {
			errs = append(errs, fieldError("wuxing", "invalid_value", "wuxing 至少包含一条五行判定，允许多流派并存"))
		} else {
			out := make([]any, 0, len(entries))
			seen := map[string]bool{}
			for index, rawEntry := range entries {
				prefix := fmt.Sprintf("wuxing[%d]", index)
				entry, ok := rawEntry.(map[string]any)
				if !ok {
					errs = append(errs, fieldError(prefix, "invalid_type", fmt.Sprintf("%s 必须是对象", prefix)))
					continue
				}
				before := len(errs)
				for _, name := range sortedUnknownKeys(entry, map[string]bool{
					"method": true, "element": true, "school": true, "source": true,
					"note": true, "ruleVersion": true, "status": true,
				}) {
					errs = append(errs, fieldError(prefix+"."+name, "unknown_field", fmt.Sprintf("%s 不支持字段 %s", prefix, name)))
				}
				methodRaw, _ := entry["method"].(string)
				method := wuxingMethodAliases[strings.TrimSpace(methodRaw)]
				if _, present := entry["method"]; !present {
					errs = append(errs, fieldError(prefix+".method", "missing_required", fmt.Sprintf("%s.method 为必填项", prefix)))
				} else if method == "" {
					errs = append(errs, fieldError(prefix+".method", "invalid_enum", fmt.Sprintf("%s.method 必须为 meaning、shape、sound、strokes、dictionary 之一，或对应的中文 字义、字形、字音、笔画、字典", prefix)))
				}
				elementRaw, _ := entry["element"].(string)
				element := strings.TrimSpace(elementRaw)
				if _, present := entry["element"]; !present {
					errs = append(errs, fieldError(prefix+".element", "missing_required", fmt.Sprintf("%s.element 为必填项", prefix)))
				} else if !wuxingElements[element] {
					errs = append(errs, fieldError(prefix+".element", "invalid_enum", fmt.Sprintf("%s.element 必须为 金、木、水、火、土 之一", prefix)))
				}
				school, _ := entry["school"].(string)
				school = strings.TrimSpace(school)
				if _, present := entry["school"]; !present || school == "" {
					errs = append(errs, fieldError(prefix+".school", "missing_required", fmt.Sprintf("%s.school 为必填项，用于区分流派", prefix)))
				} else if utf8.RuneCountInString(school) > 100 {
					errs = append(errs, fieldError(prefix+".school", "invalid_value", fmt.Sprintf("%s.school 不能超过 100 个字符", prefix)))
				}
				source := ""
				if value, present := entry["source"]; present && value != nil {
					text, ok := value.(string)
					if !ok {
						errs = append(errs, fieldError(prefix+".source", "invalid_type", fmt.Sprintf("%s.source 必须是字符串", prefix)))
					} else if utf8.RuneCountInString(strings.TrimSpace(text)) > 200 {
						errs = append(errs, fieldError(prefix+".source", "invalid_value", fmt.Sprintf("%s.source 不能超过 200 个字符", prefix)))
					} else {
						source = strings.TrimSpace(text)
					}
				}
				note := ""
				if value, present := entry["note"]; present && value != nil {
					text, ok := value.(string)
					if !ok {
						errs = append(errs, fieldError(prefix+".note", "invalid_type", fmt.Sprintf("%s.note 必须是字符串", prefix)))
					} else if utf8.RuneCountInString(strings.TrimSpace(text)) > 500 {
						errs = append(errs, fieldError(prefix+".note", "invalid_value", fmt.Sprintf("%s.note 不能超过 500 个字符", prefix)))
					} else {
						note = strings.TrimSpace(text)
					}
				}
				ruleVersion := ""
				if value, present := entry["ruleVersion"]; present && value != nil {
					text, ok := value.(string)
					if !ok {
						errs = append(errs, fieldError(prefix+".ruleVersion", "invalid_type", fmt.Sprintf("%s.ruleVersion 必须是字符串", prefix)))
					} else if utf8.RuneCountInString(strings.TrimSpace(text)) > 64 {
						errs = append(errs, fieldError(prefix+".ruleVersion", "invalid_value", fmt.Sprintf("%s.ruleVersion 不能超过 64 个字符", prefix)))
					} else {
						ruleVersion = strings.TrimSpace(text)
					}
				}
				status := ""
				if value, present := entry["status"]; present && value != nil {
					text, ok := value.(string)
					if !ok {
						errs = append(errs, fieldError(prefix+".status", "invalid_type", fmt.Sprintf("%s.status 必须是字符串", prefix)))
					} else if !wuxingStatuses[strings.TrimSpace(text)] {
						errs = append(errs, fieldError(prefix+".status", "invalid_enum", fmt.Sprintf("%s.status 必须为 pending、verified 或 disputed", prefix)))
					} else {
						status = strings.TrimSpace(text)
					}
				}
				if len(errs) != before {
					continue
				}
				dedupeKey := method + "\x00" + school + "\x00" + source
				if seen[dedupeKey] {
					errs = append(errs, fieldError(prefix, "invalid_value", fmt.Sprintf("%s 与前面的五行判定重复：method=%s, school=%s, source=%s", prefix, method, school, source)))
					continue
				}
				seen[dedupeKey] = true
				item := map[string]any{"method": method, "element": element, "school": school}
				if source != "" {
					item["source"] = source
				}
				if note != "" {
					item["note"] = note
				}
				if ruleVersion != "" {
					item["ruleVersion"] = ruleVersion
				}
				if status != "" {
					item["status"] = status
				}
				out = append(out, item)
			}
			if len(errs) == 0 {
				payload["wuxing"] = out
			}
		}
	}

	// readings/meanings/frequency/variants are arrays; they are not deeply
	// validated because their exact shape depends on the future authorized
	// source, but they must not be scalar values or objects.
	for _, name := range []string{"readings", "meanings", "frequency", "variants"} {
		value, present := payload[name]
		if !present {
			continue
		}
		arrayValue, ok := value.([]any)
		if !ok {
			errs = append(errs, fieldError(name, "invalid_type", fmt.Sprintf("字段 %s 必须是 JSON 数组", name)))
			continue
		}
		if len(arrayValue) == 0 {
			delete(payload, name)
		}
	}
	return errs
}

// validateKnowledgePayload enforces the ADM-08 declarative association shape
// for knowledge.relatedEntries. It validates structure, target dataset names,
// target key format, duplicates and self-reference. It deliberately does not
// require the target record to exist yet: targets can arrive in a later import
// or review batch, so target visibility is a R2 query/review concern.
func validateKnowledgePayload(key string, payload map[string]any) []FieldError {
	var errs []FieldError
	value, present := payload["relatedEntries"]
	if !present {
		return nil
	}
	entries, ok := value.([]any)
	if !ok {
		return []FieldError{fieldError("relatedEntries", "invalid_type", "字段 relatedEntries 必须是 JSON 数组")}
	}
	if len(entries) == 0 {
		delete(payload, "relatedEntries")
		return nil
	}

	out := make([]any, 0, len(entries))
	seen := make(map[string]bool, len(entries))
	for index, rawEntry := range entries {
		prefix := fmt.Sprintf("relatedEntries[%d]", index)
		entry, ok := rawEntry.(map[string]any)
		if !ok {
			errs = append(errs, fieldError(prefix, "invalid_type", fmt.Sprintf("%s 必须是对象", prefix)))
			continue
		}
		before := len(errs)
		for _, name := range sortedUnknownKeys(entry, map[string]bool{
			"dataset": true, "key": true, "relation": true, "note": true,
		}) {
			errs = append(errs, fieldError(prefix+"."+name, "unknown_field", fmt.Sprintf("%s 不支持字段 %s", prefix, name)))
		}

		dataset := ""
		datasetValue, hasDataset := entry["dataset"]
		if !hasDataset {
			errs = append(errs, fieldError(prefix+".dataset", "missing_required", fmt.Sprintf("%s.dataset 为必填项", prefix)))
		} else if raw, ok := datasetValue.(string); !ok {
			errs = append(errs, fieldError(prefix+".dataset", "invalid_type", fmt.Sprintf("%s.dataset 必须是字符串", prefix)))
		} else {
			dataset = strings.TrimSpace(raw)
			if dataset == "" {
				errs = append(errs, fieldError(prefix+".dataset", "missing_required", fmt.Sprintf("%s.dataset 为必填项", prefix)))
			} else if !knowledgeRelationDatasets[dataset] {
				errs = append(errs, fieldError(prefix+".dataset", "invalid_enum", fmt.Sprintf("%s.dataset 必须为七个已预置数据集 key 之一", prefix)))
			}
		}

		targetKey := ""
		keyValue, hasKey := entry["key"]
		if !hasKey {
			errs = append(errs, fieldError(prefix+".key", "missing_required", fmt.Sprintf("%s.key 为必填项", prefix)))
		} else if raw, ok := keyValue.(string); !ok {
			errs = append(errs, fieldError(prefix+".key", "invalid_type", fmt.Sprintf("%s.key 必须是字符串", prefix)))
		} else {
			targetKey = strings.TrimSpace(raw)
			if targetKey == "" {
				errs = append(errs, fieldError(prefix+".key", "missing_required", fmt.Sprintf("%s.key 为必填项", prefix)))
			} else if knowledgeRelationDatasets[dataset] {
				_, keyErrs := validateRecordKey(dataset, targetKey)
				for _, keyErr := range keyErrs {
					errs = append(errs, fieldError(prefix+".key", keyErr.Code, fmt.Sprintf("%s.key 无效：%s", prefix, keyErr.Message)))
				}
			}
		}

		relation := ""
		if value, present := entry["relation"]; present && value != nil {
			text, ok := value.(string)
			if !ok {
				errs = append(errs, fieldError(prefix+".relation", "invalid_type", fmt.Sprintf("%s.relation 必须是字符串", prefix)))
			} else if utf8.RuneCountInString(strings.TrimSpace(text)) > 64 {
				errs = append(errs, fieldError(prefix+".relation", "invalid_value", fmt.Sprintf("%s.relation 不能超过 64 个字符", prefix)))
			} else {
				relation = strings.TrimSpace(text)
			}
		}
		note := ""
		if value, present := entry["note"]; present && value != nil {
			text, ok := value.(string)
			if !ok {
				errs = append(errs, fieldError(prefix+".note", "invalid_type", fmt.Sprintf("%s.note 必须是字符串", prefix)))
			} else if utf8.RuneCountInString(strings.TrimSpace(text)) > 500 {
				errs = append(errs, fieldError(prefix+".note", "invalid_value", fmt.Sprintf("%s.note 不能超过 500 个字符", prefix)))
			} else {
				note = strings.TrimSpace(text)
			}
		}
		if len(errs) != before {
			continue
		}
		if dataset == DatasetKnowledge && targetKey == key {
			errs = append(errs, fieldError(prefix+".key", "invalid_value", fmt.Sprintf("%s 不能指向当前知识条目自身", prefix)))
			continue
		}
		dedupeKey := dataset + "\x00" + targetKey + "\x00" + relation
		if seen[dedupeKey] {
			errs = append(errs, fieldError(prefix, "invalid_value", fmt.Sprintf("%s 与前面的关联条目重复：dataset=%s, key=%s, relation=%s", prefix, dataset, targetKey, relation)))
			continue
		}
		seen[dedupeKey] = true
		item := map[string]any{"dataset": dataset, "key": targetKey}
		if relation != "" {
			item["relation"] = relation
		}
		if note != "" {
			item["note"] = note
		}
		out = append(out, item)
	}
	if len(errs) == 0 {
		payload["relatedEntries"] = out
	}
	return errs
}

func sortedUnknownKeys(entry map[string]any, allowed map[string]bool) []string {
	var unknown []string
	for name := range entry {
		if !allowed[name] {
			unknown = append(unknown, name)
		}
	}
	sort.Strings(unknown)
	return unknown
}

func normalizeRecordInput(datasetKey string, fields []FieldSchema, key string, raw json.RawMessage) (string, json.RawMessage, []FieldError) {
	keyOut, keyErrs := validateRecordKey(datasetKey, key)
	payloadOut, payloadErrs := normalizePayload(datasetKey, fields, keyOut, raw)
	errs := make([]FieldError, 0, len(keyErrs)+len(payloadErrs))
	errs = append(errs, keyErrs...)
	errs = append(errs, payloadErrs...)
	return keyOut, payloadOut, errs
}
