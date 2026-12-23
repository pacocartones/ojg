package sen_test

import (
	"fmt"
	"io"
	"math/rand"
	"os"
	"strings"
	"testing"

	"github.com/ohler55/ojg/oj"
	"github.com/ohler55/ojg/sen"
)

type chunks struct {
	s string
	r *rand.Rand
}

func (c *chunks) Read(p []byte) (int, error) {
	if len(c.s) == 0 {
		return 0, io.EOF
	}
	n := 1 + c.r.Intn(9)
	if len(c.s) < n {
		n = len(c.s)
	}
	n = copy(p, c.s[:n])
	c.s = c.s[n:]
	return n, nil
}

func split(e error) (msg string, line, col int) {
	s := e.Error()
	k := strings.LastIndex(s, " at ")
	if k < 0 {
		return s, 0, 0
	}
	_, _ = fmt.Sscanf(s[k+4:], "%d:%d", &line, &col)
	return s[:k], line, col
}

// The twin of a document has the same length and no newline, so its column is the offset of the error.
func TestZZOracle(t *testing.T) {
	out, _ := os.Create(os.Getenv("ZZOUT"))
	defer out.Close()
	r := rand.New(rand.NewSource(77))
	parts := [][3]string{ // document, twin for the parser, twin for the tokenizer
		{"// x y\n", "/*x */ ", "       "}, {"// \"q'\n", "/*\"q*/ ", "       "}, {"//ab\n", "/**/ ", "     "}, {"// 'x\n", "/*'*/ ", "      "},
		{"'l\nm'", "'lxm'", "'lxm'"}, {"\"\n\"", "\"x\"", "\"x\""}, {"'\n\n'", "'xx'", "'xx'"}, {"\"a\\t\nb\n\"", "\"a\\txbx\"", "\"a\\txbx\""},
		{"'a\n\\u00e9\n'", "'ax\\u00e9x'", "'ax\\u00e9x'"}, {"\"a\r\nb\"", "\"axxb\"", "\"axxb\""}, {"'a\n\\q'", "'ax\\q'", "'ax\\q'"}, {"'open\n", "'openx", "'openx"},
		{"\n", " ", " "}, {"\r\n", "  ", "  "}, {"/* c\n */", "/* cx */", ""}, {"'it\"s\nx'", "'it\"sxx'", ""},
	}
	for _, s := range []string{"[", "[", "]", "{", "}", "a", "b:", "1", "2.5", "-", " ", "'s'", "\"t\"", ",", "+", "null", "\t"} {
		parts = append(parts, [3]string{s, s, s})
	}
	wrong := map[string]int{}
	const n = 150000
	for i := 0; i < n; i++ {
		var d, tp, tt strings.Builder
		tok := true
		for k := 1 + r.Intn(12); 0 < k; k-- {
			p := parts[r.Intn(len(parts))]
			if len(p[0]) != len(p[1]) {
				t.Fatalf("%q", p)
			}
			d.WriteString(p[0])
			tp.WriteString(p[1])
			tt.WriteString(p[2])
			tok = tok && p[2] != ""
		}
		s := d.String()
		check := func(name string, got, twin error) {
			if got == nil && twin == nil {
				return
			}
			wrong[name+" seen"]++
			if got == nil || twin == nil {
				wrong[name+" only one fails"]++
				if wrong[name+" only one fails"] < 4 {
					fmt.Printf("ZZONE %s %q: %v / %v\n", name, s, got, twin)
				}
				return
			}
			gm, gl, gc := split(got)
			tm, _, tc := split(twin)
			if gm != tm && !strings.Contains(gm, "'\n'") && !strings.Contains(gm, "'\r'") {
				wrong[name+" message"]++
				if wrong[name+" message"] < 4 {
					fmt.Printf("ZZMSG %s %q: %v / %v\n", name, s, got, twin)
				}
				return
			}
			off := tc - 1
			if len(s) < off || off < 0 {
				wrong[name+" offset"]++
				return
			}
			wl, wc := 1+strings.Count(s[:off], "\n"), off-strings.LastIndexByte(s[:off], '\n')
			if gl != wl || gc != wc {
				wrong[name]++
				fmt.Fprintf(out, "%s %d\n", name, i)
				if wrong[name] < 4 {
					fmt.Printf("ZZBAD %s %q: got %d:%d want %d:%d (%s)\n", name, s, gl, gc, wl, wc, gm)
				}
			}
		}
		_, e := sen.Parse([]byte(s))
		_, w := sen.Parse([]byte(tp.String()))
		check("parse", e, w)
		seed := r.Int63()
		_, e = sen.ParseReader(&chunks{s, rand.New(rand.NewSource(seed))})
		_, w = sen.ParseReader(&chunks{tp.String(), rand.New(rand.NewSource(seed))})
		check("reader", e, w)
		if tok {
			check("tokenizer", sen.TokenizeString(s, &oj.ZeroHandler{}), sen.TokenizeString(tt.String(), &oj.ZeroHandler{}))
			check("tokenload", sen.TokenizeLoad(&chunks{s, rand.New(rand.NewSource(seed))}, &oj.ZeroHandler{}),
				sen.TokenizeLoad(&chunks{tt.String(), rand.New(rand.NewSource(seed))}, &oj.ZeroHandler{}))
		}
	}
	fmt.Printf("ZZSUM %d docs %v\n", n, wrong)
}

