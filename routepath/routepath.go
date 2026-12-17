// Package routepath provides a sealed [Pattern] type separating concrete
// [Path] values from parameterized [Template] patterns compatible with
// net/http.ServeMux single-segment {name} wildcards.
package routepath

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// ExpandError reports missing or invalid parameter values encountered by [Template.Expand].
type ExpandError struct {
	Path    Pattern
	Missing []Param
	Invalid []Param // invalid literal segment
}

// Error implements the error interface.
func (e *ExpandError) Error() string {
	var b strings.Builder
	fmt.Fprintf(&b, "routepath: expand %s:", e.Path)
	if len(e.Missing) > 0 {
		fmt.Fprintf(&b, " missing %v", e.Missing)
	}
	if len(e.Invalid) > 0 {
		if len(e.Missing) > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, " invalid %v", e.Invalid)
	}
	return b.String()
}

// ParseParam validates a single-segment route parameter name matching net/http.ServeMux wildcard rules.
func ParseParam(name string) (Param, error) {
	if !isValidWildcardName(name) {
		return Param{}, fmt.Errorf("routepath: parse param %q: invalid wildcard name", name)
	}
	return Param{raw: name}, nil
}

// MustParam parses name via ParseParam and panics on error.
func MustParam(name string) Param {
	p, err := ParseParam(name)
	if err != nil {
		panic(err)
	}
	return p
}

// Param is a validated single-segment route parameter name created via [ParseParam] or [MustParam].
// It is comparable. The zero value is invalid.
type Param struct {
	raw string
}

// String returns the parameter name.
func (p Param) String() string {
	return p.raw
}

// IsZero reports whether p is the zero (invalid) [Param].
func (p Param) IsZero() bool {
	return p == Param{}
}

// Pattern is an HTTP route path pattern, implemented only by
// [Path] (static, 0 params) and [Template] (parameterized, >=1 param).
//
// Both implementations are comparable. The zero value is invalid.
type Pattern interface {
	// String returns the canonical '/'-rooted pattern string.
	String() string
	// Params returns the unique, valid [Param] names required by Expand.
	Params() []Param
	// Expand substitutes each {name} path segment from params.
	// Any non-nil error related to params has concrete type *[ExpandError].
	Expand(map[Param]string) (Path, error)
	// Match matches a concrete path string against the pattern and extracts parameter values.
	Match(path string) (map[Param]string, bool)
	// IsZero reports whether the pattern is its zero (invalid) value.
	IsZero() bool
	pattern()
}

var (
	_ Pattern = Path{}
	_ Pattern = Template{}
)

// --- shared helpers ---

func join(raw string, elem ...string) (string, error) {
	var b strings.Builder
	if raw != "/" {
		b.WriteString(raw)
	}
	for _, segment := range elem {
		if err := validateLiteralSegment(segment); err != nil {
			return "", fmt.Errorf("routepath: join: %w", err)
		}
		b.WriteByte('/')
		b.WriteString(segment)
	}
	return b.String(), nil
}

// validateLiteralSegment checks invariants for a single non-wildcard path segment.
func validateLiteralSegment(seg string) error {
	if seg == "" {
		return errors.New("empty path segment")
	}
	if !utf8.ValidString(seg) {
		return fmt.Errorf("segment %q is not valid UTF-8", seg)
	}
	if seg == "." || seg == ".." {
		return errors.New("dot-segment")
	}
	for i := range len(seg) {
		b := seg[i]
		if b < 0x20 || b == 0x7f {
			return fmt.Errorf("segment %q contains control byte 0x%02x", seg, b)
		}
		if b == '/' || b == '{' || b == '}' || b == '?' || b == '#' {
			return fmt.Errorf("segment %q must not contain %q", seg, b)
		}
	}
	return nil
}

// parseWildcardSegment parses a single '{...}' segment containing only a single-segment wildcard ({name}).
func parseWildcardSegment(seg string) (Param, error) {
	if len(seg) < 3 || seg[0] != '{' || seg[len(seg)-1] != '}' {
		return Param{}, fmt.Errorf("malformed wildcard %q", seg)
	}
	rawName := seg[1 : len(seg)-1]
	if strings.ContainsAny(rawName, "{}.") {
		return Param{}, fmt.Errorf("nested braces or '.' in %q", seg)
	}
	if !isValidWildcardName(rawName) {
		return Param{}, fmt.Errorf("invalid param name %q", rawName)
	}
	return Param{raw: rawName}, nil
}

// isValidWildcardName matches net/http isValidWildcardName.
func isValidWildcardName(s string) bool {
	if s == "" {
		return false
	}
	for i, c := range s {
		if !unicode.IsLetter(c) && c != '_' && (i == 0 || !unicode.IsDigit(c)) {
			return false
		}
	}
	return true
}
