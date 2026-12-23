package sen_test

import (
	"testing"

	"github.com/ohler55/ojg/sen"
)

func TestZZProbe(t *testing.T) {
	for _, src := range []string{
		"[a /* b */ c]", "[a /**/ c]", "[a /***/ c]", "[a /** b **/ c]", "[a /* b ** d */ c]",
		"/** x **/ {a: 1}", "/* x **/ {a: 1} /* y */", "[a /* b **/ c */ d]", "[a /* b **/ c /* d */ e]",
	} {
		v, err := sen.Parse([]byte(src))
		t.Errorf("PROBE %q => %s err=%v", src, sen.String(v), err)
	}
}
