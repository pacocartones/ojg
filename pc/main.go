// Command pc compares the readers of ojg with encoding/json on generated numbers.
package main

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"io"
	"math"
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

type rec struct{ vals []any }

func (r *rec) Null()           { r.vals = append(r.vals, nil) }
func (r *rec) Bool(v bool)     { r.vals = append(r.vals, v) }
func (r *rec) Int(v int64)     { r.vals = append(r.vals, v) }
func (r *rec) Float(v float64) { r.vals = append(r.vals, v) }
func (r *rec) Number(v string) { r.vals = append(r.vals, json.Number(v)) }
func (r *rec) String(v string) { r.vals = append(r.vals, "s:"+v) }
func (r *rec) Key(v string)    { r.vals = append(r.vals, "k:"+v) }
func (r *rec) ObjectStart()    {}
func (r *rec) ObjectEnd()      {}
func (r *rec) ArrayStart()     {}
func (r *rec) ArrayEnd()       {}

func plain(v any) any {
	switch tv := v.(type) {
	case gen.Int:
		return int64(tv)
	case gen.Float:
		return float64(tv)
	case gen.Big:
		return json.Number(tv)
	}
	return v
}

func show(v any) string { return fmt.Sprintf("%T %v", v, v) }

// right compares with encoding/json: a float must be the float64 that it reads, a number must have the exact value.
func right(src string, v any) bool {
	switch tv := v.(type) {
	case float64:
		var want float64
		return json.Unmarshal([]byte(src), &want) == nil && want == tv
	case json.Number:
		if string(tv) == src {
			return true
		}
		a, ok1 := new(big.Rat).SetString(src)
		b, ok2 := new(big.Rat).SetString(string(tv))
		return ok1 && ok2 && a.Cmp(b) == 0
	case int64:
		a, ok := new(big.Rat).SetString(src)
		return ok && a.Cmp(new(big.Rat).SetInt64(tv)) == 0
	}
	return false
}

// one gives the number of a document «[N,7]», or an error text when the 7 is lost.
func one(vals []any, err error) any {
	if err != nil {
		return "error: " + err.Error()
	}
	if len(vals) != 2 || fmt.Sprint(vals[1]) != "7" {
		return fmt.Sprintf("bad document %v", vals)
	}
	return plain(vals[0])
}

func viaTok(f func(io.Reader, oj.TokenHandler) error, r io.Reader) any {
	h := rec{}
	err := f(r, &h)
	return one(h.vals, err)
}

func viaAny(v any, err error) any {
	if err != nil {
		return "error: " + err.Error()
	}
	if n, ok := v.(gen.Array); ok {
		return one([]any{n[0], n[1]}, nil)
	}
	return one(v.([]any), nil)
}

var tokenizers = map[string]func(string) any{
	"oj.Tokenize":  func(s string) any { h := rec{}; err := oj.Tokenize([]byte("["+s+",7]"), &h); return one(h.vals, err) },
	"sen.Tokenize": func(s string) any { h := rec{}; err := sen.Tokenize([]byte("["+s+",7]"), &h); return one(h.vals, err) },
	"oj.Match": func(s string) any {
		var out []any
		err := oj.MatchString(`{"x":[`+s+`,7]}`, func(_ jp.Expr, v any) { out = append(out, v) }, jp.MustParseString("$.x[*]"))
		return one(out, err)
	},
	"sen.Match": func(s string) any {
		var out []any
		err := sen.MatchString(`{x:[`+s+` 7]}`, func(_ jp.Expr, v any) { out = append(out, v) }, jp.MustParseString("$.x[*]"))
		return one(out, err)
	},
	"oj.Tokenize bare": func(s string) any { h := rec{}; err := oj.Tokenize([]byte(s), &h); return one(append(h.vals, 7), err) },
	"sen.Tokenize bare": func(s string) any { h := rec{}; err := sen.Tokenize([]byte(s), &h); return one(append(h.vals, 7), err) },
	"oj.TokenizeLoad 1 byte": func(s string) any {
		return viaTok(oj.TokenizeLoad, iotest.OneByteReader(strings.NewReader("["+s+",7]")))
	},
	"sen.TokenizeLoad 1 byte": func(s string) any {
		return viaTok(sen.TokenizeLoad, iotest.OneByteReader(strings.NewReader("["+s+",7]")))
	},
}

