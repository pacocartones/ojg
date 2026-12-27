package main

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/ohler55/ojg/tt"
)

type m = map[string]any

func main() {
	for _, d := range []struct {
		name string
		x, a any
	}{
		{"NaN alone", m{"a": math.NaN()}, m{"a": math.NaN()}},
		{"NaN and another key", m{"a": math.NaN(), "b": 2}, m{"a": math.NaN(), "b": 2}},
		{"NaN in a list", []any{math.NaN(), 2}, []any{math.NaN(), 2}},
		{"zero time and text, no map", time.Time{}, "nope"},
		{"zero time and text, in a map", m{"a": time.Time{}, "b": 2}, m{"a": "nope", "b": 2}},
		{"regex and a number, no map", "/.*/", 5},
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
