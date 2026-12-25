package main

import (
	"fmt"
	"sort"
	"strings"

	"github.com/ohler55/ojg/gen"
	"github.com/ohler55/ojg/jp"
	"github.com/ohler55/ojg/sen"
)

// node is an ordered Keyed that records its writes.
type node struct {
	keys []string
	m    map[string]any
	log  []string
}

func (n *node) ValueForKey(k string) (any, bool) { v, has := n.m[k]; return v, has }
func (n *node) SetValueForKey(k string, v any) {
	n.log = append(n.log, k)
	if _, has := n.m[k]; !has {
		n.keys = append(n.keys, k)
	}
	n.m[k] = v
}
func (n *node) RemoveValueForKey(k string) {
	delete(n.m, k)
	for i, x := range n.keys {
		if x == k {
			n.keys = append(append([]string{}, n.keys[:i]...), n.keys[i+1:]...)
			return
		}
	}
}
func (n *node) Keys() []string { return n.keys }

// both is Keyed and Indexed.
type both struct{ *node }

func (b both) Size() int                  { return len(b.keys) }
func (b both) ValueAtIndex(i int) any     { return b.m[b.keys[i]] }
func (b both) SetValueAtIndex(i int, v any) { b.log = append(b.log, fmt.Sprint(i)); b.m[b.keys[i]] = v }

// mapKeyed is a map type with the methods of Keyed.
type mapKeyed map[string]any

func (m mapKeyed) ValueForKey(k string) (any, bool) { v, has := m[k]; return v, has }
func (m mapKeyed) SetValueForKey(k string, v any)   { m[k] = v }
func (m mapKeyed) RemoveValueForKey(k string)       { delete(m, k) }
func (m mapKeyed) Keys() []string {
	ks := []string{}
	for k := range m {
		ks = append(ks, k)
	}
	sort.Sort(sort.Reverse(sort.StringSlice(ks)))
	return ks
}

// pairs is a slice type with the methods of Keyed.
type pair struct {
	K string
	V any
}
type pairs []pair

func (p pairs) ValueForKey(k string) (any, bool) {
	for _, x := range p {
		if x.K == k {
			return x.V, true
		}
	}
	return nil, false
}
func (p pairs) SetValueForKey(k string, v any) {
	for i := range p {
		if p[i].K == k {
			p[i].V = v
		}
	}
}
func (p pairs) RemoveValueForKey(string) {}
func (p pairs) Keys() []string {
	ks := []string{}
	for _, x := range p {
		ks = append(ks, x.K)
	}
	return ks
}

func mk(kv ...any) *node {
	n := &node{m: map[string]any{}}
	for i := 0; i < len(kv); i += 2 {
		n.keys = append(n.keys, kv[i].(string))
		n.m[kv[i].(string)] = kv[i+1]
	}
	return n
}

func show(v any) string {
	switch t := v.(type) {
	case *node:
		s := []string{}
		for _, k := range t.keys {
			s = append(s, k+":"+show(t.m[k]))
		}
		out := "K{" + strings.Join(s, " ") + "}"
		if 0 < len(t.log) {
			out += "w" + strings.Join(t.log, ",")
		}
		return out
	case both:
		return "B" + show(t.node)
	case mapKeyed:
		return "M" + show(map[string]any(t))
	case pairs:
		return fmt.Sprintf("P%v", []pair(t))
	case map[string]any:
		ks := []string{}
		for k := range t {
			ks = append(ks, k)
		}
		sort.Strings(ks)
		s := []string{}
		for _, k := range ks {
			s = append(s, k+":"+show(t[k]))
		}
		return "{" + strings.Join(s, " ") + "}"
	case []any:
		s := []string{}
		for _, x := range t {
			s = append(s, show(x))
		}
		return "[" + strings.Join(s, " ") + "]"
	}
	return strings.TrimSpace(sen.String(v))
}

func run(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s\tpanic: %v\n", name, r)
		}
	}()
	fmt.Printf("%s\t%s\n", name, show(f()))
}

func add(v any) (any, bool) {
	if i, ok := v.(int); ok {
		return i + 10, true
	}
	return v, false
}

