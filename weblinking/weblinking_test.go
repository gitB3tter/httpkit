package weblinking

import (
	"encoding/json"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/gitB3tter/httpkit/mediatype"
	"golang.org/x/text/language"
)

func TestWebLinking(t *testing.T) {

	t.Run("ASCII title", func(t *testing.T) {
		l := New(Item, url.URL{Path: "/texts/1"}).
			WithTitle("Works of Shakespeare")

		got := l.String()
		if !strings.Contains(got, `title="Works of Shakespeare"`) {
			t.Errorf("expected RFC 8187 title*=UTF-8'de'... in %q", got)
		}
	})

	t.Run("UTF-8 non-ASCII title + title language", func(t *testing.T) {
		l := New(Up, url.URL{Path: "/suggestions"}).
			WithTitle("Vorschläge").
			WithTitleLang(language.German)

		got := l.String()
		if !strings.Contains(got, "title*=UTF-8'de'") {
			t.Errorf("expected RFC 8187 title*=UTF-8'de'... in %q", got)
		}
	})

	t.Run("RFC 9264 application/linkset+json structure", func(t *testing.T) {
		links := Links{
			New(Self, url.URL{Path: "/suggestions"}),
			New(Next, url.URL{Path: "/suggestions"}).
				WithQueryVal("text", "to be ").
				WithTitle("be"),
			New(Next, url.URL{Path: "/suggestions"}).
				WithQueryVal("text", "to crack ").
				WithTitle("crack"),
		}

		raw, err := json.Marshal(links)
		if err != nil {
			t.Fatalf("MarshalJSON failed: %v", err)
		}

		var parsed struct {
			Linkset []map[string]any `json:"linkset"`
		}
		if err := json.Unmarshal(raw, &parsed); err != nil {
			t.Fatalf("invalid JSON produced: %v", err)
		}
		if len(parsed.Linkset) != 1 {
			t.Fatalf("len(linkset) = %d, want 1", len(parsed.Linkset))
		}
		nextSlice, ok := parsed.Linkset[0]["next"].([]any)
		if !ok || len(nextSlice) != 2 {
			t.Errorf("linkset[0].next = %#v, want 2 items", parsed.Linkset[0]["next"])
		}
	})
}

func TestLinksStringUpTo(t *testing.T) {
	l1 := New(Self, url.URL{Path: "/texts"})
	l2 := New(Up, url.URL{Path: "/"})
	l3 := New(CreateForm, url.URL{Path: "/texts/new"})
	s1 := l1.String()
	s2 := l2.String()
	twoLinks := s1 + ", " + s2
	threeLinks := twoLinks + ", " + l3.String()

	t.Run("empty links", func(t *testing.T) {
		for _, maxBytes := range []int{-1, 0, 100} {
			got, truncated := (Links{}).StringUpTo(maxBytes)
			if got != "" || truncated {
				t.Errorf("maxBytes=%d: got (%q, %v), want (\"\", false)", maxBytes, got, truncated)
			}
		}
	})

	t.Run("non-empty with non-positive maxBytes", func(t *testing.T) {
		links := Links{l1}
		for _, maxBytes := range []int{-5, 0} {
			got, truncated := links.StringUpTo(maxBytes)
			if got != "" || !truncated {
				t.Errorf("maxBytes=%d: got (%q, %v), want (\"\", true)", maxBytes, got, truncated)
			}
		}
	})

	t.Run("exact fit and 1-byte-under fit preserve priority order", func(t *testing.T) {
		links := Links{l1, l2, l3}

		gotFull, truncated := links.StringUpTo(len(threeLinks))
		if gotFull != threeLinks || truncated {
			t.Errorf("exact full: got (%q, %v), want (%q, false)", gotFull, truncated, threeLinks)
		}

		gotTwo, truncated := links.StringUpTo(len(threeLinks) - 1)
		if gotTwo != twoLinks || !truncated {
			t.Errorf("1 under full: got (%q, %v), want (%q, true)", gotTwo, truncated, twoLinks)
		}

		gotExactTwo, truncated := links.StringUpTo(len(twoLinks))
		if gotExactTwo != twoLinks || !truncated {
			t.Errorf("exact two: got (%q, %v), want (%q, true)", gotExactTwo, truncated, twoLinks)
		}

		gotOne, truncated := links.StringUpTo(len(twoLinks) - 1)
		if gotOne != s1 || !truncated {
			t.Errorf("1 under two: got (%q, %v), want (%q, true)", gotOne, truncated, s1)
		}

		gotNone, truncated := links.StringUpTo(len(s1) - 1)
		if gotNone != "" || !truncated {
			t.Errorf("1 under one: got (%q, %v), want (\"\", true)", gotNone, truncated)
		}
	})

	t.Run("does not skip oversized link for smaller later link", func(t *testing.T) {
		big := New(Item, url.URL{Path: "/texts/123"}).WithTitle("A very long item title that exceeds small budget")
		small := New(Up, url.URL{Path: "/"})
		links := Links{small, big, small}

		budget := len(small.String()) + 2 + len(small.String()) + 1
		got, truncated := links.StringUpTo(budget)
		if got != small.String() || !truncated {
			t.Errorf("got (%q, %v), want (%q, true)", got, truncated, small.String())
		}
	})
}

