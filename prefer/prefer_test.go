package prefer

import (
	"slices"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name   string
		values []string
		want   Preferences
	}{
		{name: "empty", values: nil, want: nil},
		{name: "single", values: []string{"return=minimal"}, want: Preferences{ReturnMinimal}},
		{name: "multiple in one header", values: []string{"return=representation, handling=lenient"}, want: Preferences{ReturnRepresentation, HandlingLenient}},
		{name: "multiple header lines", values: []string{"handling=strict", "return=minimal"}, want: Preferences{HandlingStrict, ReturnMinimal}},
		{name: "first wins on duplicate token", values: []string{"return=minimal, return=representation"}, want: Preferences{ReturnMinimal}},
		{name: "case insensitive key and quoted value", values: []string{`RETURN="minimal", Handling="lenient"`}, want: Preferences{ReturnMinimal, HandlingLenient}},
		{name: "ignores params and unknown tokens", values: []string{"respond-async, return=minimal; foo=bar, handling=unknown"}, want: Preferences{ReturnMinimal}},
		{name: "RFC 7240 unrecognized tokens only", values: []string{"respond-async, wait=100"}, want: nil},
		{name: "quoted comma inside preference parameter", values: []string{`return=minimal; foo="a,b", handling=strict`}, want: Preferences{ReturnMinimal, HandlingStrict}},
		{name: "first wins across separate header lines", values: []string{"return=minimal", "return=representation"}, want: Preferences{ReturnMinimal}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Parse(tc.values)
			if !slices.Equal(got, tc.want) {
				t.Fatalf("Parse(%q) = %v, want %v", tc.values, got, tc.want)
			}
		})
	}
}

func TestPreferencesHas(t *testing.T) {
	prefs := Preferences{ReturnMinimal, HandlingLenient}
	if !prefs.Has(ReturnMinimal) || !prefs.Has(HandlingLenient) {
		t.Fatal("expected Has to return true for present preferences")
	}
	if prefs.Has(HandlingStrict) {
		t.Fatal("expected Has to return false for absent preference")
	}
	if got := prefs.String(); got != "return=minimal, handling=lenient" {
		t.Fatalf("String() = %q, want %q", got, "return=minimal, handling=lenient")
	}
	if got := (Preferences{}).String(); got != "" {
		t.Fatalf("empty String() = %q, want empty", got)
	}
}
