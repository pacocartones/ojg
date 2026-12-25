cat > sen/zspeed_test.go <<'G'
package sen_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/ohler55/ojg/oj"
	"github.com/ohler55/ojg/sen"
)

func BenchmarkZ(b *testing.B) {
	var s strings.Builder
	s.WriteString("[")
	for i := 0; i < 2000; i++ {
		fmt.Fprintf(&s, "{id:%d name:\"user %d\" tags:[a bc def] ok:true v:%d.25 // note\n}\n", i, i, i)
	}
	s.WriteString("]")
	src := []byte(s.String())
	t := sen.Tokenizer{}
	h := oj.ZeroHandler{}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := t.Parse(src, &h); err != nil {
			b.Fatal(err)
		}
	}
}
G
go test -c -o /tmp/fix.test ./sen
git checkout -q a54aba22e11a088c5e4705f43094468b531634e7 -- sen/tokenizer.go
go test -c -o /tmp/dev.test ./sen
cp /tmp/dev.test /tmp/dev2.test
cd sen
for i in $(seq 24); do for v in dev fix dev2; do
  echo "$v $(/tmp/$v.test -test.run xxx -test.bench BenchmarkZ -test.benchtime 0.4s | grep ns/op)"
done; done | tee /tmp/all | awk '{print $1,$4}' | sort -k1,1 -k2,2n | awk '{a[$1]=a[$1]" "$2; n[$1]++; v[$1,n[$1]]=$2} END{for(k in a) print "speed", k, "median", (v[k,12]+v[k,13])/2, "all", a[k]}'