func TestLinksStringUpToWithFallback(t *testing.T) {
	l1 := New(Self, url.URL{Path: "/texts"})
	l2 := New(Up, url.URL{Path: "/"})
	l3 := New(CreateForm, url.URL{Path: "/texts/new"})
	fallback := New(Linkset, url.URL{Path: "/texts"})
	links := Links{l1, l2, l3}

	full := links.String()
	fb := fallback.String()

	t.Run("all fit omits fallback", func(t *testing.T) {
		got, truncated := links.StringUpToWithFallback(len(full), fallback)
		if got != full || truncated {
			t.Errorf("got (%q, %v), want (%q, false)", got, truncated, full)
		}
	})

	t.Run("overflow includes leading links plus fallback within budget", func(t *testing.T) {
		budget := len(l1.String()) + 2 + len(fb) + 5
		got, truncated := links.StringUpToWithFallback(budget, fallback)
		want := l1.String() + ", " + fb
		if got != want || !truncated {
			t.Errorf("got (%q, %v), want (%q, true)", got, truncated, want)
		}
		if len(got) > budget {
			t.Errorf("len(got)=%d exceeds budget=%d", len(got), budget)
		}
	})

	t.Run("overflow with room only for fallback", func(t *testing.T) {
		got, truncated := links.StringUpToWithFallback(len(fb), fallback)
		if got != fb || !truncated {
			t.Errorf("got (%q, %v), want (%q, true)", got, truncated, fb)
		}
	})

	t.Run("fallback larger than maxBytes returns empty and truncated", func(t *testing.T) {
		got, truncated := links.StringUpToWithFallback(len(fb)-1, fallback)
		if got != "" || !truncated {
			t.Errorf("got (%q, %v), want (\"\", true)", got, truncated)
		}
	})

	t.Run("zero fallback behaves like StringUpTo", func(t *testing.T) {
		got, truncated := links.StringUpToWithFallback(len(full)-1, Link{})
		want, wantTrunc := links.StringUpTo(len(full) - 1)
		if got != want || truncated != wantTrunc {
			t.Errorf("got (%q, %v), want (%q, %v)", got, truncated, want, wantTrunc)
		}
	})
}

