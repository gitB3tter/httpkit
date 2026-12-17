package routepath_test

import (
	"fmt"

	"github.com/gitB3tter/httpkit/routepath"
)

func ExampleTemplate_Expand() {
	textID := routepath.MustParam("id")
	tmpl := routepath.MustPath("/texts").MustJoinParam(textID)

	concrete, err := tmpl.Expand(map[routepath.Param]string{textID: "42"})
	if err != nil {
		panic(err)
	}
	fmt.Println(concrete)
	// Output:
	// /texts/42
}

func ExampleTemplate_Match() {
	textID := routepath.MustParam("id")
	tmpl := routepath.MustTemplate("/texts/{id}")

	if params, ok := tmpl.Match("/texts/42"); ok {
		fmt.Println(params[textID])
	}
	// Output:
	// 42
}
