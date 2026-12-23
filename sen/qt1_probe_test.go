package sen_test

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/ohler55/ojg/jp"
	"github.com/ohler55/ojg/oj"
	"github.com/ohler55/ojg/sen"
)

// buildHandler builds the values, to compare them with the parser.
type buildHandler struct {
	oj.ZeroHandler
	out []string
}

func (h *buildHandler) add(s string)     { h.out = append(h.out, s) }
func (h *buildHandler) Null()            { h.add("null") }
func (h *buildHandler) Bool(v bool)      { h.add(fmt.Sprintf("b:%t", v)) }
func (h *buildHandler) Int(v int64)      { h.add(fmt.Sprintf("i:%d", v)) }
func (h *buildHandler) Float(v float64)  { h.add(fmt.Sprintf("f:%g", v)) }
func (h *buildHandler) Number(v string)  { h.add("n:" + v) }
func (h *buildHandler) String(v string)  { h.add(fmt.Sprintf("s:%q", v)) }
func (h *buildHandler) ObjectStart()     { h.add("{") }
func (h *buildHandler) ObjectEnd()       { h.add("}") }
func (h *buildHandler) Key(v string)     { h.add(fmt.Sprintf("k:%q", v)) }
func (h *buildHandler) ArrayStart()      { h.add("[") }
func (h *buildHandler) ArrayEnd()        { h.add("]") }

func flat(v any, out []string) []string {
	switch tv := v.(type) {
	case nil:
		return append(out, "null")
	case bool:
		return append(out, fmt.Sprintf("b:%t", tv))
	case int64:
		return append(out, fmt.Sprintf("i:%d", tv))
	case float64:
		return append(out, fmt.Sprintf("f:%g", tv))
	case string:
		return append(out, fmt.Sprintf("s:%q", tv))
	case []any:
		out = append(out, "[")
		for _, m := range tv {
			out = flat(m, out)
		}
		return append(out, "]")
	case map[string]any:
		out = append(out, "{")
		for k, m := range tv {
			out = append(out, fmt.Sprintf("k:%q", k))
			out = flat(m, out)
		}
		return append(out, "}")
	}
	return append(out, fmt.Sprintf("?%T", v))
}

func parse(src string) string {
	v, err := sen.Parse([]byte(src))
	if err != nil {
		return "ERR " + err.Error()
	}
	return strings.Join(flat(v, nil), " ")
}

func toke(src string, one bool) string {
	var h buildHandler
	var err error
	if one {
		err = sen.TokenizeLoad(iotest.OneByteReader(strings.NewReader(src)), &h)
	} else {
		err = sen.TokenizeString(src, &h)
	}
	if err != nil {
		return "ERR " + err.Error()
	}
	return strings.Join(h.out, " ")
}

func TestQT1Table(t *testing.T) {
	for _, src := range []string{
		`{"msg":"it's"}`, `{"it's":1}`, `["it's" 1]`, `["say 'hi' now" 1]`, `['say "hi" now' 1]`,
		`['say 'hi' now' 1]`, `["it's", "he's"]`, `["'"]`, `['"']`, `["''"]`, `[""]`, `['']`, `["" '' 1]`,
		`['it\'s']`, `["it\'s"]`, `["say \"hi\""]`, `['say \"hi\"']`, `["a\\'b"]`, `['a\\"b']`, `['a\\' "b"]`,
		`["\u0027"]`, `['\u0027']`, `['\ud83d"\ude00']`, `["\ud83d'\ude00"]`, `["\ud83d\ude00'"]`,
		`"it's"`, `'x"y'`, `"it's" 'x"y'`, `['abc"]`, `["abc']`, `['abc" 'x']`, `["it's`, `"'`, `'"`, `"`, `'`,
		`{a:'x"y' b:"x'y"}`, `{'a"b':1}`, `["a // 'b' /* c */"]`, `[abc'd']`, `[a"b"]`,
		"['a\n\"b']", "[\"a\n'b\" }", `["a" + "b"]`, `["it's" + 'x']`, `["é's"]`,
	} {
		p, a, b := parse(src), toke(src, false), toke(src, true)
		mark := "same"
		if p != a || a != b {
			mark = "DIFF"
		}
		fmt.Printf("ROW %s %q\n    parser   %s\n    token    %s\n    onebyte  %s\n", mark, src, p, a, b)
	}
}

func TestQT1Random(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	parts := []string{"'", `"`, `\'`, `\"`, `\\`, "a", "b c", "\n", `\n`, "[", "}", ":", ",", "//", "é", `\u0041`, `\ud83d\ude00`}
	str := func() string {
		q := []string{"'", `"`}[r.Intn(2)]
		var sb strings.Builder
		sb.WriteString(q)
		for n := r.Intn(6); 0 < n; n-- {
			p := parts[r.Intn(len(parts))]
			if p == q {
				p = `\` + q
			}
			sb.WriteString(p)
		}
		sb.WriteString(q)
		return sb.String()
	}
	const total = 100000
	diff, silent, parserErr, oneDiff := 0, 0, 0, 0
	for i := 0; i < total; i++ {
		src := "[" + str() + " {" + str() + ":" + str() + "} " + str() + "]"
		p, a := parse(src), toke(src, false)
		if strings.HasPrefix(p, "ERR") {
			parserErr++
		}
		if a != toke(src, true) {
			oneDiff++
		}
		if p != a {
			if !strings.HasPrefix(a, "ERR") {
				silent++
			}
			if diff < 5 {
				fmt.Printf("RDIFF %q\n   parser %s\n   token  %s\n", src, p, a)
			}
			diff++
		}
	}
	fmt.Printf("RANDOM total=%d parser errors=%d tokenizer differs=%d (no error: %d) one byte reader differs=%d\n", total, parserErr, diff, silent, oneDiff)
}

func TestQT1Match(t *testing.T) {
	err := sen.Match([]byte(`{"a":"say 'hi' now","b":1}`), func(path jp.Expr, data any) {
		fmt.Printf("MATCH %s %v\n", path, sen.String(data))
	}, jp.C("a"), jp.C("b"))
	fmt.Printf("MATCH err=%v\n", err)
	for _, s := range []string{"it's", `say "hi" now`, "say 'hi' now"} {
		w := sen.String([]any{s, 1})
		fmt.Printf("WRITER %s -> token %s\n", w, toke(w, false))
	}
}

func benchTok(b *testing.B, src string) {
	h := oj.ZeroHandler{}
	var tk sen.Tokenizer
	b.SetBytes(int64(len(src)))
	for i := 0; i < b.N; i++ {
		if err := tk.Parse([]byte(src), &h); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkQT1Double(b *testing.B) { benchTok(b, "["+strings.Repeat(`"hello there" `, 200)+"]") }
func BenchmarkQT1Escape(b *testing.B) { benchTok(b, "["+strings.Repeat(`"a\tb there" `, 200)+"]") }
func BenchmarkQT1Single(b *testing.B) { benchTok(b, "["+strings.Repeat(`'hello there' `, 200)+"]") }
