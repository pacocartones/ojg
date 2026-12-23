package gen_test

import (
	"testing"

	"github.com/ohler55/ojg/gen"
)

func TestZZProbe(t *testing.T) {
	show := func(name string, f func(b *gen.Builder)) {
		var b gen.Builder
		var r any
		func() {
			defer func() { r = recover() }()
			f(&b)
		}()
		res := b.Result()
		s := "nil"
		if res != nil {
			s = res.String()
		}
		t.Errorf("PROBE %s => %s panic=%v", name, s, r)
	}
	show("value after object", func(b *gen.Builder) {
		b.MustObject()
		b.MustObject("a")
		b.MustValue(gen.Int(1), "x")
		b.Pop()
		b.MustValue(gen.Int(2), "b")
		b.PopAll()
	})
	show("array after object", func(b *gen.Builder) {
		b.MustObject()
		b.MustObject("a")
		b.Pop()
		b.MustArray("b")
		b.MustValue(gen.Int(2))
		b.PopAll()
	})
	show("nested object in array", func(b *gen.Builder) {
		b.MustArray()
		b.MustObject()
		b.MustObject("a")
		b.Pop()
		b.Pop()
		b.MustValue(gen.Int(2))
		b.PopAll()
	})
	show("no pop until the end", func(b *gen.Builder) {
		b.MustObject()
		b.MustObject("a")
		b.MustValue(gen.Int(1), "x")
		b.PopAll()
	})
	show("extra pop", func(b *gen.Builder) {
		b.MustObject()
		b.MustObject("a")
		b.Pop()
		b.Pop()
		b.MustValue(gen.Int(2), "b")
	})
	show("same key twice", func(b *gen.Builder) {
		b.MustObject()
		b.MustObject("a")
		b.Pop()
		b.MustValue(gen.Int(2), "a")
		b.PopAll()
	})
}