func TestLinksExcludeAndHeaderValues(t *testing.T) {
	lSelf := New(Self, url.URL{Path: "/texts"})
	lItem := New(Item, url.URL{Path: "/texts/1"})
	lUp := New(Up, url.URL{Path: "/"})
	lCF := New(CreateForm, url.URL{Path: "/texts/new"})
	links := Links{lSelf, lItem, lUp, lCF}

	gotSingle := links.Exclude(Item)
	if !slices.Equal(gotSingle, Links{lSelf, lUp, lCF}) {
		t.Errorf("Exclude(Item) = %#v", gotSingle)
	}

	gotMulti := links.Exclude(Item, CreateForm)
	if !slices.Equal(gotMulti, Links{lSelf, lUp}) {
		t.Errorf("Exclude(Item, CreateForm) = %#v", gotMulti)
	}

	if gotEmpty := (Links{}).HeaderValues(); gotEmpty != nil {
		t.Errorf("(Links{}).HeaderValues() = %#v, want nil", gotEmpty)
	}

	gotVals := Links{lSelf, lUp}.HeaderValues()
	wantVals := []string{lSelf.String(), lUp.String()}
	if !slices.Equal(gotVals, wantVals) {
		t.Errorf("HeaderValues() = %#v, want %#v", gotVals, wantVals)
	}
}

func TestAncestors(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		if got := Ancestors(); got != nil {
			t.Errorf("Ancestors() = %#v, want nil", got)
		}
	})

	t.Run("single", func(t *testing.T) {
		l := New(Up, url.URL{Path: "/"}).WithTitle("Home")
		got := Ancestors(l)
		if len(got) != 1 || got[0].Context() != nil {
			t.Errorf("Ancestors(single) = %#v", got)
		}
	})

	t.Run("chain", func(t *testing.T) {
		in := []Link{
			New(Up, url.URL{Path: "/"}).WithTitle("Home"),
			New(Up, url.URL{Path: "/texts"}).WithTitle("Texts"),
			New(Up, url.URL{Path: "/texts/1"}).WithTitle("Text 1"),
		}
		out := Ancestors(in...)

		if len(out) != 3 {
			t.Fatalf("len(out) = %d, want 3", len(out))
		}
		if out[0].Context() == nil || out[0].Context().String() != "/texts" {
			t.Errorf("out[0].Context() = %v, want /texts", out[0].Context())
		}
		if out[1].Context() == nil || out[1].Context().String() != "/texts/1" {
			t.Errorf("out[1].Context() = %v, want /texts/1", out[1].Context())
		}
		if out[2].Context() != nil {
			t.Errorf("out[2].Context() = %v, want nil", out[2].Context())
		}
		for i, orig := range in {
			if orig.Context() != nil {
				t.Errorf("in[%d].Context() mutated to %v", i, orig.Context())
			}
		}

		header := out[0].String()
		if !strings.Contains(header, `anchor="/texts"`) || !strings.Contains(header, `rel="up"`) {
			t.Errorf("out[0].String() = %q, want anchor=\"/texts\" and rel=\"up\"", header)
		}

		raw, err := json.Marshal(out)
		if err != nil {
			t.Fatalf("json.Marshal(out) failed: %v", err)
		}
		var parsed struct {
			Linkset []map[string]any `json:"linkset"`
		}
		if err := json.Unmarshal(raw, &parsed); err != nil {
			t.Fatalf("json.Unmarshal failed: %v", err)
		}
		if len(parsed.Linkset) != 3 {
			t.Fatalf("len(linkset) = %d, want 3", len(parsed.Linkset))
		}
		for i, obj := range parsed.Linkset {
			if _, hasEmpty := obj[""]; hasEmpty {
				t.Errorf("linkset[%d] has empty rel key: %#v", i, obj)
			}
		}
	})
}

