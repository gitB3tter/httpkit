# httpkit
[![Go](https://img.shields.io/badge/Go-1.24+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Go Reference](https://pkg.go.dev/badge/github.com/gitB3tter/httpkit.svg)](https://pkg.go.dev/github.com/gitB3tter/httpkit)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

Composable HTTP semantics helpers for Go.

> **v0.1 — Early Release:** Usable today; breaking changes possible before `v1.0`; serializers assume valid caller inputs.

## Packages

| Package | Scope | Summary |
|---|---|---|
| [`mediatype`](mediatype) | RFC 9110 §8.3.1, §12.5.1 | Media types, comparable and with canonical parameters; `Accept` header parsing; Content negotiation |
| [`weblinking`](weblinking) | RFC 8288, RFC 8187, RFC 9264 | Typed `Link` values; `Link` header, `application/linkset` and `application/linkset+json` serialization; alternate/ancestor helpers |
| [`conditional`](conditional) | RFC 9110 §8.8.3, §13.1 | Strong and weak `ETag` types, strong (`If-Match`) and weak (`If-None-Match`) comparison |
| [`prefer`](prefer) | RFC 7240 | `Prefer` header parsing (currently limited to `return=minimal`, `return=representation`, `handling=lenient`, `handling=strict`). |
| [`routepath`](routepath) | `net/http.ServeMux` | Sealed `Pattern` interface separating concrete `Path` values from parameterized `Template`s (`{name}` (single-value) wildcards), with validation, expansion, and matching. |

## Design

- **Standalone library:** Plain Go value types and functions designed to work with `net/http`.
- **RFC-alignment:** Parsing and formatting follows the relevant RFC ABNF rules.
- **Caller-supplied inputs:** Parsers validate untrusted HTTP headers, while serializers currently assume well-formed caller inputs (for example, valid custom `weblinking.Rel` values, properly encoded `url.URL.RawQuery`, and valid opaque tags for `conditional.StrongETagLiteral`). See each package's GoDoc for exact invariants; stricter validation may be added before `v1.0`.
- **Minimal dependencies:** `weblinking` depends only on `golang.org/x/text/language`; otherwise pure Go standard library.
- **Go 1.24+:** Targets Go 1.24 as the minimum supported version.

## Install

Requires Go 1.24 or later:

```bash
go get github.com/gitB3tter/httpkit
```

Import only the packages you need (e.g., `github.com/gitB3tter/httpkit/mediatype`).

## Examples

<details>
<summary>
<strong>Collection handler</strong> — content negotiation (<code>HTML</code> / <code>linkset+json</code> / <code>linkset</code>), <code>Link</code> header, weak <code>ETag</code> (<code>mediatype</code>, <code>weblinking</code>, <code>routepath</code>, <code>conditional</code>)
</summary>

```go
package main

import (
	"bytes"
	"encoding/json"
	"html/template"
	"net/http"

	"github.com/gitB3tter/httpkit/conditional"
	"github.com/gitB3tter/httpkit/mediatype"
	"github.com/gitB3tter/httpkit/routepath"
	"github.com/gitB3tter/httpkit/weblinking"
	"golang.org/x/text/language"
)

var (
	collectionPath = routepath.MustPath("/texts")
	textID         = routepath.MustParam("id")
	itemTmpl       = collectionPath.MustJoinParam(textID) // "/texts/{id}"

	supportedTypes = mediatype.Types{
		mediatype.HTML,
		mediatype.LinksetJSON,
		mediatype.Linkset,
	}

	collectionHTML = template.Must(template.New("collection").Parse(`<!doctype html>
<html>
<head>
{{- range .HeadLinks}}
  <link rel="{{.Rel}}" href="{{.Target}}"{{with .Type.String}} type="{{.}}"{{end}}{{with .Title}} title="{{.}}"{{end}}>
{{- end}}
</head>
<body>
  <ul>
  {{- range .Items}}
    <li><a href="{{.Target}}">{{.Title}}</a></li>
  {{- end}}
  </ul>
</body>
</html>`))
)

func handleCollection(w http.ResponseWriter, r *http.Request) {
	accepted := mediatype.ParseAccept(r.Header.Values("Accept"))
	chosen, ok := supportedTypes.Negotiate(accepted)
	if !ok {
		http.Error(w, "Not Acceptable", http.StatusNotAcceptable)
		return
	}

	// Build resource links: self, alternates, and expanded item links.
	links := weblinking.Links{
		weblinking.New(weblinking.Self, collectionPath.URL()).WithTitle("Texts"),
	}
	links = append(links, weblinking.Alternates(collectionPath.URL(), language.English, chosen, nil, supportedTypes...)...)

	for _, doc := range []struct{ ID, Name string }{{"1", "Shakespeare"}, {"2", "Go Spec"}} {
		p, err := itemTmpl.Expand(map[routepath.Param]string{textID: doc.ID})
		if err != nil {
			continue
		}
		links = append(links, weblinking.New(weblinking.Item, p.URL()).WithTitle(doc.Name))
	}

	var (
		body []byte
		err  error
	)
	switch chosen {
	case mediatype.HTML:
		var buf bytes.Buffer
		err = collectionHTML.Execute(&buf, struct {
			HeadLinks weblinking.Links
			Items     weblinking.Links
		}{
			HeadLinks: links.Exclude(weblinking.Item),
			Items:     links.Filter(weblinking.Item),
		})
		body = buf.Bytes()
	case mediatype.LinksetJSON:
		body, err = json.Marshal(links)
	case mediatype.Linkset:
		body = []byte(links.Linkset())
	}
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Vary", "Accept")
	w.Header().Set("Link", links.Exclude(weblinking.Item).String())

	etag := conditional.WeakETagFromBytes(body)
	w.Header().Set("ETag", etag.String())
	if conditional.IfNoneMatch(r.Header.Values("If-None-Match"), etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}

	w.Header().Set("Content-Type", chosen.String())
	w.Write(body)
}
```
</details>

<details>
<summary>
<strong>Conditional update with Prefer</strong> — strong <code>ETag</code>, <code>If-Match</code>, <code>Prefer</code> (<code>conditional</code>, <code>prefer</code>)
</summary>

```go
package main

import (
	"errors"
	"net/http"

	"github.com/gitB3tter/httpkit/conditional"
	"github.com/gitB3tter/httpkit/prefer"
)

type Document struct {
	ID   string
	Name string
}

func handlePatch(w http.ResponseWriter, r *http.Request, current Document) {
	etag, err := conditional.StrongETagFromValue(current)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	if err := conditional.IfMatch(r.Header.Values("If-Match"), etag); err != nil {
		switch {
		case errors.Is(err, conditional.ErrPreconditionRequired):
			w.WriteHeader(http.StatusPreconditionRequired)
		case errors.Is(err, conditional.ErrPreconditionFailed):
			w.WriteHeader(http.StatusPreconditionFailed)
		}
		return
	}

	prefs := prefer.Parse(r.Header.Values("Prefer"))
	lenient := prefs.Has(prefer.HandlingLenient)
	_ = lenient // ignore unknown fields when lenient, reject otherwise

	// ... apply update ...

	if prefs.Has(prefer.ReturnMinimal) {
		w.Header().Set("Vary", "Prefer")
		w.Header().Set("Preference-Applied", string(prefer.ReturnMinimal))
		w.WriteHeader(http.StatusNoContent)
		return
	}
	// return updated representation
}
```
</details>

<details>
<summary>
<strong>Route paths &amp; templates</strong> — <code>net/http.ServeMux</code> registration, expansion, matching (<code>routepath</code>)
</summary>

```go
package main

import (
	"fmt"
	"net/http"

	"github.com/gitB3tter/httpkit/routepath"
)

func routeExample(mux *http.ServeMux) {
	textID := routepath.MustParam("id")
	tmpl := routepath.MustPath("/texts").MustJoinParam(textID) // "/texts/{id}"

	// Compatible with net/http.ServeMux {name} wildcards
	mux.HandleFunc("GET "+tmpl.String(), func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue(textID.String())
		fmt.Fprintln(w, id)
	})

	// Expand into a concrete Path (type-checked: templates cannot leak into URLs)
	concrete, err := tmpl.Expand(map[routepath.Param]string{textID: "42"})
	if err != nil {
		panic(err)
	}
	fmt.Println(concrete) // "/texts/42"

	// Match a path outside ServeMux (e.g. validating URI-reference query params)
	if params, ok := tmpl.Match("/texts/42"); ok {
		fmt.Println(params[textID]) // "42"
	}
}
```
</details>

## License

[MIT](LICENSE)