func TestZZRows(t *testing.T) {
	bom := "\xef\xbb\xbf"
	for _, s := range []string{
		bom + "// c\n}", bom + "[ // c\n }", "[ // one\n 'a\nb' }", "['a\nb' // one\n }", "['a\nb'\n }", "[ // é\n é }",
		"[ // c\r\n }", "[ \r\n }", "[ // c\r }", "[ /* c\r\n */ }", "[ // a\\\n }", "[ /// c\n }", "[ // a // b\n }", "[ // a /* b\n }",
		"[ /* a **/ // b\n */ }", "[a// c\n}", "[f(1 // c\n } ]", "{a:1 // c\n// d\nb: }", "['a' + // c\n 'b' }", "['a' // c\n + 'b' }", "[1 / 2]", "[ // c\n1.x]", "[ // c\n'\\q']",
	} {
		_, a := sen.Parse([]byte(s))
		_, b := sen.ParseReader(strings.NewReader(s))
		c := sen.TokenizeString(s, &oj.ZeroHandler{})
		fmt.Printf("ZZROW %q | %q | same %v | tok %q\n", s, fmt.Sprint(a), fmt.Sprint(a) == fmt.Sprint(b), fmt.Sprint(c))
	}
}

func bench(b *testing.B, src string) {
	var p sen.Parser
	buf := []byte(src)
	b.SetBytes(int64(len(buf)))
	for i := 0; i < b.N; i++ {
		_, _ = p.Parse(buf)
	}
}

func benchTok(b *testing.B, src string) {
	var p sen.Tokenizer
	buf := []byte(src)
	b.SetBytes(int64(len(buf)))
	for i := 0; i < b.N; i++ {
		_ = p.Parse(buf, &oj.ZeroHandler{})
	}
}

var (
	multi = "[\"" + strings.Repeat("a line of forty characters, more or less\n", 200) + "\"]"
	plain = "[\"" + strings.Repeat("a line of forty characters, more or less ", 200) + "\"]"
	short = "[" + strings.Repeat("{\"id\":\"abc\" \"name\":\"some name\"} ", 200) + "]"
	esc   = "[\"\\t" + strings.Repeat("a line of forty characters, more or less\n", 200) + "\"]"
	comm  = "[" + strings.Repeat("abc 123 // a comment of some length\n", 200) + "]"
)

func BenchmarkZZMulti(b *testing.B)    { bench(b, multi) }
func BenchmarkZZPlain(b *testing.B)    { bench(b, plain) }
func BenchmarkZZShort(b *testing.B)    { bench(b, short) }
func BenchmarkZZEscape(b *testing.B)   { bench(b, esc) }
func BenchmarkZZComment(b *testing.B)  { bench(b, comm) }
func BenchmarkZZTokMulti(b *testing.B) { benchTok(b, multi) }
func BenchmarkZZTokShort(b *testing.B) { benchTok(b, short) }
