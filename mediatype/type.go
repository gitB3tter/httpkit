package mediatype

import (
	"cmp"
	"errors"
	"fmt"
	"mime"
	"slices"
	"strings"
)

// Type is a concrete RFC 9110 §8.3.1 media type without wildcards and with
// canonicalized parameters. It is comparable. The zero value is invalid.
type Type struct {
	typ     string
	subtype string
	//canonical
	params parameters
}

// Types is an ordered list of supported [Type] values.
type Types []Type

// Sorted returns a copy of types sorted lexicographically by type, subtype,
// and canonical parameters.
func (types Types) Sorted() Types {
	out := slices.Clone(types)
	slices.SortStableFunc(out, func(a, b Type) int {

		if a.typ != b.typ {
			return cmp.Compare(a.typ, b.typ)
		}

		if a.subtype != b.subtype {
			return cmp.Compare(a.subtype, b.subtype)
		}

		return cmp.Compare(a.params, b.params)
	})
	return out
}

// String formats types as a comma-separated list of media types.
func (types Types) String() string {
	entries := make([]string, 0, len(types))
	for _, mediaType := range types {
		entries = append(entries, mediaType.String())
	}
	return strings.Join(entries, ",")
}

// Common pre-parsed media types.
var (
	JSON = MustParse("application/json")

	OpenAPIJSON = MustParse("application/vnd.oai.openapi+json")

	LinksetJSON = MustParse("application/linkset+json")

	MergePatchJSON = MustParse("application/merge-patch+json")

	// rfc 9457
	ProblemJSON = MustParse("application/problem+json")

	SchemaJSON = MustParse("application/schema+json")

	// text/html (regarding charset: utf-8: see html living standard § 17.1 text/html)
	HTML = MustParse("text/html;charset=utf-8")

	Markdown = MustParse("text/markdown")

	Linkset = MustParse("application/linkset")

	MultipartForm = MustParse("multipart/form-data")

	TextEventStream = MustParse("text/event-stream")

	TextPlain = MustParse("text/plain;charset=utf-8")

	URLEncoded = MustParse("application/x-www-form-urlencoded")

	JSONPatch   = MustParse("application/json-patch+json") // RFC 6902
	OctetStream = MustParse("application/octet-stream")
	PDF         = MustParse("application/pdf")
	XML         = MustParse("application/xml")
	YAML        = MustParse("application/yaml") // RFC 9512

	CSS        = MustParse("text/css")
	CSV        = MustParse("text/csv")
	JavaScript = MustParse("text/javascript") // RFC 9239

	JPEG = MustParse("image/jpeg")
	PNG  = MustParse("image/png")
	SVG  = MustParse("image/svg+xml")
	WebP = MustParse("image/webp")
)

// Parse parses a concrete RFC 9110 §8.3.1 media type (rejecting wildcards)
// and canonicalizes its parameters.
func Parse(field string) (mediaType Type, err error) {
	mtString, params, err := mime.ParseMediaType(field)
	if err != nil {
		return Type{}, err
	}
	var ok bool
	mediaType.typ, mediaType.subtype, ok = strings.Cut(mtString, "/")
	if !ok {
		return Type{}, fmt.Errorf("no mediatype: %q is not type/subtype", field)
	}
	if mediaType.typ == "*" || mediaType.subtype == "*" {
		return Type{}, errors.New("no mediatype: contains wildcard")
	}

	mediaType.params = canonizeParams(params)

	return mediaType, nil
}

// MustParse parses field via [Parse] and panics on error.
func MustParse(field string) Type {
	mediaType, err := Parse(field)
	if err != nil {
		panic(err)
	}
	return mediaType
}

// String returns the formatted media type including canonical parameters,
// or "" if mediaType is zero.
func (mediaType Type) String() string {
	if mediaType.IsZero() {
		return ""
	}
	if mediaType.params == "" {
		return mediaType.typ + "/" + mediaType.subtype
	}
	return mediaType.typ + "/" + mediaType.subtype + "; " + string(mediaType.params)
}

// Essence returns "type/subtype" without parameters, or "" if mediaType is zero.
func (mediaType Type) Essence() string {
	if mediaType.IsZero() {
		return ""
	}
	return mediaType.typ + "/" + mediaType.subtype
}

func (mediaType Type) syntax() string {
	if idx := strings.LastIndex(mediaType.subtype, "+"); idx != -1 {
		return mediaType.subtype[idx+1:]
	} else {
		return mediaType.subtype
	}
}

// SharesSyntax reports whether mediaType and other share the same structured
// syntax suffix (e.g. "+json") or subtype when no suffix is present.
func (mediaType Type) SharesSyntax(other Type) bool {
	if mediaType.IsZero() || other.IsZero() {
		return false
	}
	return mediaType.syntax() == other.syntax()
}

// IsZero reports whether mediaType is the zero (invalid) [Type].
func (mediaType Type) IsZero() bool {
	return mediaType.typ == "" || mediaType.subtype == ""
}

// MarshalText implements [encoding.TextMarshaler].
func (mediaType Type) MarshalText() ([]byte, error) {
	if mediaType.IsZero() {
		return nil, nil
	}
	return []byte(mediaType.String()), nil
}
