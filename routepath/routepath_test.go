package routepath

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestParseParam(t *testing.T) {
	for _, valid := range []string{"id", "textID", "_a1", "a_b_2"} {
		p, err := ParseParam(valid)
		if err != nil {
			t.Errorf("ParseParam(%q) unexpected error: %v", valid, err)
			continue
		}
		if p.String() != valid || p.IsZero() {
			t.Errorf("ParseParam(%q) = (%q, isZero=%v)", valid, p.String(), p.IsZero())
		}
	}

	for _, invalid := range []string{"", "1abc", "a-b", "a/b", "{id}", "$"} {
		if _, err := ParseParam(invalid); err == nil {
			t.Errorf("ParseParam(%q) succeeded, want error", invalid)
		}
	}

	if !(Param{}).IsZero() {
		t.Error("zero Param.IsZero() = false, want true")
	}
}

func TestPathParams(t *testing.T) {
	tests := []struct {
		path Pattern
		want []Param
	}{
		{path: MustPath("/"), want: nil},
		{path: MustPath("/texts"), want: nil},
		{path: MustTemplate("/texts/{textID}"), want: []Param{MustParam("textID")}},
		{path: MustTemplate("/texts/{textID}/file"), want: []Param{MustParam("textID")}},
		{path: MustTemplate("/a/{first}/b/{second}"), want: []Param{MustParam("first"), MustParam("second")}},
	}

	for _, tc := range tests {
		got := tc.path.Params()
		if !slices.Equal(got, tc.want) {
			t.Errorf("Path(%q).Params() = %#v, want %#v", tc.path, got, tc.want)
		}
	}
}

func TestJoinAndJoinParam(t *testing.T) {
	textID := MustParam("textID")
	subID := MustParam("subID")

	if got := MustPath("/texts").MustJoinParam(textID); got.raw != "/texts/{textID}" {
		t.Errorf("got %q, want %q", got, "/texts/{textID}")
	}
	if got := MustPath("/texts").MustJoinParam(textID).MustJoin("file"); got.raw != "/texts/{textID}/file" {
		t.Errorf("got %q, want %q", got, "/texts/{textID}/file")
	}
	if got := MustPath("/").MustJoinParam(textID).MustJoinParam(subID); got.raw != "/{textID}/{subID}" {
		t.Errorf("got %q, want %q", got, "/{textID}/{subID}")
	}

	// Error cases
	if _, err := (Path{}).Join("a"); err == nil {
		t.Error("zero Path.Join succeeded, want error")
	}
	if _, err := (Path{}).JoinParam(textID); err == nil {
		t.Error("zero Path.JoinParam succeeded, want error")
	}
	if _, err := MustPath("/texts").JoinParam(Param{}); err == nil {
		t.Error("Path.JoinParam(zero) succeeded, want error")
	}
	if _, err := (Template{}).Join("a"); err == nil {
		t.Error("zero Template.Join succeeded, want error")
	}
	if _, err := (Template{}).JoinParam(textID); err == nil {
		t.Error("zero Template.JoinParam succeeded, want error")
	}
	if _, err := MustTemplate("/texts/{textID}").JoinParam(Param{}); err == nil {
		t.Error("Template.JoinParam(zero) succeeded, want error")
	}
	if _, err := MustTemplate("/texts/{textID}").JoinParam(textID); err == nil {
		t.Error("Template.JoinParam(duplicate) succeeded, want error")
	}
}

func TestParsePathTemplateRejectsAnchor(t *testing.T) {
	for _, s := range []string{"/{$}", "/texts/{$}"} {
		if _, err := ParseTemplate(s); err == nil {
			t.Errorf("ParseTemplate(%q) succeeded, want error", s)
		}
	}
	if _, err := ParsePath("/{$}"); err == nil {
		t.Errorf(`ParsePath("/{$}") succeeded, want error`)
	}
}

