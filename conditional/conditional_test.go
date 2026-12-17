package conditional

import (
	"errors"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/gitB3tter/httpkit/routepath"
	"github.com/gitB3tter/httpkit/weblinking"
)

func TestETagGenerators(t *testing.T) {
	weak := WeakETagFromBytes([]byte("hello"))
	if !strings.HasPrefix(string(weak), `W/"`) || !strings.HasSuffix(string(weak), `"`) {
		t.Errorf("WeakETagFromBytes = %q, want W/\"...\"", weak)
	}
	if weak != WeakETagFromBytes([]byte("hello")) {
		t.Errorf("WeakETagFromBytes not deterministic")
	}
	if weak == WeakETagFromBytes([]byte("world")) {
		t.Errorf("WeakETagFromBytes collision for distinct inputs")
	}

	strongBytes := StrongETagFromBytes([]byte("hello"))
	if !strings.HasPrefix(string(strongBytes), `"`) || strings.HasPrefix(string(strongBytes), `W/`) || len(strongBytes) != 66 {
		t.Errorf("GetEtagStrongBytes = %q (len %d), want 66-char quoted sha256", strongBytes, len(strongBytes))
	}

	strongLit := StrongETagLiteral("abc123")
	if strongLit != `"abc123"` {
		t.Errorf("GetEtagStrongLiteral = %q, want %q", strongLit, `"abc123"`)
	}

	type payload struct {
		Name string
		Size int
	}
	s1, err := StrongETagFromValue(payload{Name: "a", Size: 1})
	if err != nil {
		t.Fatalf("GetEtagStrong: %v", err)
	}
	s2, err := StrongETagFromValue(payload{Name: "a", Size: 1})
	if err != nil {
		t.Fatalf("GetEtagStrong: %v", err)
	}
	s3, err := StrongETagFromValue(payload{Name: "b", Size: 1})
	if err != nil {
		t.Fatalf("GetEtagStrong: %v", err)
	}
	if s1 != s2 || s1 == s3 || len(s1) != 66 {
		t.Errorf("GetEtagStrong mismatch: s1=%q s2=%q s3=%q", s1, s2, s3)
	}

	if _, err := StrongETagFromValue(make(chan int)); err == nil {
		t.Errorf("StrongETagFromValue(chan) expected error, got nil")
	}
}

func TestIfNoneMatch(t *testing.T) {
	weak := WeakETagFromBytes([]byte("doc"))
	strong := StrongETagFromBytes([]byte("doc"))
	other := StrongETagFromBytes([]byte("other"))

	tests := []struct {
		name   string
		client []string
		server string
		want   bool
	}{
		{"exact weak match", []string{string(weak)}, string(weak), true},
		{"strong client matches weak server", []string{strings.TrimPrefix(string(weak), "W/")}, string(weak), true},
		{"weak client matches strong server", []string{"W/" + string(strong)}, string(strong), true},
		{"wildcard", []string{"*"}, string(strong), true},
		{"comma separated list", []string{string(other) + ", " + string(strong)}, string(strong), true},
		{"multiple headers", []string{string(other), string(strong)}, string(strong), true},
		{"mismatch", []string{string(other)}, string(strong), false},
		{"empty", nil, string(strong), false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := IfNoneMatch(tc.client, StrongETag(tc.server)); got != tc.want {
				t.Errorf("IfNoneMatch(%v, %q) = %v, want %v", tc.client, tc.server, got, tc.want)
			}
		})
	}
}

func TestIfMatch(t *testing.T) {
	strong := StrongETagLiteral("deadbeef")
	other := StrongETagLiteral("cafebabe")
	weakSame := "W/" + string(strong)

	tests := []struct {
		name   string
		client []string
		want   error
	}{
		{"nil slice", nil, ErrPreconditionRequired},
		{"empty slice", []string{}, ErrPreconditionRequired},
		{"single empty string", []string{""}, ErrPreconditionRequired},
		{"whitespace only", []string{"  \t  "}, ErrPreconditionRequired},
		{"comma only", []string{" , , "}, ErrPreconditionFailed},
		{"unclosed quote", []string{`"abc`}, ErrPreconditionFailed},
		{"weak etag rejected", []string{weakSame}, ErrPreconditionFailed},
		{"mismatched strong etag", []string{string(other)}, ErrPreconditionFailed},
		{"matching strong etag", []string{string(strong)}, nil},
		{"wildcard", []string{"*"}, nil},
		{"weak then matching strong in same header", []string{weakSame + ", " + string(strong)}, nil},
		{"weak then matching strong in separate headers", []string{weakSame, string(strong)}, nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := IfMatch(tc.client, strong)
			if !errors.Is(err, tc.want) {
				t.Errorf("IfMatch(%v) = %v, want %v", tc.client, err, tc.want)
			}
		})
	}
}

