package weblinking

import (
	"encoding/json"
	"net/url"
	"slices"
	"strings"

	"github.com/gitB3tter/httpkit/internal/syntax"
	"github.com/gitB3tter/httpkit/mediatype"

	"golang.org/x/text/language"
)

// Rel is an IANA-registered RFC 8288 link relation type or extension relation.
//
// Rel values are serialized as-is: they are neither validated against the
// RFC 8288 §3.3 relation-type syntax (registered token or absolute URI) nor
// escaped, so custom values must already be valid.
type Rel string

// Common IANA-registered link relation types.
const (
	About          Rel = "about"
	Alternate      Rel = "alternate"
	Author         Rel = "author"
	Canonical      Rel = "canonical"
	Collection     Rel = "collection"
	Copyright      Rel = "copyright"
	CreateForm     Rel = "create-form"
	Current        Rel = "current"
	Deprecation    Rel = "deprecation"
	DescribedBy    Rel = "describedby"
	Describes      Rel = "describes"
	Edit           Rel = "edit"
	EditForm       Rel = "edit-form"
	EditMedia      Rel = "edit-media"
	Enclosure      Rel = "enclosure"
	First          Rel = "first"
	Help           Rel = "help"
	Icon           Rel = "icon"
	Item           Rel = "item"
	Last           Rel = "last"
	LatestVersion  Rel = "latest-version"
	License        Rel = "license"
	Linkset        Rel = "linkset"
	Next           Rel = "next"
	Preconnect     Rel = "preconnect"
	Preload        Rel = "preload"
	Prev           Rel = "prev"
	Previous       Rel = "previous"
	PrivacyPolicy  Rel = "privacy-policy"
	Profile        Rel = "profile"
	Related        Rel = "related"
	Search         Rel = "search"
	Self           Rel = "self"
	ServiceDesc    Rel = "service-desc"
	ServiceDoc     Rel = "service-doc"
	ServiceMeta    Rel = "service-meta"
	Start          Rel = "start"
	Status         Rel = "status"
	Stylesheet     Rel = "stylesheet"
	Sunset         Rel = "sunset"
	Tag            Rel = "tag"
	TermsOfService Rel = "terms-of-service"
	Up             Rel = "up"
	VersionHistory Rel = "version-history"
	Via            Rel = "via"
)

// DefaultMaxHeaderBytes is a conservative budget (2 KiB) for a serialized Link
// header value, leaving headroom inside typical 4 KiB reverse-proxy response
// header buffers (e.g. nginx proxy_buffer_size) and HTTP/2's 4 KiB HPACK table.
const DefaultMaxHeaderBytes = 2 << 10

// Link represents an RFC 8288 web link for Link headers and RFC 9264 linksets.
type Link struct {
	rel       Rel
	target    url.URL
	context   *url.URL
	mediaType mediatype.Type
	language  language.Tag
	title     string
	titleLang language.Tag
}

// New creates a [Link] with the given relation and target URL.
//
// Target and context URLs are serialized via [url.URL.String], which escapes
// Path and Fragment but emits RawQuery verbatim. Callers setting RawQuery
// directly must supply a properly encoded query (as [url.Values.Encode] does,
// see [Link.WithQuery] and [Link.WithQueryVal]).
func New(rel Rel, target url.URL) Link {
	return Link{
		rel:    rel,
		target: target,
	}
}

// Ancestors chains an ordered slice of ancestor links (root -> ... -> parent)
// by setting each non-final link's Context (RFC 8288 anchor) to the next
// link's target. The final link keeps Context == nil (current resource).
func Ancestors(links ...Link) Links {
	out := slices.Clone(links)
	for i := 0; i < len(out)-1; i++ {
		u := out[i+1].target
		out[i].context = &u
	}
	return out
}

// Rel returns the link's relation type.
func (l Link) Rel() Rel {
	return l.rel
}

// Target returns the link's target URI reference as a string.
func (l Link) Target() string {
	return l.target.String()
}

