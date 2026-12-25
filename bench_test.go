package jp_test

import (
	"testing"

	"github.com/ohler55/ojg/jp"
)

func same(e any) (any, bool) { return e, true }

func flat(size int) any {
	a := make([]any, size)
	for i := range a {
		a[i] = i % 7
	}
	return map[string]any{"a": a, "x": 3}
}

func nested(size int) any {
	a := make([]any, size)
	for i := range a {
		a[i] = []any{1, 2, 3}
	}
	return map[string]any{"a": a, "x": 3}
}

func run(b *testing.B, path string, data any, one bool) {
	x := jp.MustParseString(path)
	b.ReportAllocs()
	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		if one {
			x.MustModifyOne(data, same)
		} else {
			x.MustModify(data, same)
		}
	}
}

func BenchmarkZNoRoot10(b *testing.B)      { run(b, "$.a[?(@ == 3)]", flat(10), false) }
func BenchmarkZNoRoot100k(b *testing.B)    { run(b, "$.a[?(@ == 3)]", flat(100000), false) }
func BenchmarkZNoRoot1000x3(b *testing.B)  { run(b, "$.a[*][?(@ == 3)]", nested(1000), false) }
func BenchmarkZRoot10(b *testing.B)        { run(b, "$.a[?(@ == $.x)]", flat(10), false) }
func BenchmarkZRoot100k(b *testing.B)      { run(b, "$.a[?(@ == $.x)]", flat(100000), false) }
func BenchmarkZRoot1000x3(b *testing.B)    { run(b, "$.a[*][?(@ == $.x)]", nested(1000), false) }
func BenchmarkZOneNoRoot100k(b *testing.B) { run(b, "$.a[?(@ == 3)]", flat(100000), true) }