func TestRFC9110ComparisonAndQuotedCommas(t *testing.T) {
	// RFC 9110 §8.8.3.2 comparison table
	w1 := WeakETag(`W/"1"`)
	s1 := StrongETagLiteral("1")
	empty := StrongETagLiteral("")

	if w1.String() != `W/"1"` || s1.String() != `"1"` {
		t.Fatalf("String() = (%q, %q)", w1.String(), s1.String())
	}
	if !IfNoneMatch([]string{`W/"1"`}, w1) {
		t.Error(`RFC 9110 §8.8.3.2: W/"1" vs W/"1" weak match should be true`)
	}
	if !IfNoneMatch([]string{`W/"1"`}, s1) {
		t.Error(`RFC 9110 §8.8.3.2: W/"1" vs "1" weak match should be true`)
	}
	if !IfNoneMatch([]string{`"1"`}, s1) {
		t.Error(`RFC 9110 §8.8.3.2: "1" vs "1" weak match should be true`)
	}
	if !IfNoneMatch([]string{`""`}, empty) || IfMatch([]string{`""`}, empty) != nil {
		t.Error(`empty opaque-tag "" should match ""`)
	}
	if !errors.Is(IfMatch([]string{`W/"1"`}, s1), ErrPreconditionFailed) {
		t.Error(`RFC 9110 §8.8.3.2: W/"1" vs "1" strong match should fail`)
	}

	// RFC 9110 §13.1.1 / §13.1.2 list examples
	xyzzy := StrongETagLiteral("xyzzy")
	r2d2 := StrongETagLiteral("r2d2xxxx")
	listHeader := []string{`"xyzzy", "r2d2xxxx", "c3piozzzz"`}
	if err := IfMatch(listHeader, r2d2); err != nil {
		t.Errorf("IfMatch RFC list = %v, want nil", err)
	}
	if !IfNoneMatch(listHeader, xyzzy) {
		t.Error("IfNoneMatch RFC list = false, want true")
	}

	// Quoted comma inside opaque-tag
	commaTag := StrongETagLiteral("a,b")
	if err := IfMatch([]string{`"a,b", "c"`}, commaTag); err != nil {
		t.Errorf("IfMatch with quoted comma = %v, want nil", err)
	}
	if !IfNoneMatch([]string{`"a,b", "c"`}, commaTag) {
		t.Error("IfNoneMatch with quoted comma = false, want true")
	}
}

func TestStrongETagFromValueDeterministicWithMaps(t *testing.T) {
	type doc struct{ M map[string]int }
	d := doc{M: make(map[string]int)}
	for i := range 100 {
		d.M[strconv.Itoa(i)] = i
	}
	seen := make(map[StrongETag]struct{})
	for range 50 {
		etag, err := StrongETagFromValue(d)
		if err != nil {
			t.Fatalf("StrongETagFromValue: %v", err)
		}
		seen[etag] = struct{}{}
	}
	if len(seen) != 1 {
		t.Errorf("StrongETagFromValue produced %d distinct ETags for the same map value, want 1", len(seen))
	}
}

// Guards against types without exported fields silently encoding as {}.
func TestStrongETagFromValueSensitiveToHttpkitTypes(t *testing.T) {
	type doc struct {
		Self  weblinking.Link
		Links weblinking.Links
		Route routepath.Template
	}
	base := doc{
		Self:  weblinking.New(weblinking.Self, url.URL{Path: "/a"}),
		Links: weblinking.Links{weblinking.New(weblinking.Item, url.URL{Path: "/a/1"})},
		Route: routepath.MustTemplate("/a/{id}"),
	}
	variants := map[string]doc{
		"Link":     {Self: weblinking.New(weblinking.Self, url.URL{Path: "/b"}), Links: base.Links, Route: base.Route},
		"Links":    {Self: base.Self, Links: weblinking.Links{weblinking.New(weblinking.Item, url.URL{Path: "/a/2"})}, Route: base.Route},
		"Template": {Self: base.Self, Links: base.Links, Route: routepath.MustTemplate("/b/{id}")},
	}
	baseETag, err := StrongETagFromValue(base)
	if err != nil {
		t.Fatalf("StrongETagFromValue: %v", err)
	}
	for field, v := range variants {
		etag, err := StrongETagFromValue(v)
		if err != nil {
			t.Fatalf("StrongETagFromValue: %v", err)
		}
		if etag == baseETag {
			t.Errorf("changing %s did not change the ETag", field)
		}
	}
}
