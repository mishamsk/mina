//go:build plaidrecord

package apptest

import (
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// plaidScrubber puts one stable placeholder in the place of every value that Plaid made up for the run, so that what belongs together
// still does.
type plaidScrubber struct {
	placeholders map[string]string
	counts       map[string]int
	// kinds says what each live value is, for the message of a failed search.
	kinds map[string]string
}

func newPlaidScrubber() *plaidScrubber {
	return &plaidScrubber{placeholders: map[string]string{}, counts: map[string]int{}, kinds: map[string]string{}}
}

// generatedKind names what a field holds when Plaid makes its value up for the run, and is empty for every other field.
func generatedKind(field string) string {
	field = strings.TrimSuffix(field, "s")
	name := strings.ReplaceAll(strings.TrimSuffix(field, "_id"), "_", "-")
	switch {
	case field == "institution_id", field == "client_user_id":
		// The ids of Sandbox's test banks are public, and Mina sends the same user id always.
		return ""
	case field == "id":
		// Link lists the shared accounts this way.
		return "account"
	case field == "pending_transaction_id":
		return "transaction"
	case field == "hosted_link_url":
		return "address"
	case strings.HasSuffix(field, "cursor"):
		return "cursor"
	case strings.HasSuffix(field, "_id"), strings.HasSuffix(field, "_token"):
		return name
	default:
		return ""
	}
}

// learn collects the live values under kind in a decoded body.
func (s *plaidScrubber) learn(kind string, value any) {
	switch value := value.(type) {
	case map[string]any:
		for _, field := range slices.Sorted(maps.Keys(value)) {
			s.learn(generatedKind(field), value[field])
		}
	case []any:
		for _, item := range value {
			s.learn(kind, item)
		}
	case json.Number:
		s.learn(kind, value.String())
	case string:
		if kind == "" || value == "" || s.placeholders[value] != "" {
			return
		}
		s.counts[kind]++
		s.kinds[value] = kind
		s.placeholders[value] = fmt.Sprintf("%s-%d", kind, s.counts[kind])
		if kind == "address" {
			s.placeholders[value] = "https://sign-in.example/" + s.placeholders[value]
		}
	}
}

// shortLiveValue is the length below which a value could be a part of an ordinary word. Such a value counts only as a whole text.
const shortLiveValue = 8

// scrub returns a copy with every live value replaced, also where one is a part of a longer text.
func (s *plaidScrubber) scrub(value any) any {
	switch value := value.(type) {
	case map[string]any:
		scrubbed := make(map[string]any, len(value))
		for field, item := range value {
			scrubbed[field] = s.scrub(item)
		}
		return scrubbed
	case []any:
		scrubbed := make([]any, 0, len(value))
		for _, item := range value {
			scrubbed = append(scrubbed, s.scrub(item))
		}
		return scrubbed
	case string:
		if placeholder, isLive := s.placeholders[value]; isLive {
			return placeholder
		}
		for _, live := range s.longestFirst() {
			if len(live) >= shortLiveValue {
				value = strings.ReplaceAll(value, live, s.placeholders[live])
			}
		}
		return value
	default:
		return value
	}
}

func (s *plaidScrubber) longestFirst() []string {
	return slices.SortedFunc(maps.Keys(s.placeholders), func(left string, right string) int { return len(right) - len(left) })
}

// looksGenerated finds texts of one word that mix capitals, small letters, and digits, as Plaid's ids and tokens do.
var oneLongWord = regexp.MustCompile(`^[A-Za-z0-9+/=_-]{16,}$`)

func looksGenerated(text string) bool {
	return oneLongWord.MatchString(text) && strings.ContainsFunc(text, unicode.IsDigit) && strings.ContainsFunc(text, unicode.IsUpper) &&
		strings.ContainsFunc(text, unicode.IsLower)
}

// search says what kind of live value a finished recording still holds, and is empty when it holds none. It looks for every key, token,
// address, and id of the run, as it is and encoded, and for anything else that looks like one.
func (s *plaidScrubber) search(recording []byte, keys ...string) string {
	kinds := maps.Clone(s.kinds)
	for _, key := range keys {
		kinds[key] = "key"
	}
	document := string(recording)
	var texts []string
	decoded, err := decodePlaidJSON(recording)
	if err != nil {
		return "something that is no JSON"
	}
	collectTexts(decoded, &texts)
	for live, kind := range kinds {
		if len(live) < shortLiveValue {
			if slices.Contains(texts, live) {
				return "a live " + kind
			}
			continue
		}
		for _, form := range encodedForms(live) {
			if strings.Contains(document, form) {
				return "a live " + kind
			}
		}
		for _, text := range texts {
			if slices.ContainsFunc(decodedForms(text), func(form string) bool { return strings.Contains(form, live) }) {
				return "a live " + kind + " inside another text"
			}
		}
	}
	if slices.ContainsFunc(texts, looksGenerated) {
		return "a text that looks generated"
	}

	return ""
}

func collectTexts(value any, texts *[]string) {
	switch value := value.(type) {
	case map[string]any:
		for field, item := range value {
			*texts = append(*texts, field)
			collectTexts(item, texts)
		}
	case []any:
		for _, item := range value {
			collectTexts(item, texts)
		}
	case string:
		*texts = append(*texts, value)
	}
}

func encodedForms(live string) []string {
	raw := []byte(live)
	quoted, err := json.Marshal(live)
	if err != nil {
		panic("encode a live value")
	}

	return []string{
		live, strings.Trim(string(quoted), `"`), url.QueryEscape(live), url.PathEscape(live), hex.EncodeToString(raw), strings.ToUpper(hex.EncodeToString(raw)),
		base64.RawStdEncoding.EncodeToString(raw), base64.RawURLEncoding.EncodeToString(raw),
	}
}

func decodedForms(text string) []string {
	var forms []string
	if unescaped, err := url.QueryUnescape(text); err == nil {
		forms = append(forms, unescaped)
	}
	if decoded, err := hex.DecodeString(text); err == nil {
		forms = append(forms, string(decoded))
	}
	unpadded := strings.TrimRight(text, "=")
	for _, encoding := range []*base64.Encoding{base64.RawStdEncoding, base64.RawURLEncoding} {
		if decoded, err := encoding.DecodeString(unpadded); err == nil {
			forms = append(forms, string(decoded))
		}
	}

	return forms
}