// Context returns the link's RFC 8288 anchor URI, or nil if unset.
func (l Link) Context() *url.URL {
	return l.context
}

// Type returns the link's target media type, or the zero [mediatype.Type] if unset.
func (l Link) Type() mediatype.Type {
	return l.mediaType
}

// Language returns the link's target language tag (hreflang), or [language.Und] if unset.
func (l Link) Language() language.Tag {
	return l.language
}

// Title returns the link's title attribute, or "" if unset.
func (l Link) Title() string {
	return l.title
}

// Lang returns the link's BCP 47 language tag string, or "" if unset.
func (l Link) Lang() string {
	if l.language == language.Und {
		return ""
	}
	return l.language.String()
}

// WithContext returns a copy of l with its RFC 8288 anchor set to context.
func (l Link) WithContext(context *url.URL) Link {
	l.context = context
	return l
}

// WithType returns a copy of l with its type attribute set to typ.
func (l Link) WithType(typ mediatype.Type) Link {
	l.mediaType = typ
	return l
}

// WithLang returns a copy of l with its hreflang attribute set to lang.
func (l Link) WithLang(lang language.Tag) Link {
	l.language = lang
	return l
}

// WithTitle returns a copy of l with its title attribute set to title.
func (l Link) WithTitle(title string) Link {
	l.title = title
	return l
}

// WithTitleLang returns a copy of l with its RFC 8187 title* language tag set to lang.
func (l Link) WithTitleLang(lang language.Tag) Link {
	l.titleLang = lang
	return l
}

// WithQueryVal returns a copy of l with key=val added to the target URL's query.
func (l Link) WithQueryVal(key, val string) Link {
	u := l.target
	q := u.Query()
	q.Add(key, val)
	u.RawQuery = q.Encode()
	l.target = u
	return l
}

// WithQuery returns a copy of l with the target URL's query replaced by q.
func (l Link) WithQuery(q url.Values) Link {
	u := l.target
	u.RawQuery = q.Encode()
	l.target = u
	return l
}

// String formats l as a single RFC 8288 Link header value.
func (l Link) String() string {
	return l.stringWithSeparator("; ")
}

// IsZero reports whether l has an empty target URL.
func (l Link) IsZero() bool {
	return l.target == (url.URL{})
}

// MarshalText implements [encoding.TextMarshaler] using [Link.String]
// (e.g. so a Link field contributes to conditional.StrongETagFromValue).
func (l Link) MarshalText() ([]byte, error) {
	return []byte(l.String()), nil
}

func (l Link) stringWithSeparator(sep string) string {
	var b strings.Builder
	b.WriteByte('<')
	b.WriteString(l.target.String())
	b.WriteByte('>')
	if l.context != nil {
		if context := l.context.String(); context != "" {
			b.WriteString(sep)
			b.WriteString(`anchor="`)
			b.WriteString(context)
			b.WriteByte('"')
		}
	}
	b.WriteString(sep)
	b.WriteString(`rel="`)
	b.WriteString(string(l.rel))
	b.WriteByte('"')
	if !l.mediaType.IsZero() {
		b.WriteString(sep)
		b.WriteString(`type="`)
		b.WriteString(l.mediaType.String())
		b.WriteByte('"')
	}
	if l.language != language.Und {
		b.WriteString(sep)
		b.WriteString(`hreflang="`)
		b.WriteString(l.language.String())
		b.WriteByte('"')
	}
	if l.title != "" {
		b.WriteString(sep)
		if syntax.IsASCII(l.title) && l.titleLang == language.Und {
			b.WriteString(`title="`)
			b.WriteString(syntax.QuoteEscape(l.title))
			b.WriteByte('"')
		} else {
			b.WriteString(`title*=UTF-8'`)
			if l.titleLang != language.Und {
				b.WriteString(l.titleLang.String())
			}
			b.WriteByte('\'')
			b.WriteString(syntax.PercentEncode(l.title))
		}
	}

	return b.String()
}