func TestRFC8288AndRFC8187Formatting(t *testing.T) {
	// RFC 8288 §3.5: simple link with ASCII title
	u1, _ := url.Parse("http://example.com/TheBook/chapter2")
	got1 := New(Previous, *u1).WithTitle("previous chapter").String()
	want1 := `<http://example.com/TheBook/chapter2>; rel="previous"; title="previous chapter"`
	if got1 != want1 {
		t.Errorf("got %q, want %q", got1, want1)
	}

	// RFC 8288 §3.5 / RFC 8187: title* with language tag
	got2 := New(Previous, url.URL{Path: "/TheBook/chapter2"}).
		WithTitle("letztes Kapitel").
		WithTitleLang(language.German).
		String()
	want2 := `</TheBook/chapter2>; rel="previous"; title*=UTF-8'de'letztes%20Kapitel`
	if got2 != want2 {
		t.Errorf("got %q, want %q", got2, want2)
	}

	// RFC 8288 §3.5: extension relation type
	got3 := New(Rel("http://example.net/foo"), url.URL{Path: "/"}).String()
	want3 := `</>; rel="http://example.net/foo"`
	if got3 != want3 {
		t.Errorf("got %q, want %q", got3, want3)
	}

	// RFC 8288 §3.5: anchor attribute via WithContext
	anchor := &url.URL{Fragment: "foo"}
	got4 := New(Copyright, url.URL{Path: "/terms"}).WithContext(anchor).String()
	want4 := `</terms>; anchor="#foo"; rel="copyright"`
	if got4 != want4 {
		t.Errorf("got %q, want %q", got4, want4)
	}

	// Non-ASCII UTF-8 title without explicit titleLang -> UTF-8''...
	got5 := New(Up, url.URL{Path: "/"}).WithTitle("Übersicht").String()
	want5 := `</>; rel="up"; title*=UTF-8''%C3%9Cbersicht`
	if got5 != want5 {
		t.Errorf("got %q, want %q", got5, want5)
	}

	// ASCII title with quotes and backslashes escaped
	got6 := New(Item, url.URL{Path: "/q"}).WithTitle(`say "hi" \ bye`).String()
	want6 := `</q>; rel="item"; title="say \"hi\" \\ bye"`
	if got6 != want6 {
		t.Errorf("got %q, want %q", got6, want6)
	}
}

func TestRFC9264LinksetAndTargetMerging(t *testing.T) {
	// Multiple hreflang and title* for the same target should merge in application/linkset+json
	links := Links{
		New(Alternate, url.URL{Path: "/doc"}).WithType(mediatype.HTML).WithLang(language.English).WithTitle("Doc").WithTitleLang(language.English),
		New(Alternate, url.URL{Path: "/doc"}).WithType(mediatype.HTML).WithLang(language.German).WithTitle("Doku").WithTitleLang(language.German),
	}

	raw, err := json.Marshal(links)
	if err != nil {
		t.Fatalf("MarshalJSON failed: %v", err)
	}
	wantJSON := `{"linkset":[{"alternate":[{"href":"/doc","type":"text/html; charset=utf-8","hreflang":["en","de"],"title*":[{"value":"Doc","language":"en"},{"value":"Doku","language":"de"}]}]}]}`
	if string(raw) != wantJSON {
		t.Errorf("MarshalJSON =\n%s\nwant:\n%s", raw, wantJSON)
	}

	// application/linkset multiline serialization
	ls := Links{
		New(Self, url.URL{Path: "/texts"}),
		New(Up, url.URL{Path: "/"}).WithTitle("Home"),
	}.Linkset()
	wantLS := "</texts>;\nrel=\"self\",\n</>;\nrel=\"up\";\ntitle=\"Home\""
	if ls != wantLS {
		t.Errorf("Linkset() =\n%q\nwant:\n%q", ls, wantLS)
	}
}

