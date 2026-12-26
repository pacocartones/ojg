package main

import (
	"fmt"
	"math/rand"
	"sort"

	"github.com/ohler55/ojg"
	"github.com/ohler55/ojg/alt"
	"github.com/ohler55/ojg/gen"
	"github.com/ohler55/ojg/jp"
	"github.com/ohler55/ojg/oj"
	"github.com/ohler55/ojg/pretty"
	"github.com/ohler55/ojg/sen"
)

type object map[string]any
type color string
type point struct{ X, Y int }

// keyed is a Go map with the methods of jp.Keyed.
type keyed map[string]any

func (m keyed) ValueForKey(k string) (any, bool)   { v, has := m[k]; return v, has }
func (m keyed) SetValueForKey(k string, value any) { m[k] = value }
func (m keyed) RemoveValueForKey(k string)         { delete(m, k) }
func (m keyed) Keys() (keys []string) {
	for k := range m {
		keys = append(keys, k)
	}
	return
}

func safe(f func() any) (s string) {
	defer func() {
		if r := recover(); r != nil {
			s = fmt.Sprintf("PANIC %v", r)
		}
	}()
	return pretty.SEN(f())
}

func main() {
	setNil := func(any) (any, bool) { return nil, true }
	var none *point
	mods := []struct {
		name string
		f    func(any) (any, bool)
	}{
		{"nil", setNil},
		{"nil, not changed", func(any) (any, bool) { return nil, false }},
		{"typed nil", func(any) (any, bool) { return none, true }},
		{"9", func(any) (any, bool) { return 9, true }},
		{"nil for 2 only", func(v any) (any, bool) {
			if alt.Int(v) == 2 {
				return nil, true
			}
			return v, false
		}},
	}
	one, two, three := 1, 2, 3
	datas := []struct {
		name string
		f    func() any
	}{
		{"map[string]any", func() any { return map[string]any{"a": 1, "b": 2, "c": 3} }},
		{"map with a null", func() any { return map[string]any{"a": nil, "b": 2, "c": 3} }},
		{"empty map", func() any { return map[string]any{} }},
		{"nil map", func() any { return map[string]any(nil) }},
		{"named map", func() any { return object{"a": 1, "b": 2, "c": 3} }},
		{"Keyed map", func() any { return keyed{"a": 1, "b": 2, "c": 3} }},
		{"gen.Object", func() any { return gen.Object{"a": gen.Int(1), "b": gen.Int(2), "c": gen.Int(3)} }},
		{"map[string]int", func() any { return map[string]int{"a": 1, "b": 2, "c": 3} }},
		{"map[string]string", func() any { return map[string]string{"a": "1", "b": "2", "c": "3"} }},
		{"map[string]*int", func() any { return map[string]*int{"a": &one, "b": &two, "c": &three} }},
		{"map[string][]any", func() any { return map[string][]any{"a": {1}, "b": {2}} }},
		{"map[string]point", func() any { return map[string]point{"a": {1, 2}, "b": {3, 4}} }},
		{"map[color]any", func() any { return map[color]any{"a": 1, "b": 2, "c": 3} }},
		{"map[int]any", func() any { return map[int]any{1: 1, 2: 2} }},
		{"[]any", func() any { return []any{1, 2, 3} }},
		{"[]int", func() any { return []int{1, 2, 3} }},
		{"[]map[string]any", func() any { return []map[string]any{{"a": 1}, {"a": 2}} }},
		{"gen.Array", func() any { return gen.Array{gen.Int(1), gen.Int(2), gen.Int(3)} }},
	}
	paths := []string{"$[?(@ > 1)]", "$[?(@ == null)]", "$[?(@ != 1)]", "$[*]", "$.b", "$['a','b']", "$..[?(@ > 1)]"}
	for _, d := range datas {
		for _, p := range paths {
			for _, m := range mods {
				x := jp.MustParseString(p)
				fmt.Printf("%s, %s, to %s\t%s | one %s\n", d.name, p, m.name,
					safe(func() any { return x.MustModify(d.f(), m.f) }),
					safe(func() any { return x.MustModifyOne(d.f(), m.f) }))
			}
		}
	}
	// Remove uses modify for the path before the last fragment.
	for _, src := range []string{
		"{a:{x:1 y:2} b:{x:2 y:3} c:null}", "{a:{x:1} b:{x:1}}", "{p:{a:[1 2] b:[1 3]}}", "[{x:1 y:2}{x:2 y:3}]",
	} {
		for _, p := range []string{
			"$[?(@.x == 1)]", "$[?(@.x == 1)].x", "$[?(@.x == 1)].y", "$[?(@.x == 1)]['x','y']", "$[?(@.x == 1)][*]", "$[*].x",
			"$.p[?(@[0] == 1)][0]", "$.p[?(@[0] == 1)][?(@ > 0)]", "$[?(@.x > 0)][?(@ > 1)]",
		} {
			x := jp.MustParseString(p)
			fmt.Printf("Remove %s from %s\t%s | one %s\n", p, src,
				safe(func() any { return x.MustRemove(sen.MustParse([]byte(src))) }),
				safe(func() any { return x.MustRemoveOne(sen.MustParse([]byte(src))) }))
		}
	}
	for _, p := range []string{"$[?(@.x == 1)].x", "$[?(@.x == 1)]", "$[*].x"} {
		x := jp.MustParseString(p)
		fmt.Printf("Remove %s from typed maps\t%s\n", p, safe(func() any {
			return x.MustRemove(map[string]map[string]any{"a": {"x": 1, "y": 2}, "b": {"x": 2}})
		}))
	}
	// As a user meets it: parsed text, changed, written again.
	doc := `{"users":{"ann":{"age":30,"mail":"a@x"},"bob":{"age":12,"mail":"b@x"}},"limit":18}`
	for _, p := range []string{"$.users[?(@.age < $.limit)]", "$.users.bob", "$.users[*]", "$.users[?(@.age < 18)].mail", "$.users.ann[?(@ == 'a@x')]"} {
		v := oj.MustParseString(doc)
		x := jp.MustParseString(p)
		r, err := x.Modify(v, setNil)
		fmt.Printf("document, %s\t%s err=%v\n", p, oj.JSON(r, &ojg.Options{Sort: true}), err)
	}
	big := map[string]any{}
	for i := 0; i < 20; i++ {
		big[fmt.Sprintf("k%02d", i)] = i
	}
	fmt.Printf("20 keys\t%s\n", oj.JSON(jp.MustParseString("$[?(@ >= 10)]").MustModify(big, setNil), &ojg.Options{Sort: true}))
	// Generated: the filter must do what a child with the name of each match does.
	r := rand.New(rand.NewSource(1))
	diff := 0
	for i := 0; i < 20000; i++ {
		a, b := map[string]any{}, map[string]any{}
		for n := r.Intn(8); 0 < n; n-- {
			k, v := string(rune('a'+r.Intn(10))), r.Intn(6)
			a[k], b[k] = v, v
		}
		min := r.Intn(6)
		x := jp.MustParseString(fmt.Sprintf("$[?(@ >= %d)]", min))
		var keys []string
		for k, v := range b {
			if min <= v.(int) {
				keys = append(keys, k)
			}
		}
		sort.Strings(keys)
		x.MustModify(a, setNil)
		for _, k := range keys {
			jp.C(k).MustModify(b, setNil)
		}
		if oj.JSON(a, &ojg.Options{Sort: true}) != oj.JSON(b, &ojg.Options{Sort: true}) {
			diff++
		}
	}
	fmt.Printf("20000 generated maps, filter against child: differ\t%d\n", diff)
}
