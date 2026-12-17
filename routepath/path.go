package routepath

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// Root is the canonical root path "/".
var Root = MustPath("/")

// MustPath parses s via [ParsePath] and panics on error.
func MustPath(s string) Path {
	path, err := ParsePath(s)
	if err != nil {
		panic(err)
	}
	return path
}

// ParsePath validates a concrete '/'-rooted path containing no wildcards,
// consecutive slashes, or dot-segments.
func ParsePath(s string) (Path, error) {
	if s == "" || s[0] != '/' {
		return Path{}, fmt.Errorf("routepath: parse path %q: must start with '/'", s)
	}
	if s == "/" {
		return Path{raw: "/"}, nil
	}

	for seg := range strings.SplitSeq(s[1:], "/") {
		if err := validateLiteralSegment(seg); err != nil {
			return Path{}, fmt.Errorf("routepath: parse path %q: %w", s, err)
		}
	}
	return Path{raw: s}, nil
}

// Path is an unescaped RFC 3986 path-absolute (like url.URL.Path, with the extra
// invariants that it starts with a single '/' and contains neither consecutive '/'
// nor dot-segments).
type Path struct {
	raw string
}

// Join appends one or more validated literal path segments to p.
func (p Path) Join(elem ...string) (Path, error) {
	if p.IsZero() {
		return Path{}, errors.New("routepath: join: zero Path")
	}
	if len(elem) == 0 {
		return p, nil
	}
	raw, err := join(p.raw, elem...)
	if err != nil {
		return Path{}, err
	}
	return Path{raw: raw}, nil
}

// MustJoin calls [Path.Join] and panics on error.
func (p Path) MustJoin(elem ...string) Path {
	joined, err := p.Join(elem...)
	if err != nil {
		panic(err)
	}
	return joined
}

// String returns the canonical '/'-rooted path string.
func (p Path) String() string {
	return p.raw
}

// Params returns nil because a concrete [Path] has no parameters.
func (p Path) Params() []Param {
	return nil
}

// IsZero reports whether p is the zero (invalid) [Path].
func (p Path) IsZero() bool {
	return p == Path{}
}

// Expand returns p unchanged because a concrete [Path] has no parameters.
func (p Path) Expand(_ map[Param]string) (Path, error) {
	return p, nil
}

// Match reports whether path equals p.
func (p Path) Match(path string) (map[Param]string, bool) {
	if p.IsZero() {
		return nil, false
	}
	return nil, path == p.raw
}

// JoinParam appends a {param} wildcard segment to p, returning a [Template].
func (p Path) JoinParam(param Param) (Template, error) {
	if p.IsZero() {
		return Template{}, errors.New("routepath: join param: zero Path")
	}
	if param.IsZero() {
		return Template{}, errors.New("routepath: join param: zero Param")
	}
	if p.raw == "/" {
		return Template{raw: p.raw + "{" + param.raw + "}"}, nil
	}
	return Template{raw: p.raw + "/{" + param.raw + "}"}, nil
}

// MustJoinParam calls [Path.JoinParam] and panics on error.
func (p Path) MustJoinParam(param Param) Template {
	tmpl, err := p.JoinParam(param)
	if err != nil {
		panic(err)
	}
	return tmpl
}

// URL returns a relative [url.URL] with Path set to p.
func (p Path) URL() url.URL {
	return url.URL{Path: p.raw}
}

// Fragment returns p with "#"+id appended, or p unchanged if id is empty.
func (p Path) Fragment(id string) string {
	if id == "" {
		return p.raw
	}
	return p.raw + "#" + id
}

// MarshalText implements [encoding.TextMarshaler].
func (p Path) MarshalText() ([]byte, error) {
	return []byte(p.raw), nil
}

func (Path) pattern() {}
