package alt_test

import (
	"fmt"
	"testing"

	"github.com/ohler55/ojg"
	"github.com/ohler55/ojg/alt"
	"github.com/ohler55/ojg/gen"
	"github.com/ohler55/ojg/oj"
)

type zzSimp struct{ L []any }

func (z *zzSimp) Simplify() any { return map[string]any{"l": z.L} }

type zzOut struct{ L []any }

func TestZZR70GenAlter(t *testing.T) {
	inputs := []struct {
		name string
		f    func() any
	}{
		{"list of struct", func() any { return []any{&Dummy{Val: 1}} }},
		{"list of map nil", func() any { return []any{map[string]any{"a": nil, "b": 1}} }},
		{"list of map no nil", func() any { return []any{map[string]any{"b": 1}} }},
		{"list with nil", func() any { return []any{nil, 1} }},
		{"list of scalars", func() any { return []any{1, "a", true, 1.5} }},
		{"list of simplifier", func() any { return []any{&zzSimp{L: []any{&Dummy{Val: 2}}}} }},
		{"struct field list", func() any { return &zzOut{L: []any{&Dummy{Val: 3}}} }},
		{"list of complex", func() any { return []any{complex(1, 2)} }},
		{"struct alone", func() any { return &Dummy{Val: 1} }},
		{"map nil alone", func() any { return map[string]any{"a": nil} }},
		{"typed slice", func() any { return []*Dummy{{Val: 1}} }},
		{"list of gen node", func() any { return []any{gen.Object{"a": nil}} }},
	}
	opts := []struct {
		name string
		o    []*alt.Options
	}{
		{"none", nil},
		{"default", []*alt.Options{&alt.DefaultOptions}},
		{"zero", []*alt.Options{{}}},
		{"key", []*alt.Options{{CreateKey: "^", OmitNil: true}}},
		{"full", []*alt.Options{{CreateKey: "^", FullTypePath: true}}},
		{"nilopt", []*alt.Options{nil}},
	}
	run := func(f func() gen.Node) (s string) {
		defer func() {
			if r := recover(); r != nil {
				s = "PANIC"
			}
		}()
		return fmt.Sprint(oj.JSON(f(), &ojg.Options{Sort: true}))
	}
	for _, o := range opts {
		for _, in := range inputs {
			a := run(func() gen.Node { return alt.GenAlter(in.f(), o.o...) })
			g := run(func() gen.Node { return alt.Generify(in.f(), o.o...) })
			t.Logf("R70 %s / %s => GenAlter %s | Generify same=%t %s", o.name, in.name, a, a == g, g)
		}
	}
	t.Fail()
}
