package jen

import (
	"bytes"
	"io"
	"sort"
	"strings"
)

// Dict renders as key/value pairs. Use with Values for map or composite
// literals.
type Dict map[Code]Code

// DictFunc executes a func(Dict) to generate the value. Use with Values for
// map or composite literals.
func DictFunc(f func(Dict)) Dict {
	d := Dict{}
	f(d)
	return d
}

func (d Dict) render(f *File, w io.Writer, s *Statement) error {
	first := true
	// must order keys to ensure repeatable source
	type kv struct {
		k Code
		v Code
	}
	lookup := map[string]kv{}
	keys := []string{}
	for k, v := range d {
		if k.isNull(f) || v.isNull(f) {
			continue
		}
		buf := &bytes.Buffer{}
		if err := k.render(f, buf, nil); err != nil {
			return err
		}
		keys = append(keys, buf.String())
		lookup[buf.String()] = kv{k: k, v: v}
	}
	sort.Strings(keys)
	for _, key := range keys {
		k := lookup[key].k
		v, trailing := splitDictComment(f, lookup[key].v)
		if first && (len(keys) > 1 || trailing != nil) {
			if _, err := w.Write([]byte("\n")); err != nil {
				return err
			}
			first = false
		}
		if err := k.render(f, w, nil); err != nil {
			return err
		}
		if _, err := w.Write([]byte(":")); err != nil {
			return err
		}
		if err := v.render(f, w, nil); err != nil {
			return err
		}
		if trailing != nil {
			var suffix bytes.Buffer
			suffix.WriteString(", ")
			if err := trailing.render(f, &suffix, nil); err != nil {
				return err
			}
			if !bytes.HasSuffix(suffix.Bytes(), []byte("\n")) {
				suffix.WriteByte('\n')
			}
			if _, err := w.Write(suffix.Bytes()); err != nil {
				return err
			}
		} else if len(keys) > 1 {
			if _, err := w.Write([]byte(",\n")); err != nil {
				return err
			}
		}
	}
	return nil
}

// A line comment hides the comma, and a multiline comment can trigger
// semicolon insertion. Keep these comments after the comma instead.
func splitDictComment(f *File, v Code) (Code, Code) {
	s, ok := v.(*Statement)
	if !ok {
		return v, nil
	}
	cut := -1
	for i := len(*s) - 1; i >= 0; i-- {
		item := (*s)[i]
		if item == nil || item.isNull(f) {
			continue
		}
		switch c := item.(type) {
		case comment:
			if !strings.HasPrefix(c.comment, "/*") || strings.Contains(c.comment, "\n") {
				cut = i
			}
			continue
		case token:
			if c.typ == layoutToken || (c.typ == operatorToken && c.content == "") {
				if cut >= 0 {
					cut = i
				}
				continue
			}
		case *Statement:
			// Add and Clone can wrap the last part of a value in another statement.
			if value, trailing := splitDictComment(f, c); trailing != nil {
				if value.isNull(f) {
					cut = i
					continue
				}
				prefix := append((*s)[:i:i], value)
				suffix := append(Statement{trailing}, (*s)[i+1:]...)
				return &prefix, &suffix
			}
		}
		break
	}
	if cut >= 0 {
		prefix, suffix := (*s)[:cut], (*s)[cut:]
		return &prefix, &suffix
	}
	return v, nil
}

func (d Dict) isNull(f *File) bool {
	if d == nil || len(d) == 0 {
		return true
	}
	for k, v := range d {
		if !k.isNull(f) && !v.isNull(f) {
			// if any of the key/value pairs are both not null, the Dict is not
			// null
			return false
		}
	}
	return true
}
