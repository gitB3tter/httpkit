package mediatype_test

import (
	"fmt"

	"github.com/gitB3tter/httpkit/mediatype"
)

func ExampleTypes_Negotiate() {
	supported := mediatype.Types{
		mediatype.HTML,
		mediatype.JSON,
		mediatype.Markdown,
	}

	accepted := mediatype.ParseAccept([]string{"text/html;q=0.5, application/json;q=0.9"})
	chosen, ok := supported.Negotiate(accepted)
	fmt.Println(ok, chosen)
	// Output:
	// true application/json
}

func ExampleTypes_Supports() {
	supported := mediatype.Types{mediatype.JSON}

	ct, err := mediatype.Parse("application/json; charset=utf-8")
	if err != nil {
		panic(err)
	}
	fmt.Println(supported.Supports(ct))
	fmt.Println(supported.Supports(mediatype.HTML))
	// Output:
	// true
	// false
}

func ExampleParseAccept_rfc9110() {
	// RFC 9110 §12.5.1 specificity and quality-value precedence example.
	accepted := mediatype.ParseAccept([]string{
		"text/*;q=0.3, text/plain;q=0.7, text/plain;format=flowed, text/plain;format=fixed;q=0.4, */*;q=0.5",
	})

	// image/jpeg matches */*;q=0.5, which beats text/html matching text/*;q=0.3.
	chosen, ok := mediatype.Types{mediatype.HTML, mediatype.JPEG}.Negotiate(accepted)
	fmt.Println(ok, chosen)
	// Output:
	// true image/jpeg
}