func TestLiteralSegmentValidation(t *testing.T) {
	badSegments := []string{
		"",
		".",
		"..",
		"a/b",
		"a//b",
		"/a",
		"{x}",
		"a{b",
		"a}b",
		"a?b",
		"a#b",
		"a\x00b",
		"a\x7fb",
		"\xff",
	}

	basePath := MustPath("/texts")
	baseTmpl := MustTemplate("/texts/{id}")
	idParam := MustParam("id")

	mustPanic := func(t *testing.T, name string, fn func()) {
		t.Helper()
		defer func() {
			if recover() == nil {
				t.Errorf("%s did not panic", name)
			}
		}()
		fn()
	}

	for _, seg := range badSegments {
		if _, err := basePath.Join(seg); err == nil {
			t.Errorf("Path.Join(%q) succeeded, want error", seg)
		}
		if _, err := baseTmpl.Join(seg); err == nil {
			t.Errorf("Template.Join(%q) succeeded, want error", seg)
		}
		mustPanic(t, "Path.MustJoin("+seg+")", func() {
			basePath.MustJoin(seg)
		})
		mustPanic(t, "Template.MustJoin("+seg+")", func() {
			baseTmpl.MustJoin(seg)
		})

		_, err := baseTmpl.Expand(map[Param]string{idParam: seg})
		var expandErr *ExpandError
		if !errors.As(err, &expandErr) {
			t.Errorf("Expand(id=%q) error = %T (%v), want *ExpandError", seg, err, err)
			continue
		}
		if !slices.Equal(expandErr.Invalid, []Param{idParam}) {
			t.Errorf("Expand(id=%q).Invalid = %v, want [id]", seg, expandErr.Invalid)
		}
	}

	badParsePaths := []string{
		"",
		"texts",
		"/texts/",
		"/.",
		"/..",
		"/a/./b",
		"/a//b",
		"//a",
		"/{x}",
		"/a{b",
		"/a}b",
		"/a?b",
		"/a#b",
		"/a\x00b",
		"/a\x7fb",
		"/\xff",
	}
	for _, p := range badParsePaths {
		if _, err := ParsePath(p); err == nil {
			t.Errorf("ParsePath(%q) succeeded, want error", p)
		}
	}

	badParseTemplates := []string{
		"",
		"texts/{id}",
		"/texts/{id}/",
		"/./{id}",
		"/../{id}",
		"/a/./b/{id}",
		"/a//b/{id}",
		"//a/{id}",
		"/a{b/{id}",
		"/a}b/{id}",
		"/a?b/{id}",
		"/a#b/{id}",
		"/a\x00b/{id}",
		"/a\x7fb/{id}",
		"/\xff/{id}",
	}
	for _, tmpl := range badParseTemplates {
		if _, err := ParseTemplate(tmpl); err == nil {
			t.Errorf("ParseTemplate(%q) succeeded, want error", tmpl)
		}
	}

	// Valid cases.
	if got := MustPath("/").MustJoin("texts", "new").String(); got != "/texts/new" {
		t.Errorf(`MustPath("/").MustJoin("texts", "new") = %q, want "/texts/new"`, got)
	}
	if got := baseTmpl.MustJoin("edit").String(); got != "/texts/{id}/edit" {
		t.Errorf(`baseTmpl.MustJoin("edit") = %q, want "/texts/{id}/edit"`, got)
	}
	if p, err := baseTmpl.Expand(map[Param]string{idParam: "42"}); err != nil || p.String() != "/texts/42" {
		t.Errorf(`baseTmpl.Expand(42) = (%q, %v), want ("/texts/42", nil)`, p, err)
	}
}

