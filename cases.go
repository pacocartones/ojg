// Cases of review-177 for ojg-BC1. Each line is «case<TAB>result», the same lines on both sides.
package main

import (
	"fmt"
	"hash/fnv"
	"io"
	"sort"
	"strings"
	"testing/iotest"

	"github.com/ohler55/ojg/oj"
	"github.com/ohler55/ojg/sen"
)

type hand struct{ b []byte }

func (h *hand) add(s string)    { h.b = append(append(h.b, s...), ' ') }
func (h *hand) Null()           { h.add("null") }
func (h *hand) Bool(v bool)     { h.add(fmt.Sprint(v)) }
func (h *hand) Int(v int64)     { h.add(fmt.Sprint(v)) }
func (h *hand) Float(v float64) { h.add(fmt.Sprint(v)) }
func (h *hand) Number(v string) { h.add(v) }
func (h *hand) String(v string) { h.add("'" + v + "'") }
func (h *hand) Key(v string)    { h.add(v + ":") }
func (h *hand) ObjectStart()    { h.add("{") }
func (h *hand) ObjectEnd()      { h.add("}") }
func (h *hand) ArrayStart()     { h.add("[") }
func (h *hand) ArrayEnd()       { h.add("]") }

var _ oj.TokenHandler = &hand{}

func res(h *hand, err error) string {
	if err != nil {
		return "error: " + err.Error()
	}
	return string(h.b)
}

func whole(s string) string {
	h := &hand{}
	return res(h, sen.Tokenize([]byte(s), h))
}

func load(r io.Reader) string {
	h := &hand{}
	return res(h, sen.TokenizeLoad(r, h))
}

func split(s string, i int) string {
	return load(io.MultiReader(strings.NewReader(s[:i]), strings.NewReader(s[i:])))
}

func flat(v any, h *hand) {
	switch t := v.(type) {
	case nil:
		h.Null()
	case bool:
		h.Bool(t)
	case int64:
		h.Int(t)
	case float64:
		h.Float(t)
	case string:
		h.String(t)
	case []any:
		h.ArrayStart()
		for _, x := range t {
			flat(x, h)
		}
		h.ArrayEnd()
	case map[string]any:
		h.ObjectStart()
		keys := []string{}
		for k := range t {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			h.Key(k)
			flat(t[k], h)
		}
		h.ObjectEnd()
	default:
		h.add(fmt.Sprintf("%T %v", v, v))
	}
}

func par(s string) string {
	h := &hand{}
	_, err := sen.Parse([]byte(s), func(v any) { flat(v, h) })
	return res(h, err)
}

func bad(s string) bool { return strings.HasPrefix(s, "error") }

type tally struct {
	n  map[string]int
	ex map[string][]string
}

func (t *tally) add(k, s string) {
	t.n[k]++
	if len(t.ex[k]) < 6 {
		t.ex[k] = append(t.ex[k], fmt.Sprintf("%q", s))
	}
}

func sweep(name, abc string, size int) {
	t := &tally{n: map[string]int{}, ex: map[string][]string{}}
	plain, plainSplit := fnv.New64a(), fnv.New64a()
	n := 0
	buf := make([]byte, 0, size)
	var rec func()
	rec = func() {
		s := string(buf)
		w := whole(s)
		if strings.Contains(s, "/*") {
			p := par(s)
			switch {
			case !bad(w) && !bad(p) && w != p:
				t.add("both accept, other values", s)
			case !bad(w) && bad(p):
				t.add("only the tokenizer accepts", s)
			case bad(w) && !bad(p):
				if strings.Contains(w, "incomplete JSON") {
					t.add("only the parser accepts, incomplete", s)
				} else {
					t.add("only the parser accepts, other", s)
				}
			case bad(w) && bad(p) && w[strings.LastIndex(w, " at "):] != p[strings.LastIndex(p, " at "):]:
				t.add("both refuse, other position", s)
			}
			for i := 1; i < len(s); i++ {
				if c := split(s, i); c != w {
					switch {
					case bad(c) && bad(w):
						t.add("split: another error", s)
					case bad(c):
						t.add("split: refused, whole accepted", s)
					case bad(w):
						t.add("split: accepted, whole refused", s)
					default:
						t.add("split: other values", s)
					}
					break
				}
			}
		} else {
			n++
			fmt.Fprintf(plain, "%s\t%s\n", s, w)
			if !strings.Contains(s, "//") {
				for i := 1; i < len(s); i++ {
					fmt.Fprintf(plainSplit, "%s\t%d\t%s\n", s, i, split(s, i))
				}
			}
		}
		if len(buf) == size {
			return
		}
		for i := 0; i < len(abc); i++ {
			buf = append(buf, abc[i])
			rec()
			buf = buf[:len(buf)-1]
		}
	}
	rec()
	fmt.Printf("%s: texts with no block comment, whole\t%d texts, hash %x\n", name, n, plain.Sum64())
	fmt.Printf("%s: texts with neither comment, each split\thash %x\n", name, plainSplit.Sum64())
	for _, k := range []string{
		"both accept, other values", "only the tokenizer accepts", "only the parser accepts, incomplete", "only the parser accepts, other",
		"both refuse, other position",
		"split: another error", "split: refused, whole accepted", "split: accepted, whole refused", "split: other values",
	} {
		fmt.Printf("%s: %s\t%d %s\n", name, k, t.n[k], strings.Join(t.ex[k], " "))
	}
}

