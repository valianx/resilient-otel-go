package resilientotel

import (
	"encoding/json"
	"regexp"
	"strings"
	"unicode"
)

const Redacted = "[REDACTED]"

var secret = regexp.MustCompile(`(?i)(bearer\s+|basic\s+|-----BEGIN [^-]*PRIVATE KEY|(?:gh[pousr]_|github_pat_|sk[-_]|rk_live_|xox[baprs]-|AKIA|ASIA|xaat-|eyJ)[a-z0-9_./+-]{6,}|(?:token|api[-_]?key|secret|password|authorization|cookie)["' ]*[:=]|https?://\S*[?@])`)
var keys = strings.Fields("password passwd secret token apikey privatekey creditcard cardnumber cvv cvc accountnumber iban swift routing pin ssn socialsecurity birthdate dateofbirth taxid identification passport license fingerprint faceid biometric auth cookie csrf xsrf accesskey stripekey gcpkey idempotency email phone query url")

// Scrubber accepts JSON-shaped data. Unknown types are never stringified.
type Scrubber struct{ Extra []string }

func normalized(k string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, k)
}
func (s Scrubber) sensitive(k string) bool {
	n := normalized(k)
	for _, set := range [][]string{keys, s.Extra} {
		for _, x := range set {
			if strings.Contains(n, normalized(x)) {
				return true
			}
		}
	}
	return false
}
func clean(v string) string {
	if len(v) > 4096 || secret.MatchString(v) {
		return Redacted
	}
	return v
}

// Fields makes a bounded deep copy before either exporter sees any data.
func (s Scrubber) Fields(fields map[string]any) map[string]any {
	budget := 256
	result, ok := s.walk(fields, 0, &budget).(map[string]any)
	if !ok {
		return map[string]any{"omitted": true}
	}
	return result
}
func (s Scrubber) walk(x any, depth int, budget *int) any {
	if depth > 8 || *budget <= 0 {
		return Redacted
	}
	*budget--
	switch v := x.(type) {
	case map[string]any:
		if len(v) > *budget {
			return Redacted
		}
		out := map[string]any{}
		for k, value := range v {
			if len(k) > 128 || clean(k) == Redacted {
				continue
			}
			if s.sensitive(k) {
				out[k] = Redacted
				continue
			}
			out[k] = s.walk(value, depth+1, budget)
		}
		return out
	case []any:
		if len(v) > *budget {
			return Redacted
		}
		out := make([]any, len(v))
		for i, value := range v {
			out[i] = s.walk(value, depth+1, budget)
		}
		return out
	case string:
		return clean(v)
	case nil, bool, int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		return v
	default:
		return Redacted
	}
}
func serialize(v any) string {
	b, err := json.Marshal(v)
	if err != nil || len(b) > 16384 {
		return Redacted
	}
	return string(b)
}