func (l Link) linkTargetObject() (t linkTargetObject) {
	t.Target = l.target
	t.Type = l.mediaType

	if l.language != language.Und {
		t.Language = append(t.Language, l.language.String())
	}
	if l.titleLang != language.Und {
		t.TitleExtended = append(t.TitleExtended, titleExtended{
			Value:    l.title,
			Language: l.titleLang.String(),
		})
	} else {
		t.Title = l.title
	}

	return
}

type titleExtended struct {
	Value    string `json:"value"`
	Language string `json:"language"`
}

type linkTargetObject struct {
	Target        url.URL         `json:"-"`
	Type          mediatype.Type  `json:"type,omitzero"`
	Language      []string        `json:"hreflang,omitempty"`
	Title         string          `json:"title,omitempty"`
	TitleExtended []titleExtended `json:"title*,omitempty"`
}

// Links is a slice of [Link] values that can be serialized as an RFC 8288 Link
// header, an RFC 9264 application/linkset document, or application/linkset+json.
type Links []Link

// Filter returns a new slice containing only links whose relation is in rels.
func (links Links) Filter(rels ...Rel) Links {
	out := make(Links, 0, len(links))
	for _, link := range links {
		if slices.Contains(rels, link.rel) {
			out = append(out, link)
		}
	}
	return out
}

// First returns the first link with relation rel, or the zero [Link] and false.
func (links Links) First(rel Rel) (Link, bool) {
	for _, l := range links {
		if l.rel == rel {
			return l, true
		}
	}
	return Link{}, false
}

// Exclude returns a new slice containing all links whose relation is not in rels.
func (links Links) Exclude(rels ...Rel) Links {
	out := make(Links, 0, len(links))
	for _, link := range links {
		if !slices.Contains(rels, link.rel) {
			out = append(out, link)
		}
	}
	return out
}

// String formats links as a single comma-separated RFC 8288 Link header value.
func (links Links) String() string {
	var b strings.Builder
	for i, link := range links {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(link.String())
	}
	return b.String()
}

// HeaderValues formats each link as an individual Link header field value,
// suitable for emitting multiple Link header lines.
func (links Links) HeaderValues() []string {
	if len(links) == 0 {
		return nil
	}
	vals := make([]string, len(links))
	for i, link := range links {
		vals[i] = link.String()
	}
	return vals
}

// StringUpTo formats links in slice order as a comma-separated Link header value
// without exceeding maxBytes, stopping at the first link that would overflow.
// Place higher-priority links first. The second return value reports whether any
// links were omitted.
func (links Links) StringUpTo(maxBytes int) (header string, truncated bool) {
	if len(links) == 0 {
		return "", false
	}
	if maxBytes <= 0 {
		return "", true
	}
	var b strings.Builder
	b.Grow(min(maxBytes, len(links)*64))
	for i, link := range links {
		s := link.String()
		sepLen := 0
		if i > 0 {
			sepLen = 2 // ", "
		}
		if b.Len()+sepLen+len(s) > maxBytes {
			return b.String(), true
		}
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(s)
	}
	return b.String(), false
}

// StringUpToWithFallback formats links in slice order without exceeding maxBytes.
// If all links fit, fallback is omitted and truncated is false. Otherwise, as many
// leading links as fit alongside fallback (e.g. a rel="linkset" link) are included
// within maxBytes and truncated is true.
func (links Links) StringUpToWithFallback(maxBytes int, fallback Link) (header string, truncated bool) {
	full, truncated := links.StringUpTo(maxBytes)
	if !truncated || fallback.IsZero() {
		return full, truncated
	}
	fb := fallback.String()
	if len(fb) > maxBytes {
		return "", true
	}
	budget := maxBytes - 2 - len(fb)
	if budget <= 0 {
		return fb, true
	}
	prefix, _ := links.StringUpTo(budget)
	if prefix == "" {
		return fb, true
	}
	return prefix + ", " + fb, true
}