func main() {
	for _, s := range []string{
		"// x\r\n1", "// x\r\n1 /* y */", "/* x\r\n y */ 1", "/*\t*/1", "/* x *\t/ */1", "/* \x00 */1", "/* \xc3\xa9 \xf0\x9f\x98\x80 */1", "/* a */ /* b */ 1", "[1/**//**/2]",
		"[1 /*\n\n\n*/ #]", "[1 /* *\n */ #]", "[1 /* a\n   b */ #]", "{\"a\"/* x */:1}", "{\"a\":/* x */1}", "{a:/* x */}", "{/* x */}", "[/* x */]", "[1,/* x */2]", "[true/* x */false]", "[-/* x */1]", "[1./* x */1]", "[1e/* x */1]",
		"[\"x\"/* y */]", "['/*' 1 '*/']", "[a*/ 1]", "[/ * x */ 1]", "{a// x\n:1}", "{a // x\n:1}", "{a// x\n1}", "{a:1/* x */b:2/* y */}",
	} {
		q := fmt.Sprintf("%q", s)
		w := whole(s)
		fmt.Printf("Tokenize %s\t%s\n", q, w)
		fmt.Printf("Parse %s\t%s\n", q, par(s))
		diff := []string{}
		for i := 1; i < len(s); i++ {
			if c := split(s, i); c != w {
				diff = append(diff, fmt.Sprintf("at %d: %s", i, c))
			}
		}
		fmt.Printf("each split %s\t%s\n", q, strings.Join(diff, "; "))
	}
	// A comment that is longer than the read buffer, and an error after it.
	long := "[1 /*" + strings.Repeat(" x\n*", 5000) + "/ 2 #]"
	fmt.Printf("20 kB comment, whole\t%s\n", whole(long))
	fmt.Printf("20 kB comment, Load\t%s\n", load(strings.NewReader(long)))
	fmt.Printf("20 kB comment, one byte\t%s\n", load(iotest.OneByteReader(strings.NewReader(long))))
	fmt.Printf("20 kB comment, half reads\t%s\n", load(iotest.HalfReader(strings.NewReader(long))))
	fmt.Printf("20 kB comment, data with EOF\t%s\n", load(iotest.DataErrReader(strings.NewReader(long))))
	fmt.Printf("20 kB comment, sen.Parse\t%s\n", par(long))
	// The same Tokenizer after a comment that did not end.
	tk := sen.Tokenizer{}
	for _, s := range []string{"[1 /* x", "1 /* x *", "{a/* x */1}", "{a:1}"} {
		h := &hand{}
		fmt.Printf("reused %q\t%s\n", s, res(h, tk.Parse([]byte(s), h)))
		h = &hand{}
		fmt.Printf("reused, Load %q\t%s\n", s, res(h, tk.Load(iotest.OneByteReader(strings.NewReader(s)), h)))
	}
	sweep("arrays", "1a/* \n[]", 6)
	sweep("objects", "1a/*:{}\n", 6)
	sweep("strings", "a'\"/*{:}\n", 6)
	sweep("numbers", "1-.e/* [\n", 6)
	sweep("after a word", "a/*\n1", 8)
}
