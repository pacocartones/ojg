package sen_test

import (
	"fmt"
	"math/rand"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/ohler55/ojg/oj"
	"github.com/ohler55/ojg/sen"
)

func TestZZTable(t *testing.T) {
	for _, src := range []string{
		"[ // one\n  // two\n  }", "[1// c\n}", "{\n  a: 1 // c\n  b: ]\n}", "// c\n}", "// c\n\n// d\n}",
		"[ //\n}", "[ // c", "[ // c\n", "[ // c\r\n}", "[ // a\tb\n]", "[ // c\r\n]", "[ /* a\n b */ }", "[ /* a */ // b\n}",
		"[ /* a // b */ }", "[ /* a *\n*/ }", "[a+ // c\n b]", "{a // c\n: 1}", "{a: // c\n }", "[abc// c\n}", "[1.5// c\n}", "[1e2// c\n}",
		"['a\nb' }", "[\"a\nb\" }", "[\"a\n\" }", "[\"\n\" }", "[\"a\r\nb\" }", "[\"a\\nb\" }", "[\"a\\t\nb\" }", "[\"a\n\\x\"]", "[\"a\n\\uZ\"]", "[\"a\nb",
		"{\"a\nb\": ]", "{\"a\nb\" 1}", "['a\n' + 'b\n' }", "['it\"s\nx' }", "[\"é\né\" }", "[\"a\nb\"\n// c\n}",
		"['a\nb' \"c\r\nd\"]", "{'a\nb': 'c\n\nd'}", "[\"\xff\n\" }", "{a:1} // c\n", "1 // c", "1// c", "1// c\n", "abc// c",
	} {
		v, err := sen.Parse([]byte(src))
		_, err2 := sen.ParseReader(strings.NewReader(src))
		_, err3 := sen.ParseReader(iotest.OneByteReader(strings.NewReader(src)))
		terr := sen.TokenizeString(src, &oj.ZeroHandler{})
		terr3 := sen.TokenizeLoad(iotest.OneByteReader(strings.NewReader(src)), &oj.ZeroHandler{})
		fmt.Printf("ZZ %q | %#v | %v | reader %v | one %v | tok %v | tokone %v\n", src, v, err, err2, err3, terr, terr3)
	}
	for _, src := range []string{"1// a\n2// b\n3\n", "1 // a\n2 // b\n3\n", "abc// a\ndef// b\n", "1// a\n", "1/* a */2 3", "[1]// a\n[2]", "1.5// a\n{b:2}\n", "null// a\n2\n"} {
		var out, one []string
		_, err := sen.Parse([]byte(src), func(v any) { out = append(out, fmt.Sprintf("%v", v)) })
		_, err2 := sen.ParseReader(iotest.OneByteReader(strings.NewReader(src)), func(v any) { one = append(one, fmt.Sprintf("%v", v)) })
		fmt.Printf("ZZCB %q | %q %v | one %q %v\n", src, out, err, one, err2)
	}
	for _, src := range []string{`["it's" 1]`, `["say 'hi' now" 1]`, `['a' 1]`, `['a"b' 1]`, "[1 // a\tb\n]", "[1 // a\r\n]", "[1 /* a\tb\r\n */]"} {
		h := testHandler{}
		v, perr := sen.Parse([]byte(src))
		err := sen.TokenizeString(src, &h)
		fmt.Printf("ZZLEAD %q | parse %#v %v | tok %q %v\n", src, v, perr, h.buf, err)
	}
}