// MarshalJSON implements [json.Marshaler] for RFC 9264 application/linkset+json.
func (links Links) MarshalJSON() ([]byte, error) {
	return json.Marshal(links.linksetObject())
}

// Linkset formats links as an RFC 9264 application/linkset document.
func (links Links) Linkset() string {
	var b strings.Builder
	for i, link := range links {
		if i > 0 {
			b.WriteString(",\n")
		}
		b.WriteString(link.stringWithSeparator(";\n"))
	}
	return b.String()
}

func (links Links) linksetObject() linksetObject {

	//link.Context.String()
	type contextKey string

	contextObjects := make(map[contextKey]*linkContextObject, len(links))
	for _, link := range links {
		var ctxtKey contextKey
		if link.context != nil {
			ctxtKey = contextKey(link.context.String())
		}

		ctxObj := contextObjects[ctxtKey]
		if ctxObj == nil {
			ctxObj = &linkContextObject{
				Context: link.context,
				Rels:    make(map[Rel][]linkTargetObject),
			}
			contextObjects[ctxtKey] = ctxObj
		}

		ctxObj.Rels[link.rel] = appendOrMerge(ctxObj.Rels[link.rel], link)
	}

	contexts := make([]contextKey, 0, len(contextObjects))
	for key := range contextObjects {
		contexts = append(contexts, key)
	}
	slices.Sort(contexts)

	linkset := make([]linkContextObject, 0, len(contexts))
	for _, context := range contexts {
		linkset = append(linkset, *contextObjects[context])
	}

	return linksetObject{
		Linkset: linkset,
	}

}

type linksetObject struct {
	Linkset []linkContextObject `json:"linkset"`
}

type linkContextObject struct {
	Context *url.URL
	Rels    map[Rel][]linkTargetObject
}

// appendOrMerge folds l into the first compatible target object (RFC 9264
// §4.2.4: target attributes describe the target), or appends a new one.
func appendOrMerge(targets []linkTargetObject, l Link) []linkTargetObject {
	obj := l.linkTargetObject()
	for i := range targets {
		if targets[i].mergeable(obj) {
			targets[i].merge(obj)
			return targets
		}
	}
	return append(targets, obj)
}

// mergeable reports whether o describes the same target (href, type) as t
// without conflicting titles, so its attributes can be folded into t.
func (t *linkTargetObject) mergeable(o linkTargetObject) bool {
	if t.Target.String() != o.Target.String() || t.Type != o.Type {
		return false
	}
	if t.Title != "" && o.Title != "" && t.Title != o.Title {
		return false
	}
	for _, a := range o.TitleExtended {
		for _, b := range t.TitleExtended {
			if a.Language == b.Language && a.Value != b.Value {
				return false
			}
		}
	}
	return true
}

// merge folds o's attributes into t (union, de-duplicated, order-preserving).
func (t *linkTargetObject) merge(o linkTargetObject) {
	if t.Title == "" {
		t.Title = o.Title
	}
	for _, lang := range o.Language {
		if !slices.Contains(t.Language, lang) {
			t.Language = append(t.Language, lang)
		}
	}
	for _, te := range o.TitleExtended {
		if !slices.Contains(t.TitleExtended, te) {
			t.TitleExtended = append(t.TitleExtended, te)
		}
	}
}

func (c linkContextObject) MarshalJSON() ([]byte, error) {
	out := make(map[string]any, len(c.Rels)+1)
	if c.Context != nil {
		if anchor := c.Context.String(); anchor != "" {
			out["anchor"] = anchor
		}
	}
	for rel, targets := range c.Rels {
		out[string(rel)] = targets
	}
	return json.Marshal(out)
}

func (l linkTargetObject) MarshalJSON() ([]byte, error) {
	type Alias linkTargetObject
	return json.Marshal(struct {
		Href string `json:"href"`
		Alias
	}{
		Href:  l.Target.String(),
		Alias: Alias(l),
	})
}
