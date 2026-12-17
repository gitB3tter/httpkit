// Package weblinking builds and serializes RFC 8288 Link headers (with RFC 8187
// title* encoding) and RFC 9264 linksets (application/linkset and
// application/linkset+json).
package weblinking

import (
	"net/url"

	"github.com/gitB3tter/httpkit/mediatype"

	"golang.org/x/text/language"
)

// AllAlternates returns [Alternate] links for target across all langTags and types.
func AllAlternates(target url.URL, langTags []language.Tag, types ...mediatype.Type) Links {
	return AlternatesFor(New(Alternate, target), language.Und, mediatype.Type{}, langTags, types...)
}

// Alternates returns [Alternate] links for target across langTags and types,
// omitting curLang and curType.
func Alternates(target url.URL, curLang language.Tag, curType mediatype.Type, langTags []language.Tag, types ...mediatype.Type) Links {
	return AlternatesFor(New(Alternate, target), curLang, curType, langTags, types...)
}

// AlternatesFor returns [Alternate] links derived from base across langTags and
// types, omitting curLang and curType.
func AlternatesFor(base Link, curLang language.Tag, curType mediatype.Type, langTags []language.Tag, types ...mediatype.Type) Links {
	base.rel = Alternate
	var links Links
	for _, langTag := range langTags {
		if langTag != curLang {
			links = append(links, base.WithLang(langTag))
		}
	}
	for _, mediaType := range types {
		if mediaType != curType {
			links = append(links, base.WithType(mediaType))
		}
	}
	return links
}
