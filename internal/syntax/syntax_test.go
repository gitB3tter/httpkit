package syntax

import (
	"slices"
	"testing"
)

func TestSplitList(t *testing.T) {
	tests := []struct {
		name  string
		field string
		sep   byte
		want  []string
	}{
		{name: "empty", field: "", sep: ',', want: nil},
		{name: "simple", field: "a, b,\tc", sep: ',', want: []string{"a", "b", "c"}},
		{name: "empty elements skipped", field: ", a, , b ,", sep: ',', want: []string{"a", "b"}},
		{name: "separator in quotes ignored", field: `a; title="x, y", b`, sep: ',', want: []string{`a; title="x, y"`, "b"}},
		{name: "escaped quote inside quotes", field: `a="foo\",bar", b`, sep: ',', want: []string{`a="foo\",bar"`, "b"}},
		{name: "unterminated quote dropped", field: `a, "unterminated`, sep: ',', want: []string{"a"}},
		{name: "semicolon params", field: `text/html; charset="utf-8;foo"; q=0.8`, sep: ';', want: []string{"text/html", `charset="utf-8;foo"`, "q=0.8"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var got []string
			for _, seg := range SplitList(tc.field, tc.sep) {
				got = append(got, seg)
			}
			if !slices.Equal(got, tc.want) {
				t.Fatalf("SplitList(%q, %q) = %v, want %v", tc.field, tc.sep, got, tc.want)
			}
		})
	}
}

func TestSplitListOffsets(t *testing.T) {
	field := "text/html; q=0.8; level=1"
	var offsets []int
	for off := range SplitList(field, ';') {
		offsets = append(offsets, off)
	}
	want := []int{0, 10, 17}
	if !slices.Equal(offsets, want) {
		t.Fatalf("offsets = %v, want %v", offsets, want)
	}
}

func TestParseWeight(t *testing.T) {
	tests := []struct {
		in     string
		want   Weight
		wantOK bool
	}{
		{"1", 1000, true},
		{"1.", 1000, true},
		{"1.0", 1000, true},
		{"1.00", 1000, true},
		{"1.000", 1000, true},
		{"0", 0, true},
		{"0.", 0, true},
		{"0.0", 0, true},
		{"0.000", 0, true},
		{"0.5", 500, true},
		{"0.12", 120, true},
		{"0.123", 123, true},
		{"", 0, false},
		{"1.001", 0, false},
		{"1.1", 0, false},
		{"2", 0, false},
		{"-0.5", 0, false},
		{"0.1234", 0, false},
		{"0.a", 0, false},
		{".5", 0, false},
	}

	for _, tc := range tests {
		got, ok := ParseWeight(tc.in)
		if got != tc.want || ok != tc.wantOK {
			t.Errorf("ParseWeight(%q) = (%d, %v), want (%d, %v)", tc.in, got, ok, tc.want, tc.wantOK)
		}
	}
}

func TestPercentEncode(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"abc-123_!#$&+.^`|~", "abc-123_!#$&+.^`|~"},
		{"hello world", "hello%20world"},
		{"Übersicht", "%C3%9Cbersicht"},
		{`a"b%c`, "a%22b%25c"},
	}

	for _, tc := range tests {
		if got := PercentEncode(tc.in); got != tc.want {
			t.Errorf("PercentEncode(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestQuoteEscape(t *testing.T) {
	if got := QuoteEscape(`say "hi"\bye`); got != `say \"hi\"\\bye` {
		t.Fatalf("QuoteEscape = %q", got)
	}
}

func TestIsASCII(t *testing.T) {
	if !IsASCII("hello ~!@#") {
		t.Error("expected ASCII string to return true")
	}
	if IsASCII("Übersicht") {
		t.Error("expected non-ASCII string to return false")
	}
}
