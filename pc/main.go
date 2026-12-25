// Command pc counts which decimals of 20 or more digits come out as the right float.
package main

import (
	"fmt"
	"math/rand"
	"sort"
	"strconv"
	"strings"

	"github.com/ohler55/ojg/oj"
	"github.com/ohler55/ojg/sen"
)

type h struct {
	oj.ZeroHandler
	out string
	f   *float64
}

func (x *h) Float(v float64) { x.f = &v; x.out = "float " + strconv.FormatFloat(v, 'g', -1, 64) }
func (x *h) Number(v string) { x.out = "number " + v }
func (x *h) Int(v int64)     { x.out = fmt.Sprint("int ", v) }

func main() {
	z := func(n int) string { return strings.Repeat("0", n) }
	for _, s := range []string{"0." + z(20), "880." + z(20), "880." + z(23), "63." + z(37), "10675865742182." + z(23), "7." + z(24), "1." + z(34),
		"996550257900504008.58861631808482607159", "0.00001" + z(15), "0.5" + z(22), "0.5" + z(36)} {
		a, b := h{}, h{}
		_ = oj.TokenizeString(s, &a)
		_ = sen.TokenizeString(s, &b)
		fmt.Printf("%s: oj %s; sen %s\n", s, a.out, b.out)
	}
	r := rand.New(rand.NewSource(1612))
	right, all, left := map[string]int{}, map[string]int{}, []string{}
	for i := 0; i < 1500000; i++ {
		n := 20 + r.Intn(50)
		w := 1 + r.Intn(20)
		s := strconv.Itoa(1 + r.Intn(9))
		for len(s) < w {
			s += string(rune('0' + r.Intn(10)))
		}
		if r.Intn(4) == 0 {
			s = "0"
		}
		k := []int{0, 0, 1, 2, r.Intn(n + 1), n}[r.Intn(6)]
		lead := 0
		if r.Intn(3) == 0 {
			lead = r.Intn(n - k + 1)
		}
		f := z(lead)
		for j := 0; j < k; j++ {
			f += string(rune('0' + r.Intn(10)))
		}
		f += z(n - len(f))
		class := "other"
		switch {
		case strings.Trim(f, "0") == "" && s == "0":
			class = "zero"
		case len(s) >= 15:
			class = "15 or more digits before the point"
		case strings.Trim(f, "0") == "":
			class = "whole number and zeros"
		}
		s += "." + f
		x := h{}
		_ = oj.TokenizeString(s, &x)
		all[class]++
		if want, _ := strconv.ParseFloat(s, 64); x.f != nil && *x.f == want {
			right[class]++
			if class == "other" && len(left) < 12 {
				left = append(left, s)
			}
		}
	}
	keys := []string{}
	for k := range all {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Printf("%s: %d of %d are the right float\n", k, right[k], all[k])
	}
	for _, s := range left {
		fmt.Println("other:", s)
	}
}
