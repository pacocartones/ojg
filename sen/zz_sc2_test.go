package sen_test

import (
	"fmt"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/ohler55/ojg/oj"
	"github.com/ohler55/ojg/sen"
)

func TestZZSC2(t *testing.T) {
	for _, src := range []string{
		// every example of the body and the cases of the new test
		"/** x **/ {a: 1}", "[a /** b **/ c]", "[a /* b **/ c /* d */ e]", "[a /* b **/ c */ d]",
		"/* x **/ {a: 1} /* y */", "/* x **", "/* x *", "/***/ {a: 1}",
		"[abc /** def **/ ghi]", "[abc /***/ ghi]", "[abc /* def ** xyz ***/ ghi]",
		"/** A comment at the start. **/\n[abc ghi]", "/**\n * A comment at the start.\n **/\n[abc ghi]",
		// comment alone, at the end, never closed
		"/***/", "/**/", "/* x */", "/** x **/", "// x", "", " ",
		"[1] /***/", "[1] /**/", "[1] /* x */", "{a: 1} /** x **/", "1 /***/", "1 /**/", "1/**/", "1/***/", "abc/**/", "abc/***/",
		"/***/1/***/", "/**/1/**/", "/***", "/**", "/*", "/* x", "/* x ***", "/** x", "[a /* b **", "[a /* b *", "[a /* b **/",
		// the table of review-70
		"[a /***/ c]", "[a /**/ c]", "[a /*/ c]", "[a /*/ x */ c]", "[a /****/ c]", "[a /*****/ c]",
		"[a /* b */ c]", "[a /* b ** d */ c]", "[a /* b * / ** / **/ c]", "[a /* b *\n*/ c]", "[a /* b **\n*/ c]", "[a /* b **\n**/ c]",
		"[1/***/2]", "[abc/***/def]", "{a:/***/1}", "{a:1/***/b:2}", "/***/ 1", "/***/ null", "/**/ null",
		"[a // x **/ \n c]", "[\"/***/\"]", "['a /** b **/ c']",
		"[a /** b\r\n **/ c]", "[a /***/ /***/ c]", "[a /***/ /* d **/ c]", "[a /***/ x} c]", "[a\n/***\n * b\n ***/\n x}]",
		"\xEF\xBB\xBF/** x **/ {a: 1}",
	} {
		show := func(v any, err error) string { return fmt.Sprintf("%s err=%v", oj.JSON(v), err) }
		a := show(sen.Parse([]byte(src)))
		b := show(sen.ParseReader(strings.NewReader(src)))
		c := show(sen.ParseReader(iotest.OneByteReader(strings.NewReader(src))))
		t.Logf("SC2 %q => %s", src, a)
		if a != b || a != c {
			t.Logf("SC2   DIFF %q reader %s | onebyte %s", src, b, c)
		}
	}
	for _, src := range []string{
		"{a: 1} /** b **/ {b: 2}", "/***/ {a:1} /***/ {b:2} /***/", "1 /***/ 2", "{a:1} /* b **/ {b:2} /* c */ {c:3}",
		"{a: 1} /* x **", "{a: 1} /* x *", "{a: 1} /***/", "{a: 1} /**/", "{a: 1} /** b **/ {b: 2} /** c **/ {c: 3}", "/** x **/ {a: 1}",
	} {
		var p, r, o []string
		_, perr := sen.Parse([]byte(src), func(v any) { p = append(p, oj.JSON(v)) })
		_, rerr := sen.ParseReader(strings.NewReader(src), func(v any) { r = append(r, oj.JSON(v)) })
		_, oerr := sen.ParseReader(iotest.OneByteReader(strings.NewReader(src)), func(v any) { o = append(o, oj.JSON(v)) })
		t.Logf("SC2 callback %q => %v err=%v | reader %v err=%v | onebyte %v err=%v", src, p, perr, r, rerr, o, oerr)
	}
	for n := 4085; n <= 4097; n++ {
		v, err := sen.ParseReader(strings.NewReader("[" + strings.Repeat(" ", n) + "/** b **/ c]"))
		t.Logf("SC2 chunk %d => %s err=%v", n, oj.JSON(v), err)
	}
}
