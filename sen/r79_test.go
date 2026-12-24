package sen

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"strings"
	"testing"
	"testing/iotest"
	"time"

	"github.com/ohler55/ojg/oj"
)

type rec struct {
	oj.ZeroHandler
	out []string
}

func (h *rec) add(s string)    { h.out = append(h.out, s) }
func (h *rec) Null()           { h.add("null") }
func (h *rec) Bool(v bool)     { h.add(fmt.Sprintf("b:%t", v)) }
func (h *rec) Int(v int64)     { h.add(fmt.Sprintf("i:%d", v)) }
func (h *rec) Float(v float64) { h.add(fmt.Sprintf("f:%g", v)) }
func (h *rec) Number(v string) { h.add("n:" + v) }
func (h *rec) String(v string) { h.add(fmt.Sprintf("s:%q", v)) }
func (h *rec) ObjectStart()    { h.add("{") }
func (h *rec) ObjectEnd()      { h.add("}") }
func (h *rec) Key(v string)    { h.add(fmt.Sprintf("k:%q", v)) }
func (h *rec) ArrayStart()     { h.add("[") }
func (h *rec) ArrayEnd()       { h.add("]") }

type tk interface {
	Parse([]byte, oj.TokenHandler) error
	Load(io.Reader, oj.TokenHandler) error
}

type chunks struct {
	r io.Reader
	n *rand.Rand
}

func (c *chunks) Read(p []byte) (int, error) {
	if k := 1 + c.n.Intn(7); k < len(p) {
		p = p[:k]
	}
	return c.r.Read(p)
}

func res(h *rec, err error) string {
	if err != nil {
		return "ERR " + err.Error()
	}
	return strings.Join(h.out, " ")
}
func slice(t tk, s string) string { h := &rec{}; return res(h, t.Parse([]byte(s), h)) }
func load(t tk, r io.Reader) string {
	h := &rec{}
	return res(h, t.Load(r, h))
}
func isErr(s string) bool { return strings.HasPrefix(s, "ERR") }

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
func pars(s string) (out string) {
	defer func() {
		if r := recover(); r != nil {
			out = "ERR panic"
		}
	}()
	v, err := Parse([]byte(s))
	if err != nil {
		return "ERR " + err.Error()
	}
	return strings.Join(flat(v, nil), " ")
}

