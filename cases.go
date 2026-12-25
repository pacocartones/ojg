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
	const same = `{"a":[2,3,2],"x":2}`
	show("everyday: no $", modify("$.a[?(@ == 2)]", same, false, add))
	show("everyday: $ outside the array", modify("$.a[?(@ == $.x)]", same, false, add))
	show("everyday: ModifyOne, $ outside", modify("$.a[?(@ == $.x)]", same, true, add))
	show("everyday: no match", modify("$.a[?(@ == 9)]", same, false, add))
	show("everyday: filter then a child", modify("$.a[?(@.v == $.a[0].v)].v", `{"a":[{"v":2},{"v":3},{"v":2}]}`, false, add))
	show("empty array", modify("$.a[?(@ == $.x)]", `{"a":[],"x":2}`, false, add))
	show("empty object", modify("$.a[?(@ == $.x)]", `{"a":{},"x":2}`, false, add))
	show("null", modify("$.a[?(@ == $.x)]", `{"a":null,"x":2}`, false, add))
	show("modifier that changes nothing", modify("$.a[?(@ == $.a[0])]", same, false, func(e any) (any, bool) { return e, false }))

	show("equal to the first: Locate", func() any { return locs("$.a[?(@ == $.a[0])]", same) })
	show("equal to the first", modify("$.a[?(@ == $.a[0])]", same, false, add))
	show("equal to the first, ModifyOne", modify("$.a[?(@ == $.a[0])]", same, true, add))
	show("equal to the last", modify("$.a[?(@ == $.a[-1])]", same, false, add))
	show("not more than the first", modify("$.a[?(@ <= $.a[0])]", `{"a":[3,5,2,7]}`, false, add))
	show("below the first, which is no match", modify("$.a[?(@ < $.a[0])]", `{"a":[3,5,2,1]}`, false, add))
	show("more than the first, one is raised to it", modify("$.a[?(@ >= $.a[0])]", `{"a":[3,5,4,1]}`, false, add))
	show("maps changed in place", modify("$.a[?(@.v == $.a[0].v)]", `{"a":[{"v":2},{"v":3},{"v":2}]}`, false, double))
	show("root is the array", modify("$[?(@ == $[0])]", `[2,3,2]`, false, add))
	show("root is an object", modify("$[?(@ == $.p)]", `{"p":2,"q":3,"r":2}`, false, add))
	show("20 matches", modify("$[?(@ == $[0])]", `[2,2,2,2,2,2,2,2,2,2,2,2,2,2,2,2,2,2,2,2]`, false, add))
	show("nested filter with $", modify("$.a[?(@[?(@ == $.a[0][0])])]", `{"a":[[1,2],[1,3],[4]]}`, false, func(e any) (any, bool) { return []any{int64(0)}, true }))
	show("typed slice", func() any {
		return jp.MustParseString("$[?(@ == $[0])]").MustModify([]int{2, 3, 2}, add)
	})
	show("typed map", func() any {
		return jp.MustParseString("$[?(@ == $.p)]").MustModify(map[string]int{"p": 2, "q": 3, "r": 2}, add)
	})
	show("gen.Array", func() any {
		return jp.MustParseString("$[?(@ == $[0])]").MustModify(gen.Array{gen.Int(2), gen.Int(3), gen.Int(2)}, add)
	})
	show("gen.Object", func() any {
		return jp.MustParseString("$[?(@ == $.p)]").MustModify(gen.Object{"p": gen.Int(2), "q": gen.Int(3), "r": gen.Int(2)}, add)
	})
	show("same map twice in the array, no $", func() any {
		m := map[string]any{"v": int64(2)}
		return jp.MustParseString("$[?(@.v < 4)]").MustModify([]any{m, m}, double)
	})
	show("modifier that changes a later element, no $", func() any {
		a := []any{int64(2), int64(2)}
		return jp.MustParseString("$[?(@ == 2)]").MustModify(a, func(e any) (any, bool) {
			a[1] = int64(50)
			return e.(int64) + 10, true
		})
	})
	show("modifier that panics", modify("$.a[?(@ == $.a[0])]", same, false, func(e any) (any, bool) { panic("no") }))

	remove := func(path, doc string, one bool) func() any {
		return func() any {
			if one {
				return jp.MustParseString(path).MustRemoveOne(oj.MustParseString(doc))
			}
			return jp.MustParseString(path).MustRemove(oj.MustParseString(doc))
		}
	}
	const vs = `[{"v":2},{"v":3},{"v":2}]`
	show("Remove a child after a filter", remove("$[?(@.v == $[0].v)].v", vs, false))
	show("RemoveOne of a child after a filter", remove("$[?(@.v == $[0].v)].v", vs, true))
	show("Remove a child after a filter with no $", remove("$[?(@.v == 2)].v", vs, false))
	show("Remove an index after a filter", remove("$[?(@[0] == $[0][0])][0]", `[[2,3],[4],[2,5]]`, false))
	show("Remove with a final filter", remove("$[?(@.v == $[0].v)]", vs, false))
	show("RemoveOne of a child, Keyed elements, no $", func() any {
		a, b := &kd{keys: []string{"v"}, m: map[string]any{"v": 2}}, &kd{keys: []string{"v"}, m: map[string]any{"v": 2}}
		jp.MustParseString("$[?(@.v == 2)].v").MustRemoveOne([]any{a, b})
		return []any{a.m, b.m}
	})

	const two = `{"a":[[2,3],[2,2]]}`
	show("two arrays, first is the reference: Modify", modify("$.a[*][?(@ == $.a[0][0])]", two, false, add))
	show("two arrays, last is the reference: Locate", func() any { return locs("$.a[*][?(@ == $.a[1][0])]", two) })
	show("two arrays, last is the reference: Modify", modify("$.a[*][?(@ == $.a[1][0])]", two, false, add))
	show("two arrays, first is the reference: Remove", remove("$.a[*][?(@ == $.a[0][0])]", `{"a":[[2,3],[2,3]]}`, false))
	show("descent: Modify", modify("$..[?(@ == $[0][0])]", `[[2],2]`, false, add))
	const twov = `{"a":[[{"v":2},{"v":3}],[{"v":2}]]}`
	for _, ref := range []string{"0", "1"} {
		path := "$.a[*][?(@.v == $.a[" + ref + "][0].v)].v"
		show("two arrays, reference in "+ref+": Set of a child", func() any {
			data := oj.MustParseString(twov)
			jp.MustParseString(path).MustSet(data, 9)
			return data
		})
		show("two arrays, reference in "+ref+": Del of a child", func() any {
			data := oj.MustParseString(twov)
			jp.MustParseString(path).MustDel(data)
			return data
		})
	}
	show("one array: Set of a child", func() any {
		data := oj.MustParseString(`{"a":[{"v":2},{"v":3},{"v":2}]}`)
		jp.MustParseString("$.a[?(@.v == $.a[0].v)].v").MustSet(data, 9)
		return data
	})
	show("one array: Del of a child", func() any {
		data := oj.MustParseString(`{"a":[{"v":2},{"v":3},{"v":2}]}`)
		jp.MustParseString("$.a[?(@.v == $.a[0].v)].v").MustDel(data)
		return data
	})

	// Other gaps of the same branch, not part of the change.
	show("idea: Keyed, Modify", func() any {
		k := &kd{keys: []string{"p", "q"}, m: map[string]any{"p": 2, "q": 3}}
		jp.MustParseString("$[?(@ == 2)]").MustModify(k, add)
		return k.m
	})
	show("idea: Keyed, Get", func() any {
		k := &kd{keys: []string{"p", "q"}, m: map[string]any{"p": 2, "q": 3}}
		return jp.MustParseString("$[?(@ == 2)]").Get(k)
	})
	null := func(any) (any, bool) { return nil, true }
	show("idea: modified to nil, filter on a map", modify("$[?(@ == 2)]", `{"p":2,"q":3}`, false, null))
	show("idea: modified to nil, wildcard on a map", modify("$[*]", `{"p":2,"q":3}`, false, null))
	show("idea: modified to nil, filter on an array", modify("$[?(@ == 2)]", `[2,3]`, false, null))
	show("idea: pointer to a slice, Modify", func() any {
		return jp.MustParseString("$[?(@ == 2)]").MustModify(&[]int{2, 3}, add)
	})

	flat := []string{"$.a[?(@ == $.a[0])]", "$.a[?(@ <= $.a[0])]", "$.a[?(@ >= $.a[1])]", "$.a[?(@ == $.x)]", "$.a[?(@ != $.a[-1])]", "$.a[?(@ < 2)]"}
	show("sweep: one array", func() any { return sweep(flat, false) })
	show("sweep: several arrays", func() any {
		return sweep([]string{"$.a[*][?(@ == $.a[0][0])]", "$.a[*][?(@ == $.x)]", "$.a[*][?(@ == $.a[-1][0])]"}, true)
	})

	show("shared list twice, Remove an index after a filter with no $", func() any {
		l := []any{1, 2, 3}
		return jp.MustParseString("$[?(@[0] == 1)][0]").MustRemove([]any{l, l})
	})
	show("shared map twice, Remove a child after a filter with no $", func() any {
		m := map[string]any{"v": 1, "w": 2}
		return jp.MustParseString("$[?(@.v == 1)].v").MustRemove([]any{m, m})
	})
	show("shared map twice, final filter, Modify", func() any {
		m := map[string]any{"v": int64(2)}
		return jp.MustParseString("$[?(@.v < 4)]").MustModify([]any{m, m}, double)
	})
	show("shared map twice, filter then a child, Modify", func() any {
		m := map[string]any{"v": int64(2)}
		return jp.MustParseString("$[?(@.v < 4)].v").MustModify([]any{m, m}, add)
	})
	show("shared map twice, wildcard, Modify", func() any {
		m := map[string]any{"v": int64(2)}
		return jp.MustParseString("$[*]").MustModify([]any{m, m}, double)
	})
	show("ModifyOne, the first match is declined", func() any {
		n := 0
		return jp.MustParseString("$[?(@ == $[0])]").MustModifyOne([]any{2, 3, 2}, func(e any) (any, bool) {
			n++
			return n * 100, n == 2
		})
	})

	// review-143
	show("Set through a wildcard shares the value, then Modify with no $", func() any {
		data := oj.MustParseString(`{"a":[1,2]}`)
		jp.MustParseString("$.a[*]").MustSet(data, map[string]any{"v": int64(2)})
		return jp.MustParseString("$.a[?(@.v == 2)]").MustModify(data, double)
	})
	show("shared map twice, filter with $, Modify", func() any {
		m := map[string]any{"v": int64(2)}
		return jp.MustParseString("$.a[?(@.v == $.k)]").MustModify(map[string]any{"a": []any{m, m}, "k": 2}, double)
	})
	show("shared map twice, filter with $, Remove a child", func() any {
		m := map[string]any{"v": 1, "w": 2}
		return jp.MustParseString("$.a[?(@.v == $.k)].v").MustRemove(map[string]any{"a": []any{m, m}, "k": 1})
	})
	show("shared list twice, filter with $, Remove an index", func() any {
		l := []any{1, 2, 3}
		return jp.MustParseString("$.a[?(@[0] == $.k)][0]").MustRemove(map[string]any{"a": []any{l, l}, "k": 1})
	})
	show("shared list twice, wildcard, Remove an index", func() any {
		l := []any{1, 2, 3}
		return jp.MustParseString("$[*][0]").MustRemove([]any{l, l})
	})
	show("modifier that changes a later element, with $", func() any {
		a := []any{int64(2), int64(2)}
		return jp.MustParseString("$.a[?(@ == $.k)]").MustModify(map[string]any{"a": a, "k": 2}, func(e any) (any, bool) {
			a[1] = int64(50)
			return e.(int64) + 10, true
		})
	})
	show("$ only in a string", modify("$[?(@.s == '$[0]')]", `[{"s":"$[0]"},{"s":"b"}]`, false, func(any) (any, bool) { return 0, true }))
	show("$ on the left, in length()", modify("$[?(length($[0]) == length(@))]", `["ab","c","de"]`, false, func(any) (any, bool) { return "xyz", true }))
	show("$ in count()", modify("$[?(@ < count($[?(@ < 3)]))]", `[0,1,2,5]`, false, add))
	show("$ in value()", modify("$[?(@ == value($[0]))]", `[2,3,2]`, false, add))
	show("$ alone, exists", modify("$[?($[1])]", `[2,3,2]`, false, func(any) (any, bool) { return nil, true }))
	show("$ in the second half of &&", modify("$[?(@ > 1 && @ == $[0])]", `[2,3,2]`, false, add))
	show("built, not parsed", func() any {
		x := jp.R().Filter(jp.Eq(jp.Get(jp.A()), jp.Get(jp.R().N(0))))
		return x.MustModify([]any{2, 3, 2}, add)
	})
	show("$ in a filter of a union", modify("$[?(@[?(@ == $[0][0]), 5])]", `[[2],[3],[2]]`, false, func(any) (any, bool) { return 0, true }))
	_ = bench
}
