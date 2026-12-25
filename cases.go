package main

import (
	"fmt"
	"math/rand"
	"sort"
	"testing"

	"github.com/ohler55/ojg"
	"github.com/ohler55/ojg/gen"
	"github.com/ohler55/ojg/jp"
	"github.com/ohler55/ojg/oj"
	"github.com/ohler55/ojg/sen"
)

func show(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s\tpanic: %v\n", name, r)
		}
	}()
	v := f()
	if s, ok := v.(string); ok {
		fmt.Printf("%s\t%s\n", name, s)
		return
	}
	fmt.Printf("%s\t%s\n", name, sen.String(v, &ojg.Options{Sort: true}))
}

func add(e any) (any, bool) {
	switch te := e.(type) {
	case int64:
		return te + 10, true
	case int:
		return te + 10, true
	case gen.Int:
		return te + 10, true
	}
	return e, false
}

func double(e any) (any, bool) {
	m := e.(map[string]any)
	m["v"] = m["v"].(int64) * 2
	return m, true
}

type kd struct {
	keys []string
	m    map[string]any
}

func (k *kd) ValueForKey(key string) (any, bool) { v, ok := k.m[key]; return v, ok }
func (k *kd) SetValueForKey(key string, v any)   { k.m[key] = v }
func (k *kd) RemoveValueForKey(key string)       { delete(k.m, key) }
func (k *kd) Keys() []string                     { return k.keys }

func modify(path, doc string, one bool, f func(any) (any, bool)) func() any {
	return func() any {
		x := jp.MustParseString(path)
		data := oj.MustParseString(doc)
		if one {
			return x.MustModifyOne(data, f)
		}
		return x.MustModify(data, f)
	}
}

func locs(path, doc string) string {
	var ss []string
	for _, l := range jp.MustParseString(path).Locate(oj.MustParseString(doc), 0) {
		ss = append(ss, l.String())
	}
	sort.Strings(ss)
	return fmt.Sprint(ss)
}

// sweep compares the elements that Modify calls the modifier with to those
// that Locate finds in the unchanged document.
func sweep(paths []string, nested bool) string {
	r := rand.New(rand.NewSource(1))
	bad, total := 0, 0
	for i := 0; i < 20000; i++ {
		var a []any
		for j := r.Intn(6); 0 <= j; j-- {
			if nested {
				var in []any
				for k := r.Intn(4); 0 <= k; k-- {
					in = append(in, int64(r.Intn(4)))
				}
				a = append(a, in)
			} else {
				a = append(a, int64(r.Intn(4)))
			}
		}
		data := map[string]any{"a": a, "x": int64(r.Intn(4))}
		x := jp.MustParseString(paths[r.Intn(len(paths))])
		want := x.Locate(data, 0)
		expect := oj.MustParseString(oj.JSON(data))
		for _, l := range want {
			l.MustSet(expect, l.First(expect).(int64)+10)
		}
		total++
		if oj.JSON(x.MustModify(data, add), &ojg.Options{Sort: true}) != oj.JSON(expect, &ojg.Options{Sort: true}) {
			bad++
		}
	}
	return fmt.Sprintf("%d of %d differ from Locate", bad, total)
}

func bench(name, path string, size int, one bool) {
	x := jp.MustParseString(path)
	a := make([]any, size)
	for i := range a {
		a[i] = i % 7
	}
	data := map[string]any{"a": a, "x": 3}
	same := func(e any) (any, bool) { return e, true }
	var ns []int64
	var allocs int64
	for i := 0; i < 5; i++ {
		res := testing.Benchmark(func(b *testing.B) {
			b.ReportAllocs()
			for n := 0; n < b.N; n++ {
				if one {
					x.MustModifyOne(data, same)
				} else {
					x.MustModify(data, same)
				}
			}
		})
		ns = append(ns, res.NsPerOp())
		allocs = res.AllocsPerOp()
	}
	sort.Slice(ns, func(i, j int) bool { return ns[i] < ns[j] })
	fmt.Printf("time %s\t%d ns, %d allocs\n", name, ns[2], allocs)
}

func main() {
	show("modifier that changes the value $ refers to", func() any {
		data := map[string]any{"n": int64(1), "a": []any{int64(5), int64(5), int64(5)}}
		return jp.MustParseString("$.a[?($.n > 0)]").MustModify(data, func(e any) (any, bool) {
			data["n"] = data["n"].(int64) - 1
			return e.(int64) + 10, true
		})
	})
	show("the example of the text, Modify", modify("$.a[?(@ <= $.a[0])]", `{"a":[3,5,2,7]}`, false, add))
	_, _, _, _, _ = sweep, bench, locs, kd{}, double
	_ = gen.Int(0)
}
