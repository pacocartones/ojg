R=$PWD; T=$(mktemp -d); mkdir -p $R/zz_r198
cat > $R/zz_r198/main.go <<'GO'
package main

import (
	"fmt"
	"testing"

	"github.com/ohler55/ojg/alt"
	"github.com/ohler55/ojg/gen"
	"github.com/ohler55/ojg/tt"
)

type m = map[string]any
type l = []any

func main() {
	for _, d := range []struct {
		name string
		x, a any
	}{
		{"same, three levels", m{"a": m{"b": m{"c": 1, "d": 2}, "e": 3}, "f": 4}, m{"a": m{"b": m{"c": 1, "d": 2}, "e": 3}, "f": 4}},
		{"wrong at the third level", m{"a": m{"b": m{"c": 1, "d": 2}, "e": 3}, "f": 4}, m{"a": m{"b": m{"c": 1, "d": 9}, "e": 3}, "f": 4}},
		{"inner key missing in actual", m{"a": m{"b": 1, "c": 2}, "d": 3}, m{"a": m{"b": 1}, "d": 3}},
		{"inner key missing in expect", m{"a": m{"b": 1}, "d": 3}, m{"a": m{"b": 1, "c": 2}, "d": 3}},
		{"nil expected, key missing, same length", m{"a": nil, "b": 1}, m{"c": nil, "b": 1}},
		{"nil expected, key missing, shorter", m{"a": nil, "b": 1}, m{"b": 1}},
		{"nil in actual, key not expected", m{"b": 1}, m{"a": nil, "b": 1}},
		{"nil expected, value given", m{"a": nil, "b": 1}, m{"a": 5, "b": 1}},
		{"nil expected, nil given", m{"a": nil, "b": 1}, m{"a": nil, "b": 1}},
		{"nil and a map", nil, m{}},
		{"map and nil", m{}, nil},
		{"list in a map, same", m{"a": l{1, 2}, "b": 1}, m{"a": l{1, 2}, "b": 1}},
		{"list in a map, one wrong", m{"a": l{1, 2}, "b": 1}, m{"a": l{1, 3}, "b": 1}},
		{"list in a map, too short", m{"a": l{1, 2}, "b": 1}, m{"a": l{1}, "b": 1}},
		{"list in a map, too long", m{"a": l{1, 2}, "b": 1}, m{"a": l{1, 2, 3}, "b": 1}},
		{"list in a map, regex", m{"a": l{"/^x.*/", 2}, "b": 1}, m{"a": l{"xyz", 2}, "b": 1}},
		{"list in a map, regex does not match", m{"a": l{"/^x.*/", 2}, "b": 1}, m{"a": l{"yz", 2}, "b": 1}},
		{"regex in a map and another key", m{"a": "/^x.*/", "b": 1}, m{"a": "xyz", "b": 1}},
		{"regex that is not valid", m{"a": "/(/", "b": 1}, m{"a": "x", "b": 1}},
		{"regex text in actual only", m{"a": "x", "b": 1}, m{"a": "/x/", "b": 1}},
		{"int and float", m{"a": 1, "b": 1}, m{"a": 1.0, "b": 1}},
		{"int and int64 and gen.Int", m{"a": 1, "b": 1}, m{"a": int64(1), "b": gen.Int(1)}},
		{"gen.Object in a map, same", m{"a": gen.Object{"x": gen.Int(1)}, "b": 1}, m{"a": gen.Object{"x": gen.Int(1)}, "b": 1}},
		{"gen.Object in a map, and a gen.Object", m{"a": gen.Object{"x": gen.Int(1)}, "b": 1}, gen.Object{"a": gen.Object{"x": gen.Int(1)}, "b": gen.Int(1)}},
		{"gen.Object with nil, same", gen.Object{"a": nil, "b": gen.Int(1)}, gen.Object{"a": nil, "b": gen.Int(1)}},
		{"gen.Object inner, one wrong", gen.Object{"a": gen.Object{"x": gen.Int(1), "y": gen.Int(2)}, "b": gen.Int(1)}, gen.Object{"a": gen.Object{"x": gen.Int(1), "y": gen.Int(3)}, "b": gen.Int(1)}},
		{"gen.Array in gen.Object, one wrong", gen.Object{"a": gen.Array{gen.Int(1)}, "b": gen.Int(1)}, gen.Object{"a": gen.Array{gen.Int(2)}, "b": gen.Int(1)}},
		{"alt.Path in a map, same", m{"a": alt.Path{"x", 1}, "b": 1}, m{"a": alt.Path{"x", 1}, "b": 1}},
		{"map[string]int in a map, same", m{"a": map[string]int{"x": 1}, "b": 1}, m{"a": map[string]int{"x": 1}, "b": 1}},
		{"map[string]int and map[string]any", m{"a": m{"x": 1}, "b": 1}, m{"a": map[string]int{"x": 1}, "b": 1}},
	} {
		n := 0
		for i := 0; i < 1000; i++ {
			done := make(chan bool, 1)
			go func() {
				eq := false
				defer func() { _ = recover(); done <- eq }()
				eq = tt.Equal(&testing.T{}, d.x, d.a)
			}()
			if <-done {
				n++
			}
		}
		s := "sometimes equal"
		switch n {
		case 0:
			s = "not equal"
		case 1000:
			s = "equal"
		}
		fmt.Printf("%s\t%s\n", d.name, s)
	}
}
GO
go run ./zz_r198 2>/dev/null | sed 's/^\*-\*-\*.*regular expression[^\n]*`//' | grep -a "	"
rm -rf $R/zz_r198
# the message that a user sees, one wrong key of one
mkdir $T/msg; cat > $R/zz_msg_test.go <<'GO'
package ojg_test

import (
	"testing"

	"github.com/ohler55/ojg/tt"
)

func TestZZ(t *testing.T) {
	for i := 0; i < 100; i++ {
		tt.Equal(t, map[string]any{"a": 1, "b": 2}, map[string]any{"a": 1, "b": 3})
	}
}
GO
printf 'failure message\t%s\n' "$(go test -run TestZZ . 2>&1 | grep -a "expect:\|actual:" | tr '\n' '~')"
rm -f $R/zz_msg_test.go
# the other public user of tt, with this ojg, three times
if git clone -q --depth 1 https://github.com/ohler55/slip $T/slip 2>/dev/null; then
  cd $T/slip; go mod edit -replace github.com/ohler55/ojg=$R
  printf 'slip commit\t%s\n' "$(git rev-parse HEAD)"
  printf 'slip toolchain\t%s\n' "$(go version | cut -d' ' -f3)"
  GOTOOLCHAIN=auto GOFLAGS=-mod=mod go vet ./pkg/cl > $T/vet 2>&1; printf 'slip build pkg/cl\texit %s\n' "$?"
  for i in 1 2 3; do
    GOTOOLCHAIN=auto GOFLAGS=-mod=mod timeout 200 go test -count=1 ./... > $T/s$i 2>&1
    printf 'slip run %s, packages ok\t%s\n' $i "$(grep -ac '^ok' $T/s$i)"
    printf 'slip run %s, failed tests\t%s\n' $i "$(grep -a '^--- FAIL' $T/s$i | cut -d' ' -f3 | sort | tr '\n' ' ')"
    printf 'slip run %s, failed packages\t%s\n' $i "$(grep -a '^FAIL	' $T/s$i | cut -f2 | sort | tr '\n' ' ')"
  done
else
  printf 'slip\tnot cloned\n'
fi
