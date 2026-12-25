package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"math/rand"
	"sort"
	"strconv"
	"strings"
	"testing/iotest"

	"github.com/ohler55/ojg/gen"
	"github.com/ohler55/ojg/jp"
	"github.com/ohler55/ojg/oj"
	"github.com/ohler55/ojg/sen"
)

type kind struct{ out []string }

func (k *kind) Null()           { k.out = append(k.out, "null") }
func (k *kind) Bool(v bool)     { k.out = append(k.out, fmt.Sprint(v)) }
func (k *kind) Int(v int64)     { k.out = append(k.out, fmt.Sprintf("int %d", v)) }
func (k *kind) Float(v float64) { k.out = append(k.out, "float "+strconv.FormatFloat(v, 'g', -1, 64)) }
func (k *kind) Number(v string) { k.out = append(k.out, "number "+v) }
func (k *kind) String(v string) { k.out = append(k.out, "string "+v) }
func (k *kind) Key(v string)    { k.out = append(k.out, "key "+v) }
func (k *kind) ObjectStart()    { k.out = append(k.out, "{") }
func (k *kind) ObjectEnd()      { k.out = append(k.out, "}") }
func (k *kind) ArrayStart()     { k.out = append(k.out, "[") }
func (k *kind) ArrayEnd()       { k.out = append(k.out, "]") }

func show(v any, err error) string {
	if err != nil {
		return "error"
	}
	switch tv := v.(type) {
	case int64:
		return fmt.Sprintf("int %d", tv)
	case gen.Int:
		return fmt.Sprintf("int %d", int64(tv))
	case float64:
		return "float " + strconv.FormatFloat(tv, 'g', -1, 64)
	case gen.Float:
		return "float " + strconv.FormatFloat(float64(tv), 'g', -1, 64)
	case json.Number:
		return "number " + string(tv)
	case gen.Big:
		return "number " + string(tv)
	}
	return fmt.Sprintf("%T %v", v, v)
}

func tok(f func(h oj.TokenHandler) error) string {
	k := kind{}
	if err := f(&k); err != nil {
		return "error"
	}
	return strings.Join(k.out, " ")
}

type reader struct {
	name string
	read func(s string) string
}

var readers = []reader{
	{"oj.Parse", func(s string) string { return show(oj.ParseString(s)) }},
	{"oj.Load/1", func(s string) string { return show(oj.Load(iotest.OneByteReader(strings.NewReader(s)))) }},
	{"sen.Parse", func(s string) string { return show(sen.Parse([]byte(s))) }},
	{"sen.ParseReader/1", func(s string) string { return show(sen.ParseReader(iotest.OneByteReader(strings.NewReader(s)))) }},
	{"gen.Parse", func(s string) string { p := gen.Parser{}; return show(p.Parse([]byte(s))) }},
	{"gen.ParseReader/1", func(s string) string {
		p := gen.Parser{}
		return show(p.ParseReader(iotest.OneByteReader(strings.NewReader(s))))
	}},
	{"oj.Tokenize", func(s string) string { return tok(func(h oj.TokenHandler) error { return oj.TokenizeString(s, h) }) }},
	{"oj.TokenizeLoad/1", func(s string) string {
		return tok(func(h oj.TokenHandler) error { return oj.TokenizeLoad(iotest.OneByteReader(strings.NewReader(s)), h) })
	}},
	{"sen.Tokenize", func(s string) string { return tok(func(h oj.TokenHandler) error { return sen.TokenizeString(s, h) }) }},
	{"sen.TokenizeLoad/1", func(s string) string {
		return tok(func(h oj.TokenHandler) error { return sen.TokenizeLoad(iotest.OneByteReader(strings.NewReader(s)), h) })
	}},
	{"oj.Match", func(s string) string {
		out := "no match"
		if err := oj.MatchString("["+s+"]", func(_ jp.Expr, v any) { out = show(v, nil) }, jp.MustParseString("$[0]")); err != nil {
			return "error"
		}
		return out
	}},
}

// right tells if a result has the value of the text. A number must have the
// exact value, a float the nearest float64.
func right(src, res string) bool {
	_, v, ok := strings.Cut(res, " ")
	if !ok {
		return false
	}
	if strings.HasPrefix(res, "float ") {
		want, err := strconv.ParseFloat(src, 64)
		got, err2 := strconv.ParseFloat(v, 64)
		return err == nil && err2 == nil && want == got
	}
	if v == src {
		return true
	}
	a, ok1 := new(big.Rat).SetString(src)
	b, ok2 := new(big.Rat).SetString(v)
	return ok1 && ok2 && a.Cmp(b) == 0
}

func digits(r *rand.Rand, n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte('0' + r.Intn(10))
	}
	return string(b)
}

