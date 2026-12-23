package sen_test

import (
	"fmt"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/ohler55/ojg/oj"
	"github.com/ohler55/ojg/sen"
)

func TestZZR70(t *testing.T) {
	for _, src := range []string{
		"[a /***/ c]", "[a /**/ c]", "[a /*/ c]", "[a /*/ x */ c]", "[a /****/ c]", "[a /*****/ c]",
		"[a /** b **/ c]", "[a /* b * / ** / **/ c]", "[a /* b *\n*/ c]", "[a /* b **\n*/ c]", "[a /* b **\n**/ c]",
		"[1/***/2]", "[abc/***/def]", "{a:/***/1}", "{a:1/***/b:2}",
		"/***/", "/***/ 1", "/***/1/***/", "/** x **/", "/* x */", "/***", "/* x **", "/* x *", "/* x", "/* x ***", "1 /***/", "[1] /***/",
		"[a /* b **", "[a /* b **/", "[a // x **/ \n c]", "[\"/***/\"]", "['a /** b **/ c']",
		"[a /** b\r\n **/ c]", "[a /***/ /***/ c]", "[a /***/ /* d **/ c]", "[a /***/ x} c]", "[a\n/***\n * b\n ***/\n x}]",
	} {
		v, err := sen.Parse([]byte(src))
		r, rerr := sen.ParseReader(strings.NewReader(src))
		o, oerr := sen.ParseReader(iotest.OneByteReader(strings.NewReader(src)))
		w := fmt.Sprintf("%s err=%v", oj.JSON(v), err)
		w1 := fmt.Sprintf("%s err=%v", oj.JSON(o), oerr)
		t.Logf("R70 %q => %s reader=%t onebyte=%t", src, w, w == fmt.Sprintf("%s err=%v", oj.JSON(r), rerr), w == w1)
		if w != w1 {
			t.Logf("R70    onebyte %q => %s", src, w1)
		}
	}
	for _, src := range []string{"{a:1} /** b **/ {b:2}", "/***/ {a:1} /***/ {b:2} /***/", "1 /***/ 2", "{a:1} /* b **/ {b:2} /* c */ {c:3}"} {
		var got []string
		_, err := sen.Parse([]byte(src), func(v any) { got = append(got, oj.JSON(v)) })
		t.Logf("R70 callback %q => %v err=%v", src, got, err)
	}
	for n := 4085; n <= 4097; n++ {
		src := "[" + strings.Repeat(" ", n) + "/** b **/ c]"
		v, err := sen.ParseReader(strings.NewReader(src))
		t.Logf("R70 chunk %d => %s err=%v", n, oj.JSON(v), err)
	}
	t.Fail()
}
