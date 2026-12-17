package weblinking_test

import (
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/gitB3tter/httpkit/mediatype"
	"github.com/gitB3tter/httpkit/weblinking"
	"golang.org/x/text/language"
)

func ExampleLinks_String() {
	links := weblinking.Links{
		weblinking.New(weblinking.Self, url.URL{Path: "/texts"}).WithTitle("Texts"),
		weblinking.New(weblinking.DescribedBy, url.URL{Path: "/docs/texts"}).WithType(mediatype.HTML),
		weblinking.New(weblinking.Alternate, url.URL{Path: "/texts"}).WithLang(language.German),
	}

	fmt.Println(links.String())
	// Output:
	// </texts>; rel="self"; title="Texts", </docs/texts>; rel="describedby"; type="text/html; charset=utf-8", </texts>; rel="alternate"; hreflang="de"
}

func ExampleLinks_MarshalJSON() {
	links := weblinking.Links{
		weblinking.New(weblinking.Item, url.URL{Path: "/texts/1"}).WithTitle("Shakespeare"),
	}

	b, err := json.Marshal(links)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(b))
	// Output:
	// {"linkset":[{"item":[{"href":"/texts/1","title":"Shakespeare"}]}]}
}

func ExampleLinks_StringUpToWithFallback() {
	links := weblinking.Links{
		weblinking.New(weblinking.Self, url.URL{Path: "/texts"}),
		weblinking.New(weblinking.Item, url.URL{Path: "/texts/1"}).WithTitle("Shakespeare"),
		weblinking.New(weblinking.Item, url.URL{Path: "/texts/2"}).WithTitle("Go Spec"),
	}
	fallback := weblinking.New(weblinking.Linkset, url.URL{Path: "/texts"}).WithType(mediatype.LinksetJSON)

	header, truncated := links.StringUpToWithFallback(90, fallback)
	fmt.Println(truncated)
	fmt.Println(header)
	// Output:
	// true
	// </texts>; rel="self", </texts>; rel="linkset"; type="application/linkset+json"
}

func ExampleLink_titleStar() {
	// RFC 8288 §3.5 / RFC 8187 title* encoding with language tag.
	link := weblinking.New(weblinking.Previous, url.URL{Path: "/TheBook/chapter2"}).
		WithTitle("letztes Kapitel").
		WithTitleLang(language.German)

	fmt.Println(link)
	// Output:
	// </TheBook/chapter2>; rel="previous"; title*=UTF-8'de'letztes%20Kapitel
}

func ExampleLinks_Linkset() {
	// RFC 9264 application/linkset format.
	links := weblinking.Links{
		weblinking.New(weblinking.Self, url.URL{Path: "/texts"}),
		weblinking.New(weblinking.Up, url.URL{Path: "/"}).WithTitle("Home"),
	}

	fmt.Println(links.Linkset())
	// Output:
	// </texts>;
	// rel="self",
	// </>;
	// rel="up";
	// title="Home"
}
