package jen

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

func TestGuessAlias(t *testing.T) {

	data := map[string]string{
		"A":             "a",
		"a":             "a",
		"a$":            "a",
		"a/b":           "b",
		"a/b/c":         "c",
		"a/b/c-d":       "cd",
		"a/b/c-d/":      "cd",
		"a.b":           "ab",
		"a/b.c":         "bc",
		"a/b-c.d":       "bcd",
		"a/bb-ccc.dddd": "bbcccdddd",
		"a/foo-go":      "foogo",
		"123a":          "a",
		"a/321a.b":      "ab",
		"a/123":         "pkg",
	}
	for path, expected := range data {
		if guessAlias(path) != expected {
			fmt.Printf("guessAlias test failed %s should return %s but got %s\n", path, expected, guessAlias(path))
			t.Fail()
		}
	}
}

func TestValidAlias(t *testing.T) {
	data := map[string]bool{
		"a":   true,  // ok
		"b":   false, // already registered
		"go":  false, // keyword
		"int": false, // predeclared
		"err": false, // common name
	}
	f := NewFile("test")
	f.register("b")
	for alias, expected := range data {
		if f.isValidAlias(alias) != expected {
			fmt.Printf("isValidAlias test failed %s should return %t but got %t\n", alias, expected, f.isValidAlias(alias))
			t.Fail()
		}
	}
}

func TestPackagePrefixKeepsImportAliasesDistinct(t *testing.T) {
	f := NewFile("generated")
	f.PackagePrefix = "pkg"
	f.ImportAlias("html/template", "item")
	f.ImportAlias("text/template", "item")
	f.Var().Id("htmlTemplate").Op("*").Qual("html/template", "Template")
	f.Var().Id("textTemplate").Op("*").Qual("text/template", "Template")

	var out bytes.Buffer
	if err := f.Render(&out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`pkg_item "html/template"`,
		`pkg_item1 "text/template"`,
		`var htmlTemplate *pkg_item.Template`,
		`var textTemplate *pkg_item1.Template`,
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("rendered source missing %q:\n%s", want, out.String())
		}
	}
}

func TestPackagePrefixPreservesDotImports(t *testing.T) {
	f := NewFile("generated")
	f.PackagePrefix = "pkg"
	f.ImportAlias("text/template", ".")
	f.Var().Id("textTemplate").Op("*").Qual("text/template", "Template")

	var out bytes.Buffer
	if err := f.Render(&out); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`import . "text/template"`, `var textTemplate *Template`} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("rendered source missing %q:\n%s", want, out.String())
		}
	}
}
