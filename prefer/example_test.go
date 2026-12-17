package prefer_test

import (
	"fmt"

	"github.com/gitB3tter/httpkit/prefer"
)

func ExampleParse() {
	prefs := prefer.Parse([]string{"return=minimal, handling=lenient"})

	fmt.Println(prefs.Has(prefer.ReturnMinimal))
	fmt.Println(prefs.Has(prefer.HandlingLenient))
	fmt.Println(prefs.Has(prefer.HandlingStrict))
	// Output:
	// true
	// true
	// false
}