func main() {
	x := jp.MustParseString
	nested := func() any { return mk("a", mk("x", 1, "y", 5), "b", mk("x", 2, "y", 6), "c", mk("x", 1, "y", 7)) }
	mods := map[string]func(any) (any, bool){
		"add": add,
		"nil": func(any) (any, bool) { return nil, true },
		"no":  func(v any) (any, bool) { return 99, false },
	}
	flat := func() any { return mk("b", 1, "a", 2, "c", 3) }
	datas := []struct {
		n string
		f func() any
	}{
		{"keyed", flat},
		{"empty keyed", func() any { return mk() }},
		{"keyed with nil", func() any { return mk("b", nil, "a", 2, "c", 3) }},
		{"map[string]any", func() any { return map[string]any{"b": 1, "a": 2, "c": 3} }},
		{"[]any", func() any { return []any{1, 2, 3} }},
		{"keyed+indexed", func() any { return both{flat().(*node)} }},
		{"map type keyed", func() any { return mapKeyed{"b": 1, "a": 2, "c": 3} }},
		{"slice type keyed", func() any { return pairs{{"b", 1}, {"a", 2}, {"c", 3}} }},
	}
	for _, d := range datas {
		for _, p := range []string{"$[?(@ >= 2)]", "$[?(@ < 3)]", "$[?(@ > 9)]", "$[*]", "$[?(@ >= $.b)]"} {
			for _, m := range []string{"add", "nil", "no"} {
				run(fmt.Sprintf("Modify %s %s %s", d.n, p, m), func() any { return x(p).MustModify(d.f(), mods[m]) })
				if m == "add" {
					run(fmt.Sprintf("ModifyOne %s %s", d.n, p), func() any { return x(p).MustModifyOne(d.f(), mods[m]) })
				}
			}
		}
	}
	for _, p := range []string{"$[?(@.x == 1)]", "$[?(@.x == 1)].y", "$[?(@.x == 1)].x", "$[?(@.x == 1)]['x','y']", "$[?(@.x == 1)][*]", "$[?(@.x == $.a.x)].y", "$..[?(@ == 1)]", "$.*[?(@ == 1)]"} {
		run("Get "+p, func() any { return x(p).Get(nested()) })
		run("Modify nested "+p, func() any { return x(p).MustModify(nested(), add) })
		run("Remove nested "+p, func() any { return x(p).MustRemove(nested()) })
		run("RemoveOne nested "+p, func() any { return x(p).MustRemoveOne(nested()) })
	}
	run("Remove map children", func() any {
		return x("$[?(@.x == 1)].y").MustRemove(mk("a", map[string]any{"x": 1, "y": 2}, "b", map[string]any{"x": 2, "y": 2}))
	})
	run("Remove list elements", func() any {
		return x("$[?(@[0] == 1)][0]").MustRemove(mk("a", []any{1, 2}, "b", []any{2, 3}))
	})
	run("RemoveOne list elements", func() any {
		return x("$[?(@[0] == 1)][0]").MustRemoveOne(mk("a", []any{1, 2}, "b", []any{1, 3}))
	})
	run("RemoveOne map type keyed", func() any {
		return x("$[?(@.x == 1)].y").MustRemoveOne(mapKeyed{"a": map[string]any{"x": 1, "y": 2}, "b": map[string]any{"x": 1, "y": 2}})
	})
	big := mk()
	for i := 0; i < 20; i++ {
		k := fmt.Sprintf("k%d", i)
		big.keys = append(big.keys, k)
		big.m[k] = i
	}
	run("20 elements", func() any { return x("$[?(@ > 9)]").MustModify(big, add) })
	run("gen.Object", func() any {
		return x("$[?(@ > 1)]").MustModify(gen.Object{"a": gen.Int(1), "b": gen.Int(2)}, func(v any) (any, bool) { return gen.Int(9), true })
	})
	// Modify against Locate on generated data.
	diff := 0
	for i := 0; i < 5000; i++ {
		a, b, c, k := i%7, i/7%7, i/49%7, i/343%7
		for _, op := range []string{"==", "<=", ">"} {
			for _, r := range []string{fmt.Sprint(k), "$.b"} {
				e := x(fmt.Sprintf("$[?(@ %s %s)]", op, r))
				d := mk("b", a, "a", b, "c", c)
				want := map[string]bool{}
				for _, l := range e.Locate(d, 0) {
					want[string(l[len(l)-1].(jp.Child))] = true
				}
				e.MustModify(d, func(v any) (any, bool) { return v.(int) + 10, true })
				for _, key := range d.keys {
					if want[key] != (10 <= d.m[key].(int)) {
						diff++
						break
					}
				}
			}
		}
	}
	fmt.Printf("generated: differ from Locate\t%d of 30000\n", diff)
}
