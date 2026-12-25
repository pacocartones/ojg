package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"sort"
	"strings"
	"testing/iotest"

	"github.com/ohler55/ojg/jp"
	"github.com/ohler55/ojg/sen"
)

type hand struct{ b strings.Builder }

func (h *hand) add(s string)    { h.b.WriteString(s + " ") }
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

func tok(s string, one bool, r func(string) io.Reader) string {
	h := &hand{}
	t := sen.Tokenizer{OnlyOne: one}
	var err error
	if r == nil {
		err = t.Parse([]byte(s), h)
	} else {
		err = t.Load(r(s), h)
	}
	if err != nil {
		return "error: " + err.Error()
	}
	return h.b.String()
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
	if err != nil {
		return "error: " + err.Error()
	}
	return h.b.String()
}

func oneByte(s string) io.Reader { return iotest.OneByteReader(strings.NewReader(s)) }

func main() {
	for _, s := range []string{
		"{a:1 b:[x y] c:'it''s'}", "[1 2.5 -3 1e5 true null abc]", "['/* x */' \"a // b\"]", "[http://x ]", "[a/b]",
		"// x\n{a:1}", "{a:1 // x\n b:2}", "[1// x\n2]", "1 // x", "1 // x /* y\n2",
		"[1 /**/ 2\n]", "[1 /**/ 2]", "[1 /* x */ 2]", "[1/* x */2]", "[a/* x */b]", "[1.5/* x */2]", "[1e2/* x */2]", "[0/* x */2]", "[-1/* x */2]",
		"/* x */ {a:1}", "/** x **/{a:1}", "/***/1", "/****/1", "{/* x */a:1}", "{a/* x */:1}", "{a /* x */:1}", "{a:/* x */1}", "{a:1/* x */}", "{a:1 /* x */ b:2}",
		"{a:1} /* x */ {b:2}", "1 /* x */ 2", "1/* x */", "1 /* a\nb */ 2", "1 /* a *\n/ b */ 2", "1 /* // */ 2", "1 // /* \n 2", "[1 /* ' */ 2]", "[1 /* a /* b */ 2]",
		"/* x */", "/* x", "/* x *", "/*", "/", "1 /", "1 /* x", "1 /* x\n", "1 /* x *", "[1 /* x ]", "{a:1} /* x {b:2}", "*/ 1", "[1 */ 2]", "[1 / 2]", "[1 /* x */ #]", "[1 /* a\n b */ #]", "{a/**/1}", "[1 /**/ 2\n3]", "{a: 1 /* x */ b: 2}", "{a: 1} /* x", "[1 /*/ 2]", "{a//x\n1}", "{a//x\n:1}", "{a:b/* x */c:d}", "[1 /*/ 2\n]", "[1 /***/ note\n]", "// x\n[1]", "[1] // x",  "/* \xc3\xa9 \x01 */ 1", "'a' /* x */ 'b'", "['a'/* x */'b']", "[]/* x */[]", "\xef\xbb\xbf/* x */1",
	} {
		q := fmt.Sprintf("%q", s)
		fmt.Printf("Parse %s\t%s\n", q, tok(s, false, nil))
		fmt.Printf("one byte %s\t%s\n", q, tok(s, false, oneByte))
		fmt.Printf("OnlyOne %s\t%s\n", q, tok(s, true, nil))
		fmt.Printf("sen.Parse %s\t%s\n", q, par(s))
	}
	var got []string
	err := sen.MatchString("{/* id */ a:1 b:/* two */2 /* end */}", func(p jp.Expr, d any) { got = append(got, fmt.Sprintf("%s=%v", p, d)) }, jp.C("b"))
	fmt.Printf("sen.Match\t%v %v\n", got, err)

	if out, err := exec.Command("go", "build", "-o", "oj_bin", "./cmd/oj").CombinedOutput(); err != nil {
		fmt.Printf("build\t%s\n", out)
	}
	for _, s := range []string{"[1 /**/ 2\n3]", "/* x */ {a:1}", "{a:1 /* x */ b:2}"} {
		_ = os.WriteFile("case.sen", []byte(s), 0o600)
		for _, args := range [][]string{{"-z", "-dig", "-x", "$[*]", "case.sen"}, {"-z", "case.sen"}} {
			out, err := exec.Command("./oj_bin", args...).CombinedOutput()
			fmt.Printf("oj %s %q\t%q %v\n", strings.Join(args[:len(args)-1], " "), s, out, err)
		}
	}
	sweep("arrays", "1a/* \n[]")
	sweep("objects", "1a/*:{}\n")
}

// sweep reads every text of up to 7 of the characters that has a /* in it.
func sweep(name, abc string) {
	n, ex := map[string]int{}, map[string][]string{}
	count := func(k, s string) {
		n[k]++
		if len(ex[k]) < 5 {
			ex[k] = append(ex[k], fmt.Sprintf("%q", s))
		}
	}
	buf := make([]byte, 0, 8)
	var rec func()
	rec = func() {
		if s := string(buf); strings.Contains(s, "/*") {
			a, b := tok(s, false, nil), par(s)
			ae, be := strings.HasPrefix(a, "error"), strings.HasPrefix(b, "error")
			switch {
			case !ae && !be && a != b:
				count("values differ", s)
			case !ae && !be:
				count("same values", s)
			case !ae && a == "":
				count("only the tokenizer accepts, no value", s)
			case !ae:
				count("only the tokenizer accepts, other", s)
			case !be && strings.Contains(a, "incomplete JSON"):
				count("only the parser accepts, open comment", s)
			case !be:
				count("only the parser accepts, other", s)
			default:
				count("both refuse", s)
			}
			if c := tok(s, false, oneByte); c != a {
				if ce := strings.HasPrefix(c, "error"); ce != ae {
					count("one byte reads accept or refuse otherwise", s)
				} else {
					count("one byte reads give another text", s)
				}
			}
		}
		if len(buf) == 7 {
			return
		}
		for i := 0; i < len(abc); i++ {
			buf = append(buf, abc[i])
			rec()
			buf = buf[:len(buf)-1]
		}
	}
	rec()
	keys := []string{
		"same values", "values differ", "both refuse", "only the tokenizer accepts, no value", "only the tokenizer accepts, other",
		"only the parser accepts, open comment", "only the parser accepts, other",
		"one byte reads accept or refuse otherwise", "one byte reads give another text",
	}
	for _, k := range keys {
		fmt.Printf("sweep %s: %s\t%d %s\n", name, k, n[k], strings.Join(ex[k], " "))
	}
}