var parsers = map[string]func(string) any{
	"oj.Parse":  func(s string) any { return viaAny(oj.ParseString("[" + s + ",7]")) },
	"sen.Parse": func(s string) any { return viaAny(sen.Parse([]byte("[" + s + ",7]"))) },
	"gen.Parse": func(s string) any { p := gen.Parser{}; v, err := p.Parse([]byte("[" + s + ",7]")); return viaAny(v, err) },
	"oj.Load halves": func(s string) any { return viaAny(oj.Load(iotest.HalfReader(strings.NewReader("[" + s + ",7]")))) },
	"oj.Load 1 byte": func(s string) any { return viaAny(oj.Load(iotest.OneByteReader(strings.NewReader("[" + s + ",7]")))) },
	"sen.ParseReader 1 byte": func(s string) any {
		return viaAny(sen.ParseReader(iotest.OneByteReader(strings.NewReader("[" + s + ",7]"))))
	},
	"gen.ParseReader 1 byte": func(s string) any {
		p := gen.Parser{}
		v, err := p.ParseReader(iotest.OneByteReader(strings.NewReader("[" + s + ",7]")))
		return viaAny(v, err)
	},
	"oj.Parse float64": func(s string) any {
		var out []float64
		if err := oj.Unmarshal([]byte("["+s+"]"), &out); err != nil {
			return "error"
		}
		return out[0]
	},
}

func names(m map[string]func(string) any) (out []string) {
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return
}

func digits(r *rand.Rand, n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte('0' + r.Intn(10))
	}
	return string(b)
}

func decimals(s string) int {
	_, f, ok := strings.Cut(s, ".")
	if !ok {
		return 0
	}
	n := 0
	for n < len(f) && '0' <= f[n] && f[n] <= '9' {
		n++
	}
	return n
}

func sets(r *rand.Rand) map[string][]string {
	z := func(n int) string { return strings.Repeat("0", n) }
	out := map[string][]string{}
	sign := func() string { return []string{"", "-"}[r.Intn(2)] }
	exp := func() string {
		if r.Intn(3) != 0 {
			return ""
		}
		return []string{"e", "E"}[r.Intn(2)] + []string{"", "+", "-"}[r.Intn(3)] + z(r.Intn(4)) + strconv.Itoa(r.Intn(320))
	}
	for i := 0; i < 40000; i++ {
		// 1: digits with zeros in front and behind.
		whole := digits(r, 1+r.Intn(25))
		if r.Intn(2) == 0 {
			whole = digits(r, 1)
		}
		if whole = strings.TrimLeft(whole, "0"); whole == "" {
			whole = "0"
		}
		n := r.Intn(45)
		lead, tail := 0, 0
		if r.Intn(2) == 0 {
			lead = r.Intn(n + 1)
		}
		if r.Intn(2) == 0 {
			tail = r.Intn(n - lead + 1)
		}
		s := sign() + whole
		if n > 0 {
			s += "." + z(lead) + digits(r, n-lead-tail) + z(tail)
		}
		out["1 random digits"] = append(out["1 random digits"], s+exp())

		// 2: what encoding/json writes.
		f := r.NormFloat64() * math.Pow(10, float64(r.Intn(14)-8))
		b, _ := json.Marshal(f)
		out["2 json.Marshal"] = append(out["2 json.Marshal"], string(b))

		// 3: a fixed count of decimals, such as %.20f.
		f = []float64{0, 1, float64(r.Intn(1000)), float64(r.Intn(100000)) / 100, r.NormFloat64()}[r.Intn(5)]
		out["3 fixed decimals"] = append(out["3 fixed decimals"], strconv.FormatFloat(f, 'f', 15+r.Intn(20), 64))

		// 4: fractions next to the limits of 63 and 64 bits, and texts whose digits wrap to a small number.
		lim := new(big.Int).Lsh(big.NewInt(1), uint(63+r.Intn(6)))
		lim.Add(lim, big.NewInt(int64(r.Intn(40)-20)))
		d := lim.String()
		out["4 near a limit"] = append(out["4 near a limit"],
			sign()+strconv.Itoa(r.Intn(3))+"."+z(r.Intn(4))+d[:len(d)-r.Intn(4)]+digits(r, r.Intn(3))+exp())
	}
	return out
}