// Random input, most of it broken. Which results get worse?
func TestR79Soup(t *testing.T) {
	r := rand.New(rand.NewSource(7979))
	parts := []string{"'", `"`, "'", `"`, `\'`, `\"`, `\\`, `\`, "a", "b c", "\n", `\n`, "[", "]", "{", "}", "x:", ":", ",", " ", " ",
		"// c\n", "é", `\u0027`, `\u0022`, `\ud83d`, `\ude00`, "1", "-2.5e3", "true", "null", "\t", "\r\n", "\x01"}
	cnt := map[string]int{}
	shown := map[string]int{}
	hit := func(k, s, b, f, p string) {
		cnt[k]++
		if shown[k] < 6 {
			shown[k]++
			fmt.Printf("SOUP %s %q\n   base %s\n   fix  %s\n   pars %s\n", k, s, b, f, p)
		}
	}
	end := time.Now().Add(20 * time.Second)
	total := 0
	for ; total < 1500000 && time.Now().Before(end); total++ {
		var sb strings.Builder
		sb.WriteString("[")
		for n := 1 + r.Intn(9); 0 < n; n-- {
			sb.WriteString(parts[r.Intn(len(parts))])
		}
		sb.WriteString("]")
		s := sb.String()
		b, f, p := slice(&baseTokenizer{}, s), slice(&Tokenizer{}, s), pars(s)
		if !isErr(f) {
			cnt["fix-accepts"]++
		}
		if b != f {
			cnt["changed"]++
			switch {
			case b == p:
				hit("WORSE-base-was-parser", s, b, f, p)
			case !isErr(b) && isErr(f) && !isErr(p):
				hit("LOST-parser-accepts", s, b, f, p)
			case !isErr(b) && isErr(f):
				cnt["stops-as-parser"]++
			case !isErr(f) && f != p:
				hit("FIX-value-not-parser", s, b, f, p)
			}
			if isErr(f) && isErr(p) && f != p {
				hit("error-text-differs", s, b, f, p)
			}
		}
		c := rand.New(rand.NewSource(int64(total)))
		bl, fl := load(&baseTokenizer{}, &chunks{strings.NewReader(s), c}), ""
		c = rand.New(rand.NewSource(int64(total)))
		fl = load(&Tokenizer{}, &chunks{strings.NewReader(s), c})
		if b == bl && f != fl {
			hit("WORSE-reader", s, bl, fl, f)
		}
	}
	fmt.Printf("SOUPTOTAL %d %v\n", total, cnt)
}

// Go's own JSON writer and reader as a judge that is not ojg.
func TestR79JSON(t *testing.T) {
	r := rand.New(rand.NewSource(8080))
	al := []rune("''''\"\"\\ab \n\t/é😀{}[]:,")
	str := func() string {
		rs := make([]rune, r.Intn(12))
		for i := range rs {
			rs[i] = al[r.Intn(len(al))]
		}
		return string(rs)
	}
	bad := map[string]int{}
	const total = 100000
	for i := 0; i < total; i++ {
		k, a, b := str(), str(), str()
		src, _ := json.Marshal([]any{a, map[string]any{k: b}, 1})
		want := fmt.Sprintf("[ s:%q { k:%q s:%q } i:1 ]", a, k, b)
		for name, x := range map[string]tk{"base": &baseTokenizer{}, "fix": &Tokenizer{}} {
			if slice(x, string(src)) != want {
				bad[name]++
			}
			if load(x, iotest.OneByteReader(bytes.NewReader(src))) != want {
				bad[name+"-onebyte"]++
			}
		}
	}
	fmt.Printf("JSONTOTAL %d wrong=%v\n", total, bad)
}

// Every quote and escape at every place around the 4096 byte border.
func TestR79Border(t *testing.T) {
	bad, n := map[string]int{}, 0
	for _, q := range []string{"'", `"`} {
		o := `"`
		if q == o {
			o = "'"
		}
		for _, mid := range []string{o, o + o, `\` + q, `\` + o, `\u0027`, `\ud83d\ude00` + o, `\ud83d` + o + `\ude00`, `\\` + o, o + `\n`} {
			for pad := readBufSize - 24; pad < readBufSize+8; pad++ {
				for _, bom := range []string{"", "\xef\xbb\xbf"} {
					s := bom + "[" + q + strings.Repeat("x", pad) + mid + "y" + q + " " + o + "z" + q + o + " 1]"
					want := pars(s)
					n++
					for name, x := range map[string]tk{"base": &baseTokenizer{}, "fix": &Tokenizer{}} {
						if slice(x, s) != want {
							bad[name+"-slice"]++
						}
						if load(x, strings.NewReader(s)) != want {
							bad[name+"-load"]++
						}
					}
				}
			}
		}
	}
	fmt.Printf("BORDERTOTAL %d wrong=%v\n", n, bad)
}

// One tokenizer used again after a document that failed inside a string.
func TestR79Reuse(t *testing.T) {
	docs := []string{`["it's`, `['a"b`, `["a\`, `["\ud83d`, `['\ud83d"`, `["it's" 1]`, `['a"b' 2]`, `"'"`, `'"'`, `["\ude00'"]`, `[a 'b"c' "d'e"]`, ``}
	bad := 0
	for _, a := range docs {
		for _, b := range docs {
			for _, one := range []bool{false, true} {
				u := &Tokenizer{OnlyOne: one}
				_ = slice(u, a)
				if x, y := slice(u, b), slice(&Tokenizer{OnlyOne: one}, b); x != y {
					bad++
					fmt.Printf("REUSE %q %q %s | %s\n", a, b, x, y)
				}
				_ = load(u, iotest.OneByteReader(strings.NewReader(a)))
				if x, y := load(u, strings.NewReader(b)), load(&Tokenizer{OnlyOne: one}, strings.NewReader(b)); x != y {
					bad++
				}
			}
		}
	}
	fmt.Printf("REUSETOTAL wrong=%d\n", bad)
}

func BenchmarkR79(b *testing.B) {
	docs := map[string]string{
		"short":   "[" + strings.Repeat(`"hello there" `, 200) + "]",
		"records": "[" + strings.Repeat(`{"id":12345,"name":"Ann Smith","city":"New York","ok":true,"score":12.5,"tags":["red","green"]},`, 40) + "]",
		"long":    "[" + strings.Repeat(`"`+strings.Repeat("some words in a line ", 10)+`" `, 40) + "]",
	}
	for _, d := range []string{"short", "records", "long"} {
		src := []byte(docs[d])
		for name, x := range map[string]tk{"base": &baseTokenizer{}, "fix": &Tokenizer{}} {
			b.Run(d+"/"+name, func(b *testing.B) {
				h := oj.ZeroHandler{}
				for i := 0; i < b.N; i++ {
					if err := x.Parse(src, &h); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}
