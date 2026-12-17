package mediatype

import (
	"mime"
	"slices"
	"testing"
)

// canonizeParams relies on mime.FormatMediaType separating type and
// parameters by exactly goMimeSep.
func TestFormatMediaTypeSpacing(t *testing.T) {
	if got := mime.FormatMediaType(placeHolderMediaType, map[string]string{"k": "v"}); got != placeHolderMediaType+goMimeSep+"k=v" {
		t.Fatalf("mime.FormatMediaType spacing changed: got %q", got)
	}
}

func TestNegotiateRFC9110(t *testing.T) {
	supported := Types{HTML, JSON, LinksetJSON}

	tests := []struct {
		name        string
		accept      []string
		support     Types
		expectType  Type
		expectMatch bool
	}{
		{
			name:        "empty Accept",
			accept:      nil,
			support:     supported,
			expectType:  supported[0],
			expectMatch: true,
		},
		{
			name:        "blank Accept field treated as absent",
			accept:      []string{""},
			support:     supported,
			expectType:  supported[0],
			expectMatch: true,
		},
		{
			name:        "whitespace-only Accept fields treated as absent",
			accept:      []string{" \t", ""},
			support:     supported,
			expectType:  supported[0],
			expectMatch: true,
		},
		{
			name:        "only invalid media ranges => not acceptable",
			accept:      []string{"garbage"},
			support:     supported,
			expectType:  Type{},
			expectMatch: false,
		},
		{
			name:        "wildcard + explicit exclusion",
			accept:      []string{"*/*, application/json;q=0"},
			support:     Types{JSON, HTML},
			expectType:  HTML,
			expectMatch: true,
		},
		{
			name:        "supported type excluded",
			accept:      []string{"text/html;q=0.000"},
			support:     Types{HTML},
			expectType:  Type{},
			expectMatch: false,
		},
		{
			name:        "specific > wildcard when both apply to type",
			accept:      []string{"*/*;q=0.9, application/json;q=0.4"},
			support:     Types{JSON, HTML},
			expectType:  HTML,
			expectMatch: true,
		},
		{
			name:        "client order as last tiebreaker (specificity irrelevent between same weight types)",
			accept:      []string{"application/json, text/html; charset=utf-8"},
			support:     Types{HTML, JSON},
			expectType:  JSON,
			expectMatch: true,
		},
		{
			name:        "wildcard w. higher weight > exact type",
			accept:      []string{"text/*;q=0.9, text/html;q=0.5"},
			support:     Types{HTML, TextPlain},
			expectType:  TextPlain,
			expectMatch: true,
		},
		{
			name:        "accept-ext",
			accept:      []string{"text/html;q=0.4, application/linkset+json;q=0.9;ext=custom"},
			support:     supported,
			expectType:  LinksetJSON,
			expectMatch: true,
		},
		{
			name:        "unknown media type parameter ",
			accept:      []string{"text/html;q=0.4, application/json;charset=utf-8;q=0.9"},
			support:     supported,
			expectType:  HTML,
			expectMatch: true,
		},
		{
			name:        "multiple Accept header lines",
			accept:      []string{"text/plain;q=0.5", "application/json;q=0.9"},
			support:     supported,
			expectType:  JSON,
			expectMatch: true,
		},
		// RFC 9110 §12.5.1 canonical examples
		{
			name:        "RFC 9110 audio/* vs audio/basic",
			accept:      []string{"audio/*; q=0.2, audio/basic"},
			support:     Types{MustParse("audio/mpeg"), MustParse("audio/basic")},
			expectType:  MustParse("audio/basic"),
			expectMatch: true,
		},
		{
			name:        "RFC 9110 text/plain;q=0.5, text/html, text/x-dvi;q=0.8, text/x-c",
			accept:      []string{"text/plain; q=0.5, text/html, text/x-dvi; q=0.8, text/x-c"},
			support:     Types{MustParse("text/plain"), MustParse("text/x-dvi"), HTML},
			expectType:  HTML,
			expectMatch: true,
		},
		{
			name:        "RFC 9110 precedence table: flowed wins over plain",
			accept:      []string{"text/*;q=0.3, text/plain;q=0.7, text/plain;format=flowed, text/plain;format=fixed;q=0.4, */*;q=0.5"},
			support:     Types{MustParse("text/plain; format=fixed"), MustParse("text/plain"), MustParse("text/plain; format=flowed")},
			expectType:  MustParse("text/plain; format=flowed"),
			expectMatch: true,
		},
		{
			name:        "RFC 9110 precedence table: image/jpeg (0.5) beats text/html (0.3)",
			accept:      []string{"text/*;q=0.3, text/plain;q=0.7, text/plain;format=flowed, text/plain;format=fixed;q=0.4, */*;q=0.5"},
			support:     Types{HTML, JPEG},
			expectType:  JPEG,
			expectMatch: true,
		},
		{
			name:        "RFC 9110 precedence table: text/plain;format=fixed (0.4) beats text/html (0.3)",
			accept:      []string{"text/*;q=0.3, text/plain;q=0.7, text/plain;format=flowed, text/plain;format=fixed;q=0.4, */*;q=0.5"},
			support:     Types{HTML, MustParse("text/plain; format=fixed")},
			expectType:  MustParse("text/plain; format=fixed"),
			expectMatch: true,
		},
		// Funky / invalid q-values and malformed ranges
		{
			name:        "invalid q-values ignored while valid sibling negotiates",
			accept:      []string{"text/html;q=1.5, text/markdown;q=0.1234, application/json;q=-0.1, ;q=0.5, text/plain;q=abc, application/linkset+json;q=0.4"},
			support:     Types{HTML, Markdown, JSON, TextPlain, LinksetJSON},
			expectType:  LinksetJSON,
			expectMatch: true,
		},
		{
			name:        "malformed media ranges skipped gracefully",
			accept:      []string{"*/html, not-a-type, , application/json;q=0.7"},
			support:     Types{HTML, JSON},
			expectType:  JSON,
			expectMatch: true,
		},
		{
			name:        "quoted param containing comma and semicolon",
			accept:      []string{`text/plain; note="a,b;q=0.1"; q=0.8, application/json; q=0.5`},
			support:     Types{JSON, MustParse(`text/plain; note="a,b;q=0.1"`)},
			expectType:  MustParse(`text/plain; note="a,b;q=0.1"`),
			expectMatch: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			parsed := ParseAccept(tc.accept)
			gotType, gotMatch := tc.support.Negotiate(parsed)
			if gotMatch != tc.expectMatch {
				t.Fatalf("Negotiate(%v) match = %v, want %v (gotType=%v)", tc.accept, gotMatch, tc.expectMatch, gotType)
			}
			if gotMatch && gotType != tc.expectType {
				t.Errorf("Negotiate(%v) type = %v, want %v", tc.accept, gotType, tc.expectType)
			}
		})
	}
}

