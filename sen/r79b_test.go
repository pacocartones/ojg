package sen_test

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/ohler55/ojg/oj"
	"github.com/ohler55/ojg/sen"
)

func BenchmarkR79(b *testing.B) {
	line := strings.Repeat("some words in a line ", 10)
	for _, d := range []struct{ n, s string }{
		{"short", "[" + strings.Repeat(`"hello there" `, 200) + "]"},
		{"short1q", "[" + strings.Repeat(`'hello there' `, 200) + "]"},
		{"records", "[" + strings.Repeat(`{"id":12345,"name":"Ann Smith","city":"New York","ok":true,"score":12.5,"tags":["red","green"]},`, 40) + "]"},
		{"mid60", "[" + strings.Repeat(`"`+line[:60]+`" `, 100) + "]"},
		{"long", "[" + strings.Repeat(`"`+line+`" `, 40) + "]"},
		{"long1q", "[" + strings.Repeat(`'`+line+`' `, 40) + "]"},
		{"longesc", "[" + strings.Repeat(`"`+line+`\n`+line+`" `, 20) + "]"},
	} {
		src := []byte(d.s)
		b.Run(d.n, func(b *testing.B) {
			var t sen.Tokenizer
			h := oj.ZeroHandler{}
			for i := 0; i < b.N; i++ {
				if err := t.Parse(src, &h); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

type out struct {
	oj.ZeroHandler
	s []string
}

func (o *out) String(v string) { o.s = append(o.s, v) }
func (o *out) Key(v string)    { o.s = append(o.s, "key "+v) }

// What a token at the end of a read does, with no quote inside a string.
func TestR79Token(t *testing.T) {
	for _, s := range []string{`[x:]`, `["a"x:]`, `[abc'd']`, `[true"d"]`} {
		a, b := &out{}, &out{}
		e1 := sen.TokenizeString(s, a)
		e2 := sen.TokenizeLoad(iotest.OneByteReader(strings.NewReader(s)), b)
		fmt.Printf("TOK %s %s slice=%q %v reader=%q %v\n", os.Getenv("V"), s, a.s, e1, b.s, e2)
	}
}
