// Package prefer parses RFC 7240 Prefer HTTP request headers.
//
// Recognized preferences are currently limited to [ReturnMinimal],
// [ReturnRepresentation], [HandlingLenient], and [HandlingStrict].
package prefer

import (
	"slices"
	"strings"

	"github.com/gitB3tter/httpkit/internal/syntax"
)

// Preference is a recognized RFC 7240 Prefer token-value pair.
type Preference string

// Preferences is an ordered list of parsed preferences.
type Preferences []Preference

// Recognized RFC 7240 Prefer token-value pairs.
const (
	ReturnMinimal        Preference = "return=minimal"
	ReturnRepresentation Preference = "return=representation"
	HandlingLenient      Preference = "handling=lenient"
	HandlingStrict       Preference = "handling=strict"
)

// Has reports whether pref is present in p.
func (p Preferences) Has(pref Preference) bool {
	return slices.Contains(p, pref)
}

// String formats p as a comma-separated header value suitable for
// Preference-Applied response headers.
func (p Preferences) String() string {
	var b strings.Builder
	for i, pref := range p {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(string(pref))
	}
	return b.String()
}

// Parse parses one or more RFC 7240 Prefer header field values.
// When the same preference token appears multiple times, the first occurrence wins (RFC 7240 §2).
func Parse(headerValues []string) Preferences {
	var preferences Preferences
	seen := make(map[string]struct{})
	for _, field := range headerValues {
		for _, segment := range syntax.SplitList(field, ',') {
			if key, pref, ok := parseSegment(segment); ok {
				if _, exists := seen[key]; exists {
					continue
				}
				seen[key] = struct{}{}
				preferences = append(preferences, pref)
			}
		}
	}
	return preferences
}

func parseSegment(segment string) (string, Preference, bool) {
	// Currently no preference parameters are supported.
	preference, _, _ := strings.Cut(segment, ";")
	key, val, hasVal := strings.Cut(preference, "=")
	key = strings.ToLower(strings.TrimSpace(key))
	val = strings.Trim(strings.TrimSpace(val), `"`)
	if !hasVal {
		return "", "", false
	}
	switch key {
	case "return":
		if val == "minimal" {
			return key, ReturnMinimal, true
		}
		if val == "representation" {
			return key, ReturnRepresentation, true
		}
	case "handling":
		if val == "lenient" {
			return key, HandlingLenient, true
		}
		if val == "strict" {
			return key, HandlingStrict, true
		}
	}
	return "", "", false
}
