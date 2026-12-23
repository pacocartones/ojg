package gen_test

import (
	"fmt"
	"testing"

	"github.com/ohler55/ojg/gen"
	"github.com/ohler55/ojg"
	"github.com/ohler55/ojg/oj"
)

func TestZZR70Builder(t *testing.T) {
	for _, ops := range [][]string{
		{"[", "{", "{a"},
		{"[", "{", "{a", "P", "P", "=2"},
		{"{", "[l", "{", "{a"},
		{"{", "{a", "x=1"},
		{"{", "{a", "P", "b=2"},
		{"{", "{a", "{b", "{c", "P", "x=1", "P", "y=2", "P", "z=3"},
		{"{", "{a", "[b", "{", "{c", "P", "P", "=1", "P", "x=2", "P", "y=3"},
		{"{", "[a", "P", "{b", "P", "c=3"},
		{"{", "[a", "{", "P", "{", "P", "P", "c=3"},
		{"{", "{a", "P", "{b", "P", "[c", "=1", "P", "d=4"},
		{"[", "[", "{", "{a", "P", "P", "P", "=9"},
		{"{", "{a", "P", "a=2"},
		{"{", "{a", "P", "P", "P", "P"},
		{"{", "{a", "P", "P", "b=2"},
		{"{", "P", "{", "P"},
		{"P"},
	} {
		var b gen.Builder
		var errs []string
		func() {
			defer func() {
				if r := recover(); r != nil {
					errs = append(errs, fmt.Sprintf("PANIC %v", r))
				}
			}()
			for _, op := range ops {
				var err error
				switch {
				case op == "P":
					b.Pop()
				case op == "{":
					err = b.Object()
				case op == "[":
					err = b.Array()
				case op[0] == '{':
					err = b.Object(op[1:])
				case op[0] == '[':
					err = b.Array(op[1:])
				case op[0] == '=':
					err = b.Value(gen.Int(op[1] - '0'))
				default:
					err = b.Value(gen.Int(op[2]-'0'), op[:1])
				}
				if err != nil {
					errs = append(errs, err.Error())
				}
			}
			b.PopAll()
		}()
		t.Logf("R70 gen %q => %s errs=%q", ops, oj.JSON(b.Result(), &ojg.Options{Sort: true}), errs)
	}
	t.Fail()
}