func main() {
	r := rand.New(rand.NewSource(161))
	all := sets(r)
	setNames := []string{"1 random digits", "2 json.Marshal", "3 fixed decimals", "4 near a limit"}

	for _, sn := range setNames {
		for _, tn := range names(tokenizers) {
			c := map[string]int{}
			short := fnv.New64a()
			first := ""
			for _, s := range all[sn] {
				v := tokenizers[tn](s)
				long := "0-19"
				if decimals(s) > 19 {
					long = "20+"
				} else {
					fmt.Fprintln(short, show(v))
				}
				kind := strings.SplitN(show(v), " ", 2)[0]
				if !right(s, v) {
					kind += " WRONG"
					if first == "" {
						first = s + " -> " + show(v)
					}
				}
				c[long+" "+kind]++
			}
			fmt.Printf("%s, %s\t%v; first wrong: %s\n", sn, tn, c, first)
			fmt.Printf("%s, %s, hash of 0-19 decimals\t%x\n", sn, tn, short.Sum64())
		}
		for _, pn := range names(parsers) {
			h := fnv.New64a()
			wrong := 0
			for _, s := range all[sn] {
				v := parsers[pn](s)
				fmt.Fprintln(h, show(v))
				if !right(s, v) {
					wrong++
				}
			}
			fmt.Printf("%s, %s\t%d wrong, hash %x\n", sn, pn, wrong, h.Sum64())
		}
	}

	// A read that ends at each byte of «[N,7]», and reads of random sizes.
	loads := []struct {
		name string
		f    func(io.Reader, oj.TokenHandler) error
		all  string
	}{{"oj", oj.TokenizeLoad, "oj.Tokenize"}, {"sen", sen.TokenizeLoad, "sen.Tokenize"}}
	for _, l := range loads {
		for _, sn := range setNames {
			n, wrong, kind, first := 0, 0, 0, ""
			for _, s := range all[sn][:4000] {
				doc := "[" + s + ",7]"
				whole := tokenizers[l.all](s)
				for i := 1; i < len(doc); i++ {
					v := viaTok(l.f, io.MultiReader(strings.NewReader(doc[:i]), strings.NewReader(doc[i:])))
					n++
					if !right(s, v) {
						wrong++
						if first == "" {
							first = fmt.Sprintf("%s at %d -> %s", s, i, show(v))
						}
					}
					if decimals(s) > 19 && show(v) != show(whole) {
						kind++
					}
				}
			}
			fmt.Printf("split at each byte, %s, %s\t%d reads, %d wrong, %d with 20+ decimals not as in one read; first: %s\n", l.name, sn, n, wrong, kind, first)
		}
		// One long document, through the 4096 byte buffer.
		for _, sn := range setNames {
			h := rec{}
			err := l.f(strings.NewReader("["+strings.Join(all[sn], ",")+"]"), &h)
			wrong := 0
			if len(h.vals) == len(all[sn]) {
				for i, s := range all[sn] {
					if !right(s, h.vals[i]) {
						wrong++
					}
				}
			}
			fmt.Printf("one document of %d, %s, %s\t%d values, err %v, %d wrong\n", len(all[sn]), l.name, sn, len(h.vals), err, wrong)
		}
	}

	// Filters over real data: how many elements are missed, and how many are added.
	data := map[string][]string{}
	for i := 0; i < 5000; i++ {
		b, _ := json.Marshal(r.Float64() * []float64{1, .1, .01, .001, 1e-4, 1e-5}[i%6])
		data["small floats of json.Marshal"] = append(data["small floats of json.Marshal"], string(b))
		data["amounts with %.20f"] = append(data["amounts with %.20f"], strconv.FormatFloat(float64(r.Intn(500))/100, 'f', 20, 64))
	}
	data["zero with %.20f"] = []string{"0.00000000000000000000", "0.00000000000000000000"}
	data["money"] = []string{"0.00", "1.25", "19.99", "0.10", "1000000.00"}
	for _, dn := range []string{"money", "zero with %.20f", "amounts with %.20f", "small floats of json.Marshal"} {
		for _, flt := range []struct {
			text string
			want func(float64) bool
		}{
			{"$[?@.x >= 0].i", func(f float64) bool { return f >= 0 }},
			{"$[?@.x == 0].i", func(f float64) bool { return f == 0 }},
			{"$[?@.x < 1].i", func(f float64) bool { return f < 1 }},
			{"$[?@.x > 0.001].i", func(f float64) bool { return f > 0.001 }},
		} {
			var b strings.Builder
			b.WriteByte('[')
			truth := map[int64]bool{}
			for i, s := range data[dn] {
				if i > 0 {
					b.WriteByte(',')
				}
				fmt.Fprintf(&b, `{"i":%d,"x":%s}`, i, s)
				f, _ := strconv.ParseFloat(s, 64)
				if flt.want(f) {
					truth[int64(i)] = true
				}
			}
			b.WriteByte(']')
			x := jp.MustParseString(flt.text)
			tally := func(got []any) string {
				ok, extra := 0, 0
				for _, g := range got {
					if truth[g.(int64)] {
						ok++
					} else {
						extra++
					}
				}
				return fmt.Sprintf("%d found, %d missed, %d added", ok, len(truth)-ok, extra)
			}
			var m, sm []any
			_ = oj.MatchString(b.String(), func(_ jp.Expr, v any) { m = append(m, v) }, x)
			_ = sen.MatchString(b.String(), func(_ jp.Expr, v any) { sm = append(sm, v) }, x)
			p, _ := oj.ParseString(b.String())
			fmt.Printf("filter %s on %d of %s\toj.Match %s; sen.Match %s; oj.Parse and Get %s\n",
				flt.text, len(data[dn]), dn, tally(m), tally(sm), tally(x.Get(p)))
		}
	}

	// Named cases, also malformed ones.
	z := strings.Repeat("0", 20)
	for _, s := range []string{"0", "-0", "0.0", "1.0", "0." + z, "-0." + z, "0." + z + "e5", "0." + z[:19], "1." + z[:19], "1." + z, "1." + z + "0",
		"0." + z[:17] + "1", "0." + z[:18] + "1", "0." + z[:19] + "1", "0.9223372036854775807", "0.9223372036854775808", "0.9999999999999999999",
		"0.99999999999999999999", "123456789012345678.12345678901234567890", "12345678901234567890.12345678901234567890", "12345678901234567890.5",
		"1." + z + "1e-400", "1." + z + "1e400", "1." + z[:19] + "e309", "1." + z[:18] + "1e1023",
		"1." + z + "x", "1." + z + ".5", "1." + z + "e", "1." + z + "e+", "1." + z + "-1", "1.", "-", "01." + z, "." + z} {
		row := []string{}
		for _, tn := range names(tokenizers) {
			v := tokenizers[tn](s)
			mark := ""
			if _, bad := v.(string); !bad && !right(s, v) {
				mark = " WRONG"
			}
			row = append(row, tn+"="+show(v)+mark)
		}
		row = append(row, "oj.Parse="+show(parsers["oj.Parse"](s)))
		fmt.Printf("%s\t%s\n", s, strings.Join(row, " | "))
	}
}