func TestParseAndTypeMethods(t *testing.T) {
	// Canonicalization & comparability
	a := MustParse(`TEXT/HTML; Charset="UTF-8"`)
	if a != HTML {
		t.Errorf("canonical HTML = %q, want %q", a, HTML)
	}
	p1 := MustParse("text/plain; b=2; a=1")
	p2 := MustParse("text/plain; a=1; b=2")
	if p1 != p2 {
		t.Errorf("param ordering broke equality: %q != %q", p1, p2)
	}

	// Reject wildcards and invalid syntax
	for _, bad := range []string{"", "*/*", "text/*", "*/html", "invalid"} {
		if _, err := Parse(bad); err == nil {
			t.Errorf("Parse(%q) succeeded, want error", bad)
		}
	}

	// Essence, String, MarshalText, zero value
	if got := HTML.Essence(); got != "text/html" {
		t.Errorf("HTML.Essence() = %q, want text/html", got)
	}
	if got := (Type{}).Essence(); got != "" {
		t.Errorf("zero.Essence() = %q, want empty", got)
	}
	if got := (Type{}).String(); got != "" {
		t.Errorf("zero.String() = %q, want empty", got)
	}
	if b, err := JSON.MarshalText(); err != nil || string(b) != "application/json" {
		t.Errorf("JSON.MarshalText() = (%q, %v)", b, err)
	}

	// SharesSyntax
	if !LinksetJSON.SharesSyntax(JSON) {
		t.Error("LinksetJSON.SharesSyntax(JSON) = false, want true")
	}
	if !LinksetJSON.SharesSyntax(ProblemJSON) {
		t.Error("LinksetJSON.SharesSyntax(ProblemJSON) = false, want true")
	}
	if LinksetJSON.SharesSyntax(HTML) {
		t.Error("LinksetJSON.SharesSyntax(HTML) = true, want false")
	}
	if (Type{}).SharesSyntax(JSON) || JSON.SharesSyntax(Type{}) {
		t.Error("zero Type SharesSyntax should be false")
	}

	// Types.Sorted & Types.String
	unsorted := Types{TextPlain, JSON, HTML}
	sorted := unsorted.Sorted()
	wantSorted := Types{JSON, HTML, TextPlain}
	if !slices.Equal(sorted, wantSorted) {
		t.Errorf("Sorted() = %v, want %v", sorted, wantSorted)
	}
	if got := (Types{JSON, HTML}).String(); got != "application/json,text/html; charset=utf-8" {
		t.Errorf("Types.String() = %q", got)
	}
}

func TestSupportsAndExplicitlyAccepts(t *testing.T) {
	// Multipart requires boundary
	if !(Types{MultipartForm}).Supports(MustParse("multipart/form-data; boundary=abc")) {
		t.Error("multipart with boundary should be supported")
	}
	if (Types{MultipartForm}).Supports(MultipartForm) {
		t.Error("multipart without boundary should be rejected")
	}
	if (Types{MultipartForm}).Supports(MustParse("multipart/form-data; charset=utf-8")) {
		t.Error("multipart with other params but without boundary should be rejected")
	}

	// Quoted & escaped parameter matching exercises cleanValue escape path
	quoted := MustParse(`text/plain; note="say \"hi\" \\ bye"`)
	if !(Types{quoted}).Supports(quoted) {
		t.Error("quoted escaped param should match itself")
	}
	differentNote := MustParse(`text/plain; note="other"`)
	if (Types{quoted}).Supports(differentNote) {
		t.Error("mismatched param value should be rejected")
	}
	// Unrestricted server type accepts extra client params
	if !(Types{MustParse("text/plain")}).Supports(quoted) {
		t.Error("unrestricted text/plain should accept parameterized text/plain")
	}

	// ExplicitlyAccepts ignores */* and q=0
	ranges := ParseAccept([]string{"*/*, text/html;q=0, application/json;q=0.8, text/*;q=0.5"})
	if ranges.ExplicitlyAccepts(PNG) {
		t.Error("ExplicitlyAccepts should ignore */*")
	}
	if ranges.ExplicitlyAccepts(HTML) {
		t.Error("ExplicitlyAccepts should reject q=0")
	}
	if !ranges.ExplicitlyAccepts(JSON) {
		t.Error("ExplicitlyAccepts should accept application/json")
	}
	if !ranges.ExplicitlyAccepts(TextPlain) {
		t.Error("ExplicitlyAccepts should accept text/* for text/plain")
	}
	if got := ranges.String(); got == "" {
		t.Error("AcceptedRanges.String() should not be empty")
	}
}
