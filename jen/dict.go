package jen

import (
	"bytes"
	"go/scanner"
	gotoken "go/token"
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
	// Render keys once and sort them for repeatable source.
	var buf bytes.Buffer
	lookup := map[string]Code{}
	keys := []string{}
	for k, v := range d {
		if k.isNull(f) || v.isNull(f) {
			continue
		}
		buf.Reset()
		if err := k.render(f, &buf, nil); err != nil {
			return err
		}
		key := buf.String()
		keys = append(keys, key)
		lookup[key] = v
	}
	sort.Strings(keys)
	for i, key := range keys {
		buf.Reset()
		if err := lookup[key].render(f, &buf, nil); err != nil {
			return err
		}
		value := buf.Bytes()
		comment, comma := trailingDictComment(value)
		if i == 0 && (len(keys) > 1 || comment >= 0) {
			if _, err := w.Write([]byte("\n")); err != nil {
				return err
			}
		}
		if _, err := w.Write([]byte(key + ":")); err != nil {
			return err
		}
		if comment >= 0 && !comma {
			prefix := bytes.TrimRight(value[:comment], " \t\r\n")
			if _, err := w.Write(prefix); err != nil {
				return err
			}
			if _, err := w.Write([]byte(",")); err != nil {
				return err
			}
			value = value[len(prefix):]
		}
		if comment >= 0 {
			if !bytes.HasSuffix(value, []byte("\n")) {
				value = append(value, '\n')
			}
		} else if len(keys) > 1 {
			value = append(value, ',', '\n')
		}
		if _, err := w.Write(value); err != nil {
			return err
		}
	}
	return nil
}

// Find the first trailing comment that would hide a comma or trigger semicolon
// insertion, and whether the value already supplies the comma. Scan the rendered
// value so Add and Clone wrappers are transparent and strings stay intact.
func trailingDictComment(src []byte) (start int, comma bool) {
	if !bytes.Contains(src, []byte("//")) && !bytes.Contains(src, []byte("/*")) {
		return -1, false
	}
	file := gotoken.NewFileSet().AddFile("", -1, len(src))
	var scan scanner.Scanner
	scan.Init(file, src, nil, scanner.ScanComments)
	start = -1
	for {
		pos, tok, lit := scan.Scan()
		if tok == gotoken.SEMICOLON && lit == "\n" {
			continue // Ignore semicolons inserted by the scanner.
		}
		switch tok {
		case gotoken.EOF:
			return start, comma
		case gotoken.COMMENT:
			if start < 0 && (strings.HasPrefix(lit, "//") || strings.Contains(lit, "\n")) {
				start = file.Offset(pos)
			}
		default:
			start = -1
			comma = tok == gotoken.COMMA
		}
	}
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
