// Copyright (c) 2026, Peter Ohler, All rights reserved.

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ohler55/ojg"
)

func TestAssemble(t *testing.T) {
	const (
		pdef  = `[[set $.asm $.src.a]]`
		input = `{"a":[1,2]}`
	)
	dir := t.TempDir()
	planFile := filepath.Join(dir, "plan.sen")
	if err := os.WriteFile(planFile, []byte(pdef), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "@at.sen"), []byte(pdef), 0600); err != nil {
		t.Fatal(err)
	}
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(wd) }()
	for _, d := range []struct {
		name   string
		conf   string
		args   []string
		expect string
	}{
		{name: "json", args: []string{"-a", pdef, input}, expect: "[1,2]\n"},
		{name: "sen", args: []string{"-sen", "-a", pdef, input}, expect: "[1 2]\n"},
		{name: "sen root", args: []string{"-sen", "-r", "-a", pdef, input}, expect: "[1 2]\n{}\n"},
		{name: "sen config", conf: "{sen: true}", args: []string{"-a", pdef, input}, expect: "[1 2]\n"},
		{name: "sen no plan", args: []string{"-sen", input}, expect: "{a:[1 2]}\n"},
		{name: "file", args: []string{"-a", planFile, input}, expect: "[1,2]\n"},
		{name: "@file", args: []string{"-a", "@" + planFile, input}, expect: "[1,2]\n"},
		{name: "file named @", args: []string{"-a", "@at.sen", input}, expect: "[1,2]\n"},
	} {
		t.Run(d.name, func(t *testing.T) {
			senOut, showRoot, planDef = false, false, ""
			plan, options, root = nil, nil, map[string]any{}

			if out := runOj(t, d.conf, d.args...); out != d.expect {
				t.Errorf("expected %q, got %q", d.expect, out)
			}
		})
	}
}

func TestConfigColors(t *testing.T) {
	const (
		all = `{
  conv: rfc3339
  html: {syntax:"<s>" key:"<k>" null:"<n>" bool:"<b>" number:"<i>" string:"<q>" time:"<t>" no-color:"</>"}
}`
		allInput = `[{"a":null},true,1,"x","2026-12-25T00:00:00Z"]`
		input    = `{"a":true}`
	)
	help := capture(t, displayConf)
	help = help[strings.Index(help, "\n{\n"):]
	sample, err := os.ReadFile("oj-config.sen")
	if err != nil {
		t.Fatal(err)
	}
	dopt, bopt, hopt := ojg.DefaultOptions, ojg.BrightOptions, ojg.HTMLOptions
	for _, d := range []struct {
		name   string
		conf   string
		args   []string
		expect string
	}{
		{name: "html json", conf: all, args: []string{"-html", "-c", allInput}, expect: "?"},
		{name: "html json bright", conf: all, args: []string{"-html", "-b", allInput}, expect: "?"},
		{name: "html sen", conf: all, args: []string{"-html", "-sen", allInput}, expect: "?"},
		{name: "color", conf: "{color: true colors: {key: red}}", args: []string{input}, expect: "?"},
		{name: "bright", conf: "{bright: true colors: {key: red}}", args: []string{input}, expect: "?"},
		{name: "bright sen", conf: "{bright: true colors: {key: red}}", args: []string{"-sen", input}, expect: "?"},
		{name: "help", conf: help, args: []string{"-html", input}, expect: "?"},
		{name: "sample", conf: string(sample), args: []string{"-html", input}, expect: "?"},
	} {
		t.Run(d.name, func(t *testing.T) {
			reset := func() {
				ojg.DefaultOptions, ojg.BrightOptions, ojg.HTMLOptions = dopt, bopt, hopt
				bright, color, html, lazy, senOut, prettyOn = false, false, false, false, false, false
				prettyOpt, convName, conv, options = "", "", nil, nil
			}
			reset()
			defer reset()
			if out := runOj(t, d.conf, d.args...); out != d.expect {
				t.Errorf("expected %q, got %q", d.expect, out)
			}
		})
	}
}

// runOj calls run with conf as the config file and returns the output.
func runOj(t *testing.T, conf string, args ...string) string {
	home := t.TempDir()
	t.Setenv("HOME", home)
	if err := os.WriteFile(filepath.Join(home, ".oj-config.sen"), []byte(conf), 0600); err != nil {
		t.Fatal(err)
	}
	osArgs := os.Args
	defer func() { os.Args = osArgs }()
	os.Args = append([]string{"oj", "-i", "0"}, args...)
	return capture(t, func() {
		if err := run(); err != nil {
			t.Fatal(err)
		}
	})
}

// capture returns what f writes to stdout.
func capture(t *testing.T, f func()) string {
	out, err := os.Create(filepath.Join(t.TempDir(), "out"))
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	defer func() {
		os.Stdout = stdout
		_ = out.Close()
	}()
	os.Stdout = out
	f()
	b, err := os.ReadFile(out.Name())
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
