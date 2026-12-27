package main

import (
	"fmt"
	"testing"

	"github.com/ohler55/ojg/gen"
	"github.com/ohler55/ojg/tt"
)

type m = map[string]any

func main() {
	big, bad := m{}, m{}
	for i := 0; i < 20; i++ {
		big[fmt.Sprint(i)], bad[fmt.Sprint(i)] = i, i
	}
	bad["7"] = 70
	for _, d := range []struct {
		name string
		x, a any
	}{
		{"same map", m{"a": 1, "b": 2}, m{"a": 1, "b": 2}},
		{"empty maps", m{}, m{}},
		{"nil map and empty map", m(nil), m{}},
		{"same null", m{"a": nil, "b": 2}, m{"a": nil, "b": 2}},
		{"int and int64", m{"a": 1, "b": 2}, m{"a": int64(1), "b": int64(2)}},
		{"regex value", m{"a": "/^x/", "b": 2}, m{"a": "xyz", "b": 2}},
		{"map and gen.Object, same", m{"a": 1, "b": 2}, gen.Object{"a": gen.Int(1), "b": gen.Int(2)}},
		{"20 keys, same", big, big},
		{"one key, wrong", m{"a": 1}, m{"a": 2}},
		{"one of two wrong", m{"a": 1, "b": 2}, m{"a": 1, "b": 3}},
		{"both wrong", m{"a": 1, "b": 2}, m{"a": 3, "b": 4}},
		{"one of 20 wrong", big, bad},
		{"null and a value", m{"a": nil, "b": 2}, m{"a": 1, "b": 2}},
		{"wrong type", m{"a": 1, "b": 2}, m{"a": "1", "b": 2}},
		{"regex does not match", m{"a": "/^x/", "b": 2}, m{"a": "yz", "b": 2}},
		{"other key", m{"a": 1, "b": 2}, m{"a": 1, "c": 2}},
		{"key too many", m{"a": 1}, m{"a": 1, "b": 2}},
		{"key too few", m{"a": 1, "b": 2}, m{"a": 1}},
		{"wrong in an inner map", m{"x": m{"a": 1, "b": 2}}, m{"x": m{"a": 1, "b": 3}}},
		{"wrong in a map in a list", []any{m{"a": 1, "b": 2}}, []any{m{"a": 1, "b": 3}}},
		{"map and gen.Object, one wrong", m{"a": 1, "b": 2}, gen.Object{"a": gen.Int(1), "b": gen.Int(3)}},
		{"gen.Object, same", gen.Object{"a": gen.Int(1), "b": nil}, gen.Object{"a": gen.Int(1), "b": nil}},
		{"gen.Object, one wrong", gen.Object{"a": gen.Int(1), "b": gen.Int(2)}, gen.Object{"a": gen.Int(1), "b": gen.Int(3)}},
		{"gen.Object and map, same", gen.Object{"a": gen.Int(1)}, m{"a": 1}},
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
