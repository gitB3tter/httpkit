package routepath

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// MustTemplate parses s via [ParseTemplate] and panics on error.
func MustTemplate(s string) Template {
	pt, err := ParseTemplate(s)
	if err != nil {
		panic(err)
	}
	return pt
}

// ParseTemplate validates a Go http.ServeMux-style route pattern containing
// at least one single-segment wildcard ({name}).
func ParseTemplate(s string) (Template, error) {
	if s == "" || s[0] != '/' {
		return Template{}, fmt.Errorf("routepath: parse template %q: must start with '/'", s)
	}
	if s == "/" {
		return Template{}, fmt.Errorf("routepath: parse template %q: has no wildcards (use ParsePath)", s)
	}

	var seen []Param
	for segment := range strings.SplitSeq(s[1:], "/") {
		if !strings.ContainsAny(segment, "{}") {
			if err := validateLiteralSegment(segment); err != nil {
				return Template{}, fmt.Errorf("routepath: parse template %q: %w", s, err)
			}
			continue
		}

		name, err := parseWildcardSegment(segment)
		if err != nil {
			return Template{}, fmt.Errorf("routepath: parse template %q: %w", s, err)
		}

		if slices.Contains(seen, name) {
			return Template{}, fmt.Errorf("routepath: parse template %q: duplicate param %q", s, name)
		}
		seen = append(seen, name)
	}

	if len(seen) == 0 {
		return Template{}, fmt.Errorf("routepath: parse template %q: has no wildcards (use ParsePath)", s)
	}
	return Template{raw: s}, nil
}

// Template is a validated '/'-rooted route pattern containing at least one
// single-segment wildcard ({name}). It is comparable. The zero value is invalid.
type Template struct {
	raw string
}

// String returns the canonical '/'-rooted template string.
func (pt Template) String() string {
	return pt.raw
}

// Params returns the ordered, unique [Param] names present in pt.
func (pt Template) Params() []Param {
	var params []Param
	for seg := range strings.SplitSeq(pt.raw, "/") {
		if len(seg) > 2 && seg[0] == '{' && seg[len(seg)-1] == '}' {
			name := seg[1 : len(seg)-1]
			param := Param{raw: name}
			if name != "" && !slices.Contains(params, param) {
				params = append(params, param)
			}
		}
	}
	return params
}

// IsZero reports whether pt is the zero (invalid) [Template].
func (pt Template) IsZero() bool {
	return pt == Template{}
}

// Expand substitutes each {name} path segment from params.
// Any non-nil error has concrete type *[ExpandError].
func (pt Template) Expand(params map[Param]string) (Path, error) {
	var b strings.Builder
	b.Grow(len(pt.raw))
	var missing, invalid []Param
	first := true
	for seg := range strings.SplitSeq(pt.raw, "/") {
		if len(seg) > 2 && seg[0] == '{' && seg[len(seg)-1] == '}' {
			name := Param{raw: seg[1 : len(seg)-1]}
			val, ok := params[name]
			if !ok {
				if !slices.Contains(missing, name) {
					missing = append(missing, name)
				}
			} else if validateLiteralSegment(val) != nil {
				if !slices.Contains(invalid, name) {
					invalid = append(invalid, name)
				}
			} else {
				seg = val
			}
		}
		if len(missing) == 0 && len(invalid) == 0 {
			if !first {
				b.WriteByte('/')
			}
			first = false
			b.WriteString(seg)
		}
	}
	if len(missing) > 0 || len(invalid) > 0 {
		return Path{}, &ExpandError{
			Path:    pt,
			Missing: missing,
			Invalid: invalid,
		}
	}
	return ParsePath(b.String())
}

// Match parses str as a [Path] and matches it against pt, returning the
// extracted parameter values on success.
func (pt Template) Match(str string) (params map[Param]string, ok bool) {
	if pt.IsZero() {
		return nil, false
	}
	path, err := ParsePath(str)
	if err != nil {
		return
	}
	segPT := strings.Split(pt.raw, "/")
	segPath := strings.Split(path.raw, "/")
	if len(segPath) != len(segPT) {
		return
	}
	params = make(map[Param]string, len(segPT))
	for i := 0; i < len(segPT); i++ {
		if len(segPT[i]) > 2 && segPT[i][0] == '{' && segPT[i][len(segPT[i])-1] == '}' {
			params[Param{raw: segPT[i][1 : len(segPT[i])-1]}] = segPath[i]
		} else if segPT[i] != segPath[i] {
			return nil, false
		}
	}
	return params, true
}

// JoinParam appends a {param} wildcard segment to pt, rejecting duplicate parameter names.
func (pt Template) JoinParam(param Param) (Template, error) {
	if pt.IsZero() {
		return Template{}, errors.New("routepath: join param: zero Template")
	}
	if param.IsZero() {
		return Template{}, errors.New("routepath: join param: zero Param")
	}
	if slices.Contains(pt.Params(), param) {
		return Template{}, fmt.Errorf("routepath: join param %q: duplicate param", param)
	}
	pt.raw += "/{" + param.raw + "}"
	return pt, nil
}

// MustJoinParam calls [Template.JoinParam] and panics on error.
func (pt Template) MustJoinParam(param Param) Template {
	joined, err := pt.JoinParam(param)
	if err != nil {
		panic(err)
	}
	return joined
}

// Join appends one or more validated literal path segments to pt.
func (pt Template) Join(elem ...string) (Template, error) {
	if pt.IsZero() {
		return Template{}, errors.New("routepath: join: zero Template")
	}
	if len(elem) == 0 {
		return pt, nil
	}
	raw, err := join(pt.raw, elem...)
	if err != nil {
		return Template{}, err
	}
	return Template{raw: raw}, nil
}

// MustJoin calls [Template.Join] and panics on error.
func (pt Template) MustJoin(elem ...string) Template {
	joined, err := pt.Join(elem...)
	if err != nil {
		panic(err)
	}
	return joined
}

// MarshalText implements [encoding.TextMarshaler].
func (pt Template) MarshalText() ([]byte, error) {
	return []byte(pt.raw), nil
}

func (Template) pattern() {}
