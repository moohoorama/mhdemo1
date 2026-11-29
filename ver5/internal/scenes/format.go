package scenes

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strings"
)

// Format lays scenes out the house way: one line per cast member and per beat group, so a diff shows which beat
// changed. Fields left at their zero value are not written; a scene's cast keeps the order it was read in.
func Format(list []*Scene) []byte {
	var out []string
	add := func(s string) { out = append(out, s) }
	add("{")
	add(` "Scenes": {`)
	for si, s := range list {
		add(fmt.Sprintf("  %s: {", quote(s.ID)))
		head := fields(reflect.ValueOf(*s), "Cast", "Beats")
		for _, f := range head {
			add(fmt.Sprintf("   %s: %s,", quote(f.name), f.value))
		}
		add(`   "Cast": {`)
		keys := s.castKeys()
		for i, k := range keys {
			add(fmt.Sprintf("    %s: %s%s", quote(k), encode(reflect.ValueOf(s.Cast[k])), comma(i, len(keys))))
		}
		add("   },")
		add(`   "Beats": {`)
		nodes := s.beatNodes()
		for i, n := range nodes {
			add(fmt.Sprintf("    %s: [", quote(n)))
			lines := s.Beats[n]
			for li, line := range lines {
				add("     [")
				for gi, group := range line {
					add("      " + encode(reflect.ValueOf(group)) + comma(gi, len(line)))
				}
				add("     ]" + comma(li, len(lines)))
			}
			add("    ]" + comma(i, len(nodes)))
		}
		add("   }")
		add("  }" + comma(si, len(list)))
	}
	add(" }")
	add("}")
	add("")
	return []byte(strings.Join(out, "\n"))
}

// WriteFile writes the scenes to path through a temporary file, so a failed write leaves the old file whole.
func WriteFile(path string, list []*Scene) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".scenes-*.json")
	if err != nil {
		return err
	}
	if _, err := tmp.Write(Format(list)); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// Clone is a deep copy of the scene, for an edit that may be undone or thrown away.
func (s *Scene) Clone() *Scene {
	b, err := json.Marshal(s)
	if err != nil {
		panic(err) // a scene read from JSON always writes back
	}
	var c Scene
	if err := json.Unmarshal(b, &c); err != nil {
		panic(err)
	}
	c.ID, c.File, c.CastOrder = s.ID, s.File, slices.Clone(s.CastOrder)
	return &c
}

// castKeys is the cast in the order it was read, then any cast member added since, by name.
func (s *Scene) castKeys() []string {
	var keys []string
	for _, k := range s.CastOrder {
		if _, ok := s.Cast[k]; ok {
			keys = append(keys, k)
		}
	}
	var added []string
	for k := range s.Cast {
		if !slices.Contains(keys, k) {
			added = append(added, k)
		}
	}
	sort.Strings(added)
	return append(keys, added...)
}

// CastKeys is the cast in the order the file lists it.
func (s *Scene) CastKeys() []string { return s.castKeys() }

// beatNodes is the nodes with beats, in the scene's order, then any beats for a node it does not stage (Check
// reports those) so that nothing is lost.
func (s *Scene) beatNodes() []string {
	var nodes []string
	for _, n := range s.Nodes {
		if _, ok := s.Beats[n]; ok && !slices.Contains(nodes, n) {
			nodes = append(nodes, n)
		}
	}
	var stray []string
	for n := range s.Beats {
		if !slices.Contains(nodes, n) {
			stray = append(stray, n)
		}
	}
	sort.Strings(stray)
	return append(nodes, stray...)
}

func comma(i, n int) string {
	if i < n-1 {
		return ","
	}
	return ""
}

type field struct{ name, value string }

// fields is a struct's set fields as JSON, in declaration order, less the skipped names and those json ignores.
func fields(v reflect.Value, skip ...string) []field {
	var out []field
	t := v.Type()
	for i := range t.NumField() {
		f := t.Field(i)
		name, omit := jsonName(f)
		if omit || slices.Contains(skip, name) || v.Field(i).IsZero() {
			continue
		}
		out = append(out, field{name, encode(v.Field(i))})
	}
	return out
}

func jsonName(f reflect.StructField) (string, bool) {
	if !f.IsExported() {
		return "", true
	}
	tag, _, _ := strings.Cut(f.Tag.Get("json"), ",")
	if tag == "-" {
		return "", true
	}
	if tag == "" {
		tag = f.Name
	}
	return tag, false
}

var marshaler = reflect.TypeFor[json.Marshaler]()

// encode writes a value as JSON with a space after each comma and colon, a struct with its zero fields left out.
func encode(v reflect.Value) string {
	if v.Type().Implements(marshaler) {
		return raw(v.Interface())
	}
	switch v.Kind() {
	case reflect.Pointer, reflect.Interface:
		if v.IsNil() {
			return "null"
		}
		return encode(v.Elem())
	case reflect.Struct:
		var parts []string
		for _, f := range fields(v) {
			parts = append(parts, quote(f.name)+": "+f.value)
		}
		return "{" + strings.Join(parts, ", ") + "}"
	case reflect.Slice, reflect.Array:
		if v.Kind() == reflect.Slice && v.IsNil() {
			return "null"
		}
		parts := make([]string, v.Len())
		for i := range v.Len() {
			parts[i] = encode(v.Index(i))
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case reflect.Map:
		keys := v.MapKeys()
		sort.Slice(keys, func(i, j int) bool { return keys[i].String() < keys[j].String() })
		parts := make([]string, len(keys))
		for i, k := range keys {
			parts[i] = quote(k.String()) + ": " + encode(v.MapIndex(k))
		}
		return "{" + strings.Join(parts, ", ") + "}"
	}
	return raw(v.Interface())
}

func quote(s string) string { return raw(s) }

// raw is plain JSON, without escaping < > & (they show as written in the file), spaced as the files are.
func raw(x any) string {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(x); err != nil {
		panic(err)
	}
	return spaced(bytes.TrimSuffix(b.Bytes(), []byte("\n")))
}

// spaced puts a space after each comma and colon of compact JSON that is not inside a string.
func spaced(b []byte) string {
	var out strings.Builder
	in, esc := false, false
	for _, c := range b {
		out.WriteByte(c)
		switch {
		case esc:
			esc = false
		case in && c == '\\':
			esc = true
		case c == '"':
			in = !in
		case !in && (c == ',' || c == ':'):
			out.WriteByte(' ')
		}
	}
	return out.String()
}

// objectKeys lists the keys of a JSON object in the order they are written.
func objectKeys(raw []byte) ([]string, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	t, err := dec.Token()
	if err != nil {
		return nil, err
	}
	if d, ok := t.(json.Delim); !ok || d != '{' {
		return nil, fmt.Errorf("not a JSON object")
	}
	var keys []string
	for dec.More() {
		t, err := dec.Token()
		if err != nil {
			return nil, err
		}
		keys = append(keys, t.(string))
		var skip json.RawMessage
		if err := dec.Decode(&skip); err != nil {
			return nil, err
		}
	}
	return keys, nil
}