// A // comment replaced by blanks must give the same value and the same error.
// A newline in a string must give the same value as its escape.
func TestZZRandom(t *testing.T) {
	r := rand.New(rand.NewSource(122))
	parts := []string{"[", "]", "{", "}", "a", "b:", "1", "2.5", " ", "\n", "// x y\n", "//\n", "// \"q'\n", "'s'", "\"t\"", "'l\nm'", "\"\n\"", "/* c\n */", ",", "+", "null", "\"\\n\""}
	bad := map[string]int{}
	n, errs := 200000, 0
	for i := 0; i < n; i++ {
		var a, b strings.Builder
		b2 := ""
		for k := 1 + r.Intn(10); 0 < k; k-- {
			p := parts[r.Intn(len(parts))]
			a.WriteString(p)
			if strings.HasPrefix(p, "//") {
				p = strings.Repeat(" ", len(p)-1) + "\n"
			}
			b.WriteString(p)
		}
		b2 = b.String()
		// Glued to a token or a number at the top level is a known difference, so compare errors by position only when both fail.
		s := a.String()
		va, ea := sen.Parse([]byte(s))
		vb, eb := sen.Parse([]byte(b2))
		if ea != nil && eb != nil {
			errs++
			pa, _ := ea.(*oj.ParseError)
			pb, _ := eb.(*oj.ParseError)
			if pa != nil && pb != nil && pa.Message == pb.Message && (pa.Line != pb.Line || pa.Column != pb.Column) {
				bad["parse position"]++
				if bad["parse position"] < 4 {
					fmt.Printf("ZZRND %q: %v / %v\n", s, ea, eb)
				}
			}
		}
		if ea == nil && eb == nil && fmt.Sprintf("%v", va) != fmt.Sprintf("%v", vb) {
			bad["value"]++
			if bad["value"] < 4 {
				fmt.Printf("ZZRND %q: %v / %v\n", s, va, vb)
			}
		}
		_, er := sen.ParseReader(iotest.OneByteReader(strings.NewReader(s)))
		if fmt.Sprint(er) != fmt.Sprint(ea) {
			bad["parse and one byte reader"]++
			if bad["parse and one byte reader"] < 4 {
				fmt.Printf("ZZRND %q: %v / %v\n", s, ea, er)
			}
		}
		if !strings.Contains(s, "/*") {
			ta := sen.TokenizeString(s, &oj.ZeroHandler{})
			tb := sen.TokenizeString(b2, &oj.ZeroHandler{})
			tr := sen.TokenizeLoad(iotest.OneByteReader(strings.NewReader(s)), &oj.ZeroHandler{})
			pa, _ := ta.(*oj.ParseError)
			pb, _ := tb.(*oj.ParseError)
			if pa != nil && pb != nil && pa.Message == pb.Message && (pa.Line != pb.Line || pa.Column != pb.Column) {
				bad["tokenizer position"]++
			}
			if fmt.Sprint(ta) != fmt.Sprint(tr) {
				bad["tokenizer and one byte reader"]++
				if bad["tokenizer and one byte reader"] < 4 {
					fmt.Printf("ZZRND %q: %v / %v\n", s, ta, tr)
				}
			}
		}
		// strings: real position of the error byte, for a document that is only strings and an extra close
		x := strings.Repeat("'ab\ncd' ", r.Intn(4))
		_, e := sen.Parse([]byte("[" + x + "}"))
		full := "[" + x
		want := fmt.Sprintf("unexpected object close at %d:%d", 1+strings.Count(full, "\n"), len(full)-strings.LastIndexByte(full, '\n'))
		if e == nil || e.Error() != want {
			bad["string position"]++
		}
	}
	fmt.Printf("ZZRND %d documents, %d with two errors, mismatches %v\n", n, errs, bad)
}

func BenchmarkZZMultiline(b *testing.B) {
	src := []byte("['" + strings.Repeat("a line of forty characters, more or less\n", 200) + "']")
	var p sen.Parser
	b.SetBytes(int64(len(src)))
	for i := 0; i < b.N; i++ {
		_, _ = p.Parse(src)
	}
}

func BenchmarkZZPlain(b *testing.B) {
	src := []byte("['" + strings.Repeat("a line of forty characters, more or less ", 200) + "']")
	var p sen.Parser
	b.SetBytes(int64(len(src)))
	for i := 0; i < b.N; i++ {
		_, _ = p.Parse(src)
	}
}

func BenchmarkZZComments(b *testing.B) {
	src := []byte("[" + strings.Repeat("abc 123 // a comment of some length\n", 200) + "]")
	var p sen.Parser
	b.SetBytes(int64(len(src)))
	for i := 0; i < b.N; i++ {
		_, _ = p.Parse(src)
	}
}
