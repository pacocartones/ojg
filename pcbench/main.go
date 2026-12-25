// Command pcbench times the tokenizers on arrays of numbers only.
package main

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"testing"

	"github.com/ohler55/ojg/oj"
	"github.com/ohler55/ojg/sen"
)

func main() {
	r := rand.New(rand.NewSource(1))
	for _, p := range []int{0, 1, 2, 6, 12, 16, 17, 19, 25, 40} {
		v := make([]string, 2000)
		for i := range v {
			f := r.Float64() * 100
			switch {
			case p > 16 && p < 20: // small, so that the digits fit in 63 bits
				f = r.Float64() / 10
			}
			v[i] = strconv.FormatFloat(f, 'f', p, 64)
		}
		doc := []byte("[" + strings.Join(v, ",") + "]")
		for name, f := range map[string]func([]byte, oj.TokenHandler) error{"oj": oj.Tokenize, "sen": sen.Tokenize} {
			res := testing.Benchmark(func(b *testing.B) {
				h := oj.ZeroHandler{}
				for i := 0; i < b.N; i++ {
					if err := f(doc, &h); err != nil {
						b.Fatal(err)
					}
				}
			})
			fmt.Printf("%s %d %d\n", name, p, res.NsPerOp())
		}
	}
}
