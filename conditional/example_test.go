package conditional_test

import (
	"errors"
	"fmt"

	"github.com/gitB3tter/httpkit/conditional"
)

func ExampleIfNoneMatch() {
	etag := conditional.WeakETagFromBytes([]byte("hello world"))

	fmt.Println(conditional.IfNoneMatch([]string{etag.String()}, etag))
	fmt.Println(conditional.IfNoneMatch([]string{`"other"`}, etag))
	// Output:
	// true
	// false
}

func ExampleIfMatch() {
	current := conditional.StrongETagLiteral("v1")

	fmt.Println(conditional.IfMatch([]string{`"v1"`}, current))
	fmt.Println(errors.Is(conditional.IfMatch(nil, current), conditional.ErrPreconditionRequired))
	fmt.Println(errors.Is(conditional.IfMatch([]string{`"v0"`}, current), conditional.ErrPreconditionFailed))
	// Output:
	// <nil>
	// true
	// true
}