func TestMatch(t *testing.T) {
	t.Run("Path.Match", func(t *testing.T) {
		p := MustPath("/texts")
		if params, ok := p.Match("/texts"); !ok || len(params) != 0 {
			t.Errorf(`p.Match("/texts") = (%v, %v), want (nil/empty, true)`, params, ok)
		}
		if _, ok := p.Match("/other"); ok {
			t.Errorf(`p.Match("/other") = true, want false`)
		}
		if _, ok := p.Match("/texts/123"); ok {
			t.Errorf(`p.Match("/texts/123") = true, want false`)
		}
		if _, ok := (Path{}).Match(""); ok {
			t.Errorf(`zero Path.Match("") = true, want false`)
		}
		if _, ok := (Path{}).Match("/texts"); ok {
			t.Errorf(`zero Path.Match("/texts") = true, want false`)
		}
	})

	t.Run("Template.Match", func(t *testing.T) {
		tmpl := MustTemplate("/texts/{textID}")
		textID := MustParam("textID")
		params, ok := tmpl.Match("/texts/123")
		if !ok || params[textID] != "123" || len(params) != 1 {
			t.Errorf(`tmpl.Match("/texts/123") = (%v, %v), want (map[textID:123], true)`, params, ok)
		}

		for _, bad := range []string{"/other/123", "/texts", "/texts/123/file", "texts/123", "", "/texts/"} {
			if gotParams, ok := tmpl.Match(bad); ok {
				t.Errorf("tmpl.Match(%q) = (%v, true), want false", bad, gotParams)
			}
		}

		multi := MustTemplate("/a/{x}/b/{y}")
		xParam := MustParam("x")
		yParam := MustParam("y")
		params, ok = multi.Match("/a/hello/b/world")
		if !ok || params[xParam] != "hello" || params[yParam] != "world" || len(params) != 2 {
			t.Errorf(`multi.Match("/a/hello/b/world") = (%v, %v), want (x:hello, y:world, true)`, params, ok)
		}
		if _, ok := multi.Match("/a/hello/c/world"); ok {
			t.Errorf(`multi.Match("/a/hello/c/world") = true, want false`)
		}

		if _, ok := (Template{}).Match("/texts/123"); ok {
			t.Errorf(`zero Template.Match("/texts/123") = true, want false`)
		}
	})
}

func TestExpandErrorAndPathHelpers(t *testing.T) {
	a := MustParam("a")
	tmpl := MustTemplate("/x/{a}/y/{b}")

	// ExpandError with both Missing and Invalid
	_, err := tmpl.Expand(map[Param]string{a: "bad/seg"})
	var expandErr *ExpandError
	if !errors.As(err, &expandErr) {
		t.Fatalf("Expand error = %v, want *ExpandError", err)
	}
	msg := expandErr.Error()
	if !strings.Contains(msg, "missing [b]") || !strings.Contains(msg, "invalid [a]") {
		t.Errorf("ExpandError.Error() = %q, want both missing [b] and invalid [a]", msg)
	}

	// Path helpers: Expand, URL, Fragment, MarshalText, empty Join
	p := MustPath("/docs/intro")
	if expanded, err := p.Expand(nil); err != nil || expanded != p {
		t.Errorf("Path.Expand() = (%q, %v), want (%q, nil)", expanded, err, p)
	}
	if u := p.URL(); u.Path != "/docs/intro" {
		t.Errorf("Path.URL() = %#v", u)
	}
	if got := p.Fragment(""); got != "/docs/intro" {
		t.Errorf("Path.Fragment(\"\") = %q", got)
	}
	if got := p.Fragment("sec-1"); got != "/docs/intro#sec-1" {
		t.Errorf("Path.Fragment(\"sec-1\") = %q", got)
	}
	if text, err := p.MarshalText(); err != nil || string(text) != "/docs/intro" {
		t.Errorf("Path.MarshalText() = (%q, %v)", text, err)
	}
	if same, err := p.Join(); err != nil || same != p {
		t.Errorf("Path.Join() = (%q, %v)", same, err)
	}
	if same, err := tmpl.Join(); err != nil || same != tmpl {
		t.Errorf("Template.Join() = (%q, %v)", same, err)
	}

	// Funky wildcards: Unicode letter param accepted; multi-segment & malformed rejected
	if _, err := ParseTemplate("/ort/{straße}"); err != nil {
		t.Errorf("ParseTemplate unicode param failed: %v", err)
	}
	for _, bad := range []string{"/files/{path...}", "/x/{}", "/x/{a{b}}", "/x/{a", "/x/a}"} {
		if _, err := ParseTemplate(bad); err == nil {
			t.Errorf("ParseTemplate(%q) succeeded, want error", bad)
		}
	}
}