func main() {
	z := func(n int) string { return strings.Repeat("0", n) }
	for _, s := range []string{
		"0", "-0", "7", "-12.5", "0.1", "3.14159", "1e5", "-1.5e-7", "19.99", "0.5e0",
		"1.00000000000000000000000000000000001", "0.012345678901234568", "0.0012345678901234567", "0.00001234567890123456", "0.000001234567890123456",
		"0.00044885930032905006", "0.23456789012345678901", "-0.23456789012345678901", "0.23456789012345678901e5",
		"7.23456789012345678901e-5", "0.99999999999999999999", "0.12345678901234567890", "1.8446744073709551616",
		"0." + z(17) + "1", "0." + z(18) + "1", "0." + z(19) + "1", "0." + z(63) + "1", "0." + z(64) + "1", "5." + z(64) + "7",
		"1." + z(18), "1." + z(19), "1." + z(20), "1." + z(40), "0.5" + z(18), "0.5" + z(19), "0.25" + z(18),
		"123456789012345678", "1234567890123456789", "12345678901234567890", "9223372036854775807", "9223372036854775808",
		"-9223372036854775808", "-9223372036854775809", "123456789012345678901.123456789012345678901e12",
		"1e19", "1e102", "1e308", "1e309", "1e-323", "1e1022", "1e1023", "1e18446744073709551617", "1e-18446744073709551617",
		"1.5e0000000000000000000000005", "1e00000000000000000000000001",
	} {
		var f any
		d := json.NewDecoder(strings.NewReader(s))
		err := d.Decode(&f)
		row := []string{"encoding/json=" + show(f, err)}
		for _, r := range readers {
			res := r.read(s)
			mark := ""
			if res != "error" && !right(s, res) {
				mark = " WRONG"
			}
			row = append(row, r.name+"="+res+mark)
		}
		fmt.Printf("%s\t%s\n", s, strings.Join(row, " | "))
	}

	// encoding/json writes a float64 from 1e-6 up without an exponent.
	r := rand.New(rand.NewSource(192))
	rt, rtWrong := 0, map[string]int{}
	for i := 0; i < 20000; i++ {
		v := r.Float64() * []float64{1, 1e-1, 1e-2, 1e-3, 1e-4, 1e-5}[i%6]
		b, _ := json.Marshal(v)
		rt++
		for _, rd := range readers {
			if !right(string(b), rd.read(string(b))) {
				rtWrong[rd.name]++
			}
		}
	}
	for _, rd := range readers {
		fmt.Printf("round trip of %d floats of encoding/json, %s\t%d wrong\n", rt, rd.name, rtWrong[rd.name])
	}

	// Random numbers with each count of digits in each part.
	wrong := map[string]int{}
	floats := map[string]int{}
	first := map[string]string{}
	total := 0
	for li := 1; li <= 23; li++ {
		for lf := 0; lf <= 70; lf++ {
			for k := 0; k < 12; k++ {
				s := digits(r, li)
				if s[0] == '0' && li > 1 {
					s = "1" + s[1:]
				}
				if k%2 == 1 {
					s = "-" + s
				}
				if lf > 0 {
					lead := 0
					if k%3 == 1 {
						lead = r.Intn(lf + 1)
					}
					fr := z(lead) + digits(r, lf-lead)
					if k%3 == 2 {
						cut := r.Intn(lf + 1)
						fr = fr[:cut] + z(lf-cut)
					}
					s += "." + fr
				}
				if k%4 == 3 {
					s += "e" + []string{"", "-", "+"}[r.Intn(3)] + digits(r, 1+r.Intn(3))
				}
				total++
				for _, rd := range readers {
					res := rd.read(s)
					key := rd.name
					if lf >= 20 {
						key += " 20+ decimals"
					} else {
						key += " 0-19 decimals"
					}
					if !right(s, res) {
						wrong[key]++
						if first[key] == "" {
							first[key] = s + " -> " + res
						}
					}
					if strings.HasPrefix(res, "float ") && right(s, res) {
						floats[key]++
					}
				}
				// A read that ends at each place of the number.
				if li == 1 && k < 6 {
					for name, f := range map[string]func(io.Reader, oj.TokenHandler) error{"oj": oj.TokenizeLoad, "sen": sen.TokenizeLoad} {
						for i := 1; i < len(s); i++ {
							res := tok(func(h oj.TokenHandler) error {
								return f(io.MultiReader(strings.NewReader(s[:i]), strings.NewReader(s[i:])), h)
							})
							key := name + ".TokenizeLoad split"
							floats[key] += 0
							if !right(s, res) {
								wrong[key]++
								if first[key] == "" {
									first[key] = fmt.Sprintf("%s split at %d -> %s", s, i, res)
								}
							}
						}
					}
				}
			}
		}
	}
	keys := []string{}
	for _, rd := range readers {
		keys = append(keys, rd.name+" 0-19 decimals", rd.name+" 20+ decimals")
	}
	keys = append(keys, "oj.TokenizeLoad split", "sen.TokenizeLoad split")
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Printf("sweep of %d, %s\t%d wrong, %d right and given as a float; first wrong: %s\n", total, k, wrong[k], floats[k], first[k])
	}
}
