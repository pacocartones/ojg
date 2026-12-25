# Cases of review-177 for ojg-KM1: real Keyed types, and variants of the fix. Prints «case<TAB>result».
OJG=$PWD
OLD=3ef8231de72a19039ae9d7c4a3fdd0eb862f5a2b
git cat-file -e $OLD 2>/dev/null || git fetch -q --no-tags origin $OLD
W=$(mktemp -d)
cat > $W/main.go <<'G'
package main

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/ohler55/ojg/jp"
	"gopkg.in/yaml.v3"
)

// Node is the type of issue 156, as its author wrote it.
type Node struct{ data map[string]any }

func (n *Node) ValueForKey(key string) (any, bool) {
	if value, has := n.data[key]; has {
		return value, true
	}
	return nil, false
}
func (n *Node) SetValueForKey(key string, value any) { n.data[key] = value }
func (n *Node) RemoveValueForKey(key string)         { delete(n.data, key) }
func (n *Node) Keys() []string {
	keys := []string{}
	for k := range n.data {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// Y wraps a mapping of a real yaml.Node and gives a new wrapper for each inner mapping.
type Y struct{ n *yaml.Node }

func wrap(n *yaml.Node) any {
	switch n.Kind {
	case yaml.MappingNode:
		return &Y{n}
	default:
		var v any
		_ = n.Decode(&v)
		return v
	}
}
func (y *Y) at(k string) int {
	for i := 0; i < len(y.n.Content); i += 2 {
		if y.n.Content[i].Value == k {
			return i
		}
	}
	return -1
}
func (y *Y) ValueForKey(k string) (any, bool) {
	if i := y.at(k); 0 <= i {
		return wrap(y.n.Content[i+1]), true
	}
	return nil, false
}
func (y *Y) SetValueForKey(k string, v any) {
	i := y.at(k)
	if i < 0 {
		return
	}
	if w, ok := v.(*Y); ok {
		y.n.Content[i+1] = w.n
		return
	}
	old := y.n.Content[i+1]
	n := &yaml.Node{}
	_ = n.Encode(v)
	n.LineComment, n.HeadComment = old.LineComment, old.HeadComment
	y.n.Content[i+1] = n
}
func (y *Y) RemoveValueForKey(k string) {
	if i := y.at(k); 0 <= i {
		y.n.Content = append(y.n.Content[:i], y.n.Content[i+2:]...)
	}
}
func (y *Y) Keys() (ks []string) {
	for i := 0; i < len(y.n.Content); i += 2 {
		ks = append(ks, y.n.Content[i].Value)
	}
	return
}

// M is a map with Keys in the order of range. H is a map that hides and folds keys, and counts its writes.
type M map[string]any

func (m M) ValueForKey(k string) (any, bool) { v, has := m[k]; return v, has }
func (m M) SetValueForKey(k string, v any)   { m[k] = v }
func (m M) RemoveValueForKey(k string)       { delete(m, k) }
func (m M) Keys() (ks []string) {
	for k := range m {
		ks = append(ks, k)
	}
	return
}

type H map[string]any

func (m H) ValueForKey(k string) (any, bool) { v, has := m[k]; return v, has }
func (m H) SetValueForKey(k string, v any)   { m[k] = v; m["_writes"] = m["_writes"].(int) + 1 }
func (m H) RemoveValueForKey(k string)       { delete(m, k) }
func (m H) Keys() (ks []string) {
	for k := range m {
		if k[0] != '_' {
			ks = append(ks, k)
		}
	}
	sort.Strings(ks)
	return
}

// own gives its own slice of keys, in the order of the document.
type own struct {
	ks []string
	m  map[string]any
}

func (o *own) ValueForKey(k string) (any, bool) { v, has := o.m[k]; return v, has }
func (o *own) SetValueForKey(k string, v any)   { o.m[k] = v }
func (o *own) RemoveValueForKey(k string)       { delete(o.m, k) }
func (o *own) Keys() []string                   { return o.ks }

func add(v any) (any, bool) { return v.(int) + 10, true }
func null(any) (any, bool)  { return nil, true }

func show(v any) string {
	switch t := v.(type) {
	case *Node:
		return "Node" + show(t.data)
	case *Y:
		b, _ := yaml.Marshal(t.n)
		return fmt.Sprintf("%q", string(b))
	case M:
		return show(map[string]any(t))
	case H:
		return show(map[string]any(t))
	case *own:
		return fmt.Sprint(t.ks) + show(t.m)
	case map[string]any:
		ks := []string{}
		for k := range t {
			ks = append(ks, k)
		}
		sort.Strings(ks)
		s := ""
		for _, k := range ks {
			s += k + ":" + show(t[k]) + " "
		}
		return "{" + strings.TrimSpace(s) + "}"
	}
	return fmt.Sprint(v)
}

func main() {
	name := os.Args[1]
	run := func(what string, f func() any) {
		defer func() {
			if r := recover(); r != nil {
				fmt.Printf("%s: %s\tpanicked: %v\n", name, what, r)
			}
		}()
		fmt.Printf("%s: %s\t%s\n", name, what, show(f()))
	}
	// The results of 200 calls, as Keys can have another order in each.
	many := func(what string, f func() any) {
		seen := map[string]bool{}
		for i := 0; i < 200; i++ {
			seen[show(f())] = true
		}
		out := []string{}
		for k := range seen {
			out = append(out, k)
		}
		sort.Strings(out)
		fmt.Printf("%s: %s, 200 calls\t%s\n", name, what, strings.Join(out, " or "))
	}
	x := jp.MustParseString
	issue := func() any {
		return &Node{map[string]any{
			"a": &Node{map[string]any{"x": 1, "y": 2, "z": 3}},
			"b": &Node{map[string]any{"x": 4, "y": 5, "z": 6}},
		}}
	}
	run("issue 156, Modify $.*[?(@ > 2)]", func() any { return x("$.*[?(@ > 2)]").MustModify(issue(), add) })
	run("issue 156, ModifyOne $.a[?(@ > 1)]", func() any { return x("$.a[?(@ > 1)]").MustModifyOne(issue(), add) })
	run("issue 156, Modify $.a[?(@ > $.a.x)]", func() any { return x("$.a[?(@ > $.a.x)]").MustModify(issue(), add) })
	run("issue 156, Remove $[?(@.x == 1)].z", func() any { return x("$[?(@.x == 1)].z").MustRemove(issue()) })
	run("issue 156, RemoveOne $[?(@.x > 0)].z", func() any { return x("$[?(@.x > 0)].z").MustRemoveOne(issue()) })

	doc := func() any {
		var n yaml.Node
		if err := yaml.Unmarshal([]byte("# top\nweb: # the web\n  port: 80 # http\n  kind: a\ndb:\n  port: 90 # sql\n  kind: b\napi:\n  port: 95\n  kind: a\n"), &n); err != nil {
			panic(err)
		}
		return &Y{n.Content[0]}
	}
	run("yaml.Node, Modify $.web[?(@ == 80)]", func() any { return x("$.web[?(@ == 80)]").MustModify(doc(), add) })
	run("yaml.Node, Modify $.*[?(@ > 85)]", func() any { return x("$.*[?(@ > 85)]").MustModify(doc(), add) })
	run("yaml.Node, Remove $[?(@.kind == 'a')].port", func() any { return x("$[?(@.kind == 'a')].port").MustRemove(doc()) })
	run("yaml.Node, RemoveOne $[?(@.kind == 'a')].port", func() any { return x("$[?(@.kind == 'a')].port").MustRemoveOne(doc()) })
	run("yaml.Node, Remove $[?(@.kind == 'a')]['port','kind']", func() any { return x("$[?(@.kind == 'a')]['port','kind']").MustRemove(doc()) })
	run("yaml.Node, ModifyOne $[?(@.kind == 'a')] to 0", func() any {
		return x("$[?(@.kind == 'a')]").MustModifyOne(doc(), func(any) (any, bool) { return 0, true })
	})

	m := func() any { return M{"c": 3, "a": 1, "b": 2, "d": 4} }
	many("map kind, ModifyOne $[?(@ > 1)]", func() any { return x("$[?(@ > 1)]").MustModifyOne(m(), add) })
	many("map kind, ModifyOne $[*]", func() any { return x("$[*]").MustModifyOne(m(), add) })
	many("map kind, RemoveOne $[?(@.x == 1)].y", func() any {
		return x("$[?(@.x == 1)].y").MustRemoveOne(M{"a": map[string]any{"x": 1, "y": 1}, "b": map[string]any{"x": 1, "y": 1}})
	})
	run("map kind, Modify to nil", func() any { return x("$[?(@ > 1)]").MustModify(m(), null) })
	run("map kind, Modify $[*] to nil", func() any { return x("$[*]").MustModify(m(), null) })
	h := func() any { return H{"a": 1, "b": 2, "_writes": 0} }
	run("map kind with a hidden key, Get $[?(@ >= 0)]", func() any { return x("$[?(@ >= 0)]").Get(h()) })
	run("map kind with a hidden key, Modify $[?(@ >= 0)]", func() any { return x("$[?(@ >= 0)]").MustModify(h(), add) })
	run("own keys, ModifyOne $[?(@ > 1)]", func() any {
		return x("$[?(@ > 1)]").MustModifyOne(&own{[]string{"c", "a", "b"}, map[string]any{"a": 1, "b": 2, "c": 3}}, add)
	})
	run("map[string]any, Modify", func() any { return x("$[?(@ > 1)]").MustModify(map[string]any{"a": 1, "b": 2}, add) })
	run("map[string]any, no match", func() any { return x("$[?(@ > 1)]").MustModify(map[string]any{"a": 1}, add) })
	uo(run, many)
	diff := 0
	for i := 0; i < 5000; i++ {
		a, b, c, k := i%7, i/7%7, i/49%7, i/343%7
		for _, op := range []string{"==", "<=", ">"} {
			for _, r := range []string{fmt.Sprint(k), "$.b"} {
				e := x(fmt.Sprintf("$[?(@ %s %s)]", op, r))
				d := &own{[]string{"b", "a", "c"}, map[string]any{"b": a, "a": b, "c": c}}
				want := map[string]bool{}
				for _, l := range e.Locate(d, 0) {
					want[string(l[len(l)-1].(jp.Child))] = true
				}
				e.MustModify(d, add)
				for _, key := range d.ks {
					if want[key] != (10 <= d.m[key].(int)) {
						diff++
						break
					}
				}
			}
		}
	}
	fmt.Printf("%s: generated, differ from Locate\t%d of 30000\n", name, diff)
}
G
cat > $W/uo.go <<'G'
package main

import "github.com/ohler55/ojg/jp"

// UnstructuredObject has the four methods of kluctl's pkg/utils/uo/uo_keyed.go, as written there.
type UnstructuredObject struct{ Object map[string]interface{} }

var _ jp.Keyed = &UnstructuredObject{}

func (uo *UnstructuredObject) ValueForKey(key string) (value any, has bool) {
	v, ok := uo.Object[key]
	return v, ok
}

func (uo *UnstructuredObject) SetValueForKey(key string, value any) {
	uo.Object[key] = value
}

func (uo *UnstructuredObject) RemoveValueForKey(key string) {
	delete(uo.Object, key)
}

func (uo *UnstructuredObject) Keys() []string {
	ret := make([]string, 0, len(uo.Object))
	for key, _ := range uo.Object {
		ret = append(ret, key)
	}
	return ret
}

func uo(run, many func(string, func() any)) {
	d := func() *UnstructuredObject {
		return &UnstructuredObject{map[string]any{"a": map[string]any{"x": 1, "y": 1}, "b": map[string]any{"x": 1, "y": 2}, "c": map[string]any{"x": 2, "y": 3}}}
	}
	run("kluctl type, Remove $[?(@.x == 1)].y", func() any {
		o := d()
		jp.MustParseString("$[?(@.x == 1)].y").MustRemove(o)
		return o.Object
	})
	many("kluctl type, RemoveOne $[?(@.x == 1)].y", func() any {
		o := d()
		jp.MustParseString("$[?(@.x == 1)].y").MustRemoveOne(o)
		return o.Object
	})
	var none *Node
	run("nil *Node, Modify $.c[?(@ > 1)]", func() any {
		jp.MustParseString("$.c[?(@ > 1)]").MustModify(map[string]any{"c": none}, add)
		return "no change"
	})
	run("nil *Node, Remove $.*[?(@.x == 1)].y", func() any {
		jp.MustParseString("$.*[?(@.x == 1)].y").MustRemove(map[string]any{"c": none})
		return "no change"
	})
	run("nil *Node, Get $.c[?(@ > 1)]", func() any { return jp.MustParseString("$.c[?(@ > 1)]").Get(map[string]any{"c": none}) })
	run("nil *Node, Modify $.c[*]", func() any { return jp.MustParseString("$.c[*]").MustModify(map[string]any{"c": none}, add) })
	run("map kind, Modify $[?(@ > $.a)]", func() any { return jp.MustParseString("$[?(@ > $.a)]").MustModify(M{"a": 1, "b": 2, "c": 3}, add) })
}
G
export GOTOOLCHAIN=auto GOFLAGS=-mod=mod
cat > $W/go.mod <<M
module cases

go 1.24

replace github.com/ohler55/ojg => $W/ojg
M
mkdir $W/ojg && git archive HEAD | tar -x -C $W/ojg
(cd $W && go get gopkg.in/yaml.v3@v3.0.1 && go mod tidy) >$W/get.txt 2>&1 || tail -3 $W/get.txt
go_run() { (cd $W && go run . "$1") 2>&1; }
go_run "head"
# The same cases on the first version of the fix, and on it with a map left to the reflection code.
if grep -q 'case Keyed:' <(sed -n '/case \*Filter:/,/case Descent:/p' jp/modify.go); then
  git show $OLD:jp/modify.go > $W/ojg/jp/modify.go
  go_run "3ef8231d"
  python3 - $W/ojg/jp/modify.go <<'P'
import sys
p = sys.argv[1]
s = open(p).read()
a, b = s.split("case *Filter:", 1)
i = b.index("\t\t\t\tcase Keyed:\n"); j = b.index("\t\t\t\tcase gen.Array:\n", i)
body = b[i:j].replace("\t\t\t\tcase Keyed:\n", "").replace("tv.", "kd.").replace("isNil(tv)", "isNil(kd)").replace("TypeOf(tv)", "TypeOf(kd)")
b = b[:i] + b[j:]
k = "\t\t\t\t\trv := reflect.ValueOf(tv)\n"
assert k in b
b = b.replace(k, k + "\t\t\t\t\tif kd, ok := tv.(Keyed); ok && rv.Kind() != reflect.Map {\n" + body + "\t\t\t\t\t\tbreak\n\t\t\t\t\t}\n", 1)
open(p, "w").write(a + "case *Filter:" + b)
P
  go_run "map left out"
else
  go_run "3ef8231d"
  go_run "map left out"
fi
rm -rf $W
# Mutants of the new lines, each against the three new tests; gofmt and coverage of the head.
cp jp/modify.go /tmp/head.go
for m in "no nil check" "sort after the matches" "no sort"; do
  if python3 - "$m" <<'P'
import sys
p = "jp/modify.go"; s = open(p).read()
g = "\t\t\t\t\tif !isNil(tv) {\n\t\t\t\t\t\tkeys = tv.Keys()\n\t\t\t\t\t}\n"
if g not in s: sys.exit(1)
i = s.index("\t\t\t\t\tif reflect.TypeOf(tv).Kind() == reflect.Map {\n"); j = s.index("\t\t\t\t\tmatches :=", i)
k = s.index("\t\t\t\t\tfor i, k := range keys {", j)
n = {"no nil check": s.replace(g, "\t\t\t\t\tkeys = tv.Keys()\n"), "sort after the matches": s[:i] + s[j:k] + s[i:j] + s[k:],
     "no sort": s[:i] + s[j:]}[sys.argv[1]]
open(p, "w").write(n)
P
  then
    if go test -count=1 -run 'TestExprModifyKeyedFilter|TestExprModifyKeyedMapFilter|TestExprRemoveAfterKeyedFilter' ./jp >/tmp/m.txt 2>&1; then r=survives; else r="killed by $(grep -o '^--- FAIL: [A-Za-z]*' /tmp/m.txt | cut -c11- | tr '\n' ' ')"; fi
    echo "mutant, $m	$r"
  else echo "mutant, $m	(no such line)"; fi
  cp /tmp/head.go jp/modify.go
done
echo "gofmt jp	[$(gofmt -l jp)]"