func TestAlternatesFilterAndAccessors(t *testing.T) {
	target := url.URL{Path: "/texts"}
	langs := []language.Tag{language.English, language.German}
	types := []mediatype.Type{mediatype.HTML, mediatype.JSON}

	all := AllAlternates(target, langs, types...)
	if len(all) != 4 {
		t.Fatalf("AllAlternates len = %d, want 4", len(all))
	}

	alts := Alternates(target, language.English, mediatype.HTML, langs, types...)
	if len(alts) != 2 {
		t.Fatalf("Alternates len = %d, want 2", len(alts))
	}
	if alts[0].Language() != language.German || alts[0].Lang() != "de" {
		t.Errorf("alts[0] lang = (%v, %q), want (de, \"de\")", alts[0].Language(), alts[0].Lang())
	}
	if alts[1].Type() != mediatype.JSON || alts[1].Lang() != "" {
		t.Errorf("alts[1] = (type=%v, lang=%q)", alts[1].Type(), alts[1].Lang())
	}

	// Filter & First
	links := Links{
		New(Self, target).WithTitle("Texts"),
		New(Item, url.URL{Path: "/texts/1"}).WithQuery(url.Values{"v": {"2"}}),
	}
	if got := links.Filter(Item); len(got) != 1 || got[0].Target() != "/texts/1?v=2" {
		t.Errorf("Filter(Item) = %#v", got)
	}
	if first, ok := links.First(Self); !ok || first.Rel() != Self || first.Title() != "Texts" {
		t.Errorf("First(Self) = (%#v, %v)", first, ok)
	}
	if _, ok := links.First(Next); ok {
		t.Error("First(Next) = true, want false")
	}

	// MarshalText (single Link encodes as its header string in JSON)
	txt, err := links[0].MarshalText()
	if err != nil || string(txt) != links[0].String() {
		t.Errorf("MarshalText() = (%q, %v), want %q", txt, err, links[0].String())
	}
	raw, err := json.Marshal(struct{ L Link }{links[0]})
	want := `{"L":"\u003c/texts\u003e; rel=\"self\"; title=\"Texts\""}`
	if err != nil || string(raw) != want {
		t.Errorf("json.Marshal(struct{L Link}) = (%s, %v), want %s", raw, err, want)
	}
}

func TestLinksetTargetMergeRules(t *testing.T) {
	a := New(Alternate, url.URL{Path: "/a"})
	tests := []struct {
		name  string
		links Links
		want  string
	}{
		{
			name:  "plain title + no title merge",
			links: Links{a.WithTitle("Doc").WithLang(language.English), a.WithLang(language.German)},
			want:  `[{"href":"/a","hreflang":["en","de"],"title":"Doc"}]`,
		},
		{
			name:  "conflicting plain titles stay separate",
			links: Links{a.WithTitle("A"), a.WithTitle("B")},
			want:  `[{"href":"/a","title":"A"},{"href":"/a","title":"B"}]`,
		},
		{
			name: "conflicting title* in same language stay separate",
			links: Links{
				a.WithTitle("Doku").WithTitleLang(language.German),
				a.WithTitle("Dokument").WithTitleLang(language.German),
			},
			want: `[{"href":"/a","title*":[{"value":"Doku","language":"de"}]},{"href":"/a","title*":[{"value":"Dokument","language":"de"}]}]`,
		},
		{
			name:  "duplicate hreflang de-duplicated",
			links: Links{a.WithLang(language.English), a.WithLang(language.English)},
			want:  `[{"href":"/a","hreflang":["en"]}]`,
		},
		{
			name:  "duplicate title* de-duplicated",
			links: Links{a.WithTitle("Doku").WithTitleLang(language.German), a.WithTitle("Doku").WithTitleLang(language.German)},
			want:  `[{"href":"/a","title*":[{"value":"Doku","language":"de"}]}]`,
		},
		{
			name:  "different type stays separate",
			links: Links{a.WithType(mediatype.HTML), a.WithType(mediatype.JSON)},
			want:  `[{"href":"/a","type":"text/html; charset=utf-8"},{"href":"/a","type":"application/json"}]`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			raw, err := json.Marshal(tc.links)
			if err != nil {
				t.Fatalf("MarshalJSON: %v", err)
			}
			want := `{"linkset":[{"alternate":` + tc.want + `}]}`
			if string(raw) != want {
				t.Errorf("MarshalJSON =\n%s\nwant:\n%s", raw, want)
			}
		})
	}
}
