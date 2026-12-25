package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os/exec"
	"strconv"
	"strings"

	"github.com/ohler55/ojg/jp"
	"github.com/ohler55/ojg/oj"
	"github.com/ohler55/ojg/sen"
)

type last struct {
	oj.ZeroHandler
	out string
}

func (l *last) Float(v float64) { l.out = "float " + strconv.FormatFloat(v, 'g', -1, 64) }
func (l *last) Number(v string) { l.out = "number " + v }

func main() {
	for _, s := range []string{
		"12345678901234567.12345678901234567890", "0.0012345678901234567e5", "-0.0012345678901234567e-5",
		"0.12345678901234567890e-400", "0.00000000000000000000",
	} {
		a, b := last{}, last{}
		_ = oj.TokenizeString(s, &a)
		_ = sen.TokenizeString(s, &b)
		fmt.Printf("%s\toj %s, sen %s\n", s, a.out, b.out)
	}
	// Which decimals of 20 or more digits come out as the right float?
	r := rand.New(rand.NewSource(1922))
	for li := 1; li <= 19; li++ {
		n := 0
		first := ""
		for i := 0; i < 3000; i++ {
			b := make([]byte, li+1+20+r.Intn(20))
			for j := range b {
				b[j] = byte('0' + r.Intn(10))
			}
			b[0] = byte('1' + r.Intn(8))
			b[li] = '.'
			h := last{}
			_ = oj.Tokenize(b, &h)
			want, _ := strconv.ParseFloat(string(b), 64)
			if h.out == "float "+strconv.FormatFloat(want, 'g', -1, 64) {
				if n++; first == "" {
					first = string(b)
				}
			}
		}
		fmt.Printf("%d integer digits, 3000 random decimals of 20 to 39 digits\t%d come as the right float %s\n", li, n, first)
	}
	doc, _ := json.Marshal([]map[string]float64{{"x": 0.00044885930032905006}, {"x": 0.9}})
	fmt.Printf("the document\t%s\n", doc)
	for _, p := range []string{"$[?@.x < 0.1]", "$[?@.x > 0.1]", "$[*].x"} {
		out := []string{}
		err := oj.Match(doc, func(path jp.Expr, v any) { out = append(out, path.String()+" "+oj.JSON(v)) }, jp.MustParseString(p))
		fmt.Printf("oj.Match %s\t%v %v\n", p, out, err)
		v, _ := oj.Parse(doc)
		fmt.Printf("oj.Parse and Get %s\t%s\n", p, oj.JSON(jp.MustParseString(p).Get(v)))
	}
	for _, args := range [][]string{{"-z", "-dig", "-x", "$[*].x"}, {"-dig", "-x", "$[*].x"}, {"-x", "$[*].x"}} {
		cmd := exec.Command("go", append([]string{"run", "./cmd/oj"}, args...)...)
		cmd.Stdin = strings.NewReader(string(doc))
		out, err := cmd.CombinedOutput()
		fmt.Printf("oj %s\t%s %v\n", strings.Join(args, " "), strings.Join(strings.Fields(string(out)), " "), err)
	}
}
