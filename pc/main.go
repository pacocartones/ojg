// Command pc shows what a filter in Match does with long decimals.
package main

import (
	"fmt"

	"github.com/ohler55/ojg/jp"
	"github.com/ohler55/ojg/oj"
	"github.com/ohler55/ojg/sen"
)

func main() {
	for _, x := range []string{"0.00000000000000000000", "0.0", "0.00044885930032905006", "880.00000000000000000000000", "1.000000000000000000001e-400"} {
		doc := `[{"x":` + x + `}]`
		for _, f := range []string{"@.x == 0", "@.x != 0", "!(@.x == 0)", "@.x < 1", "@.x >= 0", "@.x > 0.1", "@.x == 880", "@.x != 880"} {
			p := jp.MustParseString("$[?(" + f + ")]")
			a, b := 0, 0
			_ = oj.MatchString(doc, func(jp.Expr, any) { a++ }, p)
			_ = sen.MatchString(doc, func(jp.Expr, any) { b++ }, p)
			v, _ := oj.ParseString(doc)
			fmt.Printf("CASE %s | %s | oj.Match %d sen.Match %d Parse+Get %d\n", x, f, a, b, len(p.Get(v)))
		}
	}
}
