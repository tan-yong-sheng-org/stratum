package docslint

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// jsonObject is a decoded JSON schema.
type jsonObject = map[string]any

// repoRoot returns the repository root, found by walking up to go.mod.
func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("no go.mod above the test directory")
		}
		dir = parent
	}
}

// readRepoFile reads a file from the repository.
func readRepoFile(t *testing.T, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(repoRoot(t), rel))
	if err != nil {
		t.Fatalf("read %s: %v", rel, err)
	}
	return string(data)
}

// loadSchema reads and decodes a JSON schema from the repository.
func loadSchema(t *testing.T, rel string) jsonObject {
	t.Helper()
	var out jsonObject
	if err := json.Unmarshal([]byte(readRepoFile(t, rel)), &out); err != nil {
		t.Fatalf("parse %s: %v", rel, err)
	}
	return out
}

// deref follows a $ref until it reaches the schema it names.
func deref(node any, root jsonObject) jsonObject {
	for i := 0; i < 10; i++ {
		obj, ok := node.(jsonObject)
		if !ok {
			return nil
		}
		ref, ok := obj["$ref"].(string)
		if !ok {
			return obj
		}
		parts := strings.Split(ref, "/")
		name := parts[len(parts)-1]
		container := root
		if len(parts) >= 3 && parts[1] == "$defs" {
			container, _ = root["$defs"].(jsonObject)
		}
		next, ok := container[name].(jsonObject)
		if !ok {
			return nil
		}
		node = next
	}
	return nil
}

// hasNamedChildren reports whether a schema names its own properties.
func hasNamedChildren(root jsonObject, node any) bool {
	obj := deref(node, root)
	if obj == nil {
		return false
	}
	props, _ := obj["properties"].(jsonObject)
	return len(props) > 0
}

// openObjectProperties returns the names of the properties of a schema
// that hold free-form keys: objects that name no property of their own
// and constrain no value.
func openObjectProperties(root jsonObject, node jsonObject) []string {
	obj := deref(node, root)
	if obj == nil {
		return nil
	}
	props, _ := obj["properties"].(jsonObject)
	var out []string
	for name, sub := range props {
		if isUnconstrainedObject(root, sub) {
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out
}

// allowsObject reports whether a schema can hold an object.
//
// A schema names one type or a list of them. A list that names no
// object holds no object, so nothing can sit under it.
func allowsObject(obj jsonObject) bool {
	switch kind := obj["type"].(type) {
	case string:
		return kind == "object"
	case []any:
		for _, k := range kind {
			if s, ok := k.(string); ok && s == "object" {
				return true
			}
		}
		return false
	}
	return true
}

// isUnconstrainedObject reports whether a schema accepts any key under it
// with any value: it is an object that names no property of its own and
// sets no additionalProperties schema.
//
// A typed map is not unconstrained. It takes any key, but its values
// are constrained, so a path may not reach past them. A boolean
// additionalProperties says the same: false closes the object, true
// leaves it open.
func isUnconstrainedObject(root jsonObject, node any) bool {
	obj := deref(node, root)
	if obj == nil {
		return false
	}
	if !allowsObject(obj) {
		return false
	}
	if hasNamedChildren(root, obj) {
		return false
	}
	ap, ok := obj["additionalProperties"]
	if !ok {
		return true
	}
	open, isBool := ap.(bool)
	return isBool && open
}

// isPlaceholder reports whether a path segment names a position rather
// than a key: "<m>", "<i>", "<name>".
func isPlaceholder(seg string) bool {
	if len(seg) < 3 || seg[0] != '<' || seg[len(seg)-1] != '>' {
		return false
	}
	inner := seg[1 : len(seg)-1]
	return !strings.Contains(inner, "<") && !strings.Contains(inner, ">")
}

// resolveKey reports whether a documented key path exists in a schema.
//
// A literal segment must be a named property. Failing that, the object
// decides: a closed object takes no key, an open one takes any, and a
// typed map takes any key but constrains the value, so a path may not
// reach past it.
//
// A placeholder names a position in a map, so it descends into the
// values of the map; when the parent names its properties, the
// placeholder must name the one free-form property the parent has, and
// a parent with two free-form properties is ambiguous and rejected.
func resolveKey(root jsonObject, path string) bool {
	var node any = root
	for _, seg := range strings.Split(path, ".") {
		obj := deref(node, root)
		if obj == nil {
			return false
		}
		if isPlaceholder(seg) {
			if hasNamedChildren(root, obj) {
				opens := openObjectProperties(root, obj)
				if len(opens) == 1 {
					props, _ := obj["properties"].(jsonObject)
					node = props[opens[0]]
					continue
				}
				if len(opens) > 1 {
					return false
				}
			}
			ap, ok := obj["additionalProperties"]
			if !ok {
				// A free-form object: any key is allowed.
				return isUnconstrainedObject(root, obj)
			}
			if flag, isBool := ap.(bool); isBool {
				return flag
			}
			node = ap
			continue
		}
		props, _ := obj["properties"].(jsonObject)
		if sub, ok := props[seg]; ok {
			node = sub
			continue
		}
		ap, ok := obj["additionalProperties"]
		if ok {
			if flag, isBool := ap.(bool); isBool {
				// A boolean additionalProperties: true admits any key,
				// false closes the object.
				return flag
			}
			node = ap
			continue
		}
		if isUnconstrainedObject(root, obj) {
			// A free-form object: any key is allowed.
			return true
		}
		return false
	}
	return true
}

// schemaLeaves returns the config key paths a schema accepts, written
// without the placeholders: "machines.profile", "origins.type".
func schemaLeaves(root jsonObject) []string {
	var out []string
	props, _ := root["properties"].(jsonObject)
	for name, sub := range props {
		out = append(out, leaves(root, sub, name+".")...)
	}
	sort.Strings(out)
	return out
}

func leaves(root jsonObject, node any, prefix string) []string {
	obj := deref(node, root)
	if obj == nil {
		return nil
	}
	props, _ := obj["properties"].(jsonObject)
	if len(props) == 0 {
		if ap, ok := obj["additionalProperties"]; ok {
			if hasNamedChildren(root, ap) {
				// The map holds named values: the path does not grow.
				return leaves(root, ap, prefix)
			}
		}
		return []string{strings.TrimSuffix(prefix, ".")}
	}
	var out []string
	for name, sub := range props {
		out = append(out, leaves(root, sub, prefix+name+".")...)
	}
	return out
}

// loaderPaths returns the config key paths the loader accepts, taken
// from the toml tags of the loader structs.
func loaderPaths() []string {
	var out []string
	walkLoader(reflect.TypeOf(config.Config{}), "", &out)
	sort.Strings(out)
	return out
}

func walkLoader(t reflect.Type, prefix string, out *[]string) {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return
	}
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		tag := f.Tag.Get("toml")
		if tag == "-" {
			continue
		}
		if tag == "" {
			if f.Anonymous {
				walkLoader(f.Type, prefix, out)
			}
			continue
		}
		name := strings.Split(tag, ",")[0]
		child := prefix + name
		ft := f.Type
		for ft.Kind() == reflect.Pointer {
			ft = ft.Elem()
		}
		switch ft.Kind() {
		case reflect.Struct:
			walkLoader(ft, child+".", out)
		case reflect.Map:
			et := ft.Elem()
			for et.Kind() == reflect.Pointer {
				et = et.Elem()
			}
			if et.Kind() == reflect.Struct {
				walkLoader(et, child+".", out)
				continue
			}
			*out = append(*out, child)
		default:
			*out = append(*out, child)
		}
	}
}

// kindConstants returns the component kinds the code declares, read
// from the Kind constants in the config package.
func kindConstants(t *testing.T, rel string) []string {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, filepath.Join(repoRoot(t), rel), nil, 0)
	if err != nil {
		t.Fatalf("parse %s: %v", rel, err)
	}
	var out []string
	for _, decl := range f.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.CONST {
			continue
		}
		for _, spec := range gd.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for i, name := range vs.Names {
				if !strings.HasPrefix(name.Name, "Kind") || i >= len(vs.Values) {
					continue
				}
				lit, ok := vs.Values[i].(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					continue
				}
				value, err := strconv.Unquote(lit.Value)
				if err != nil {
					continue
				}
				out = append(out, value)
			}
		}
	}
	sort.Strings(out)
	return out
}

// enumValues returns the values of a named enum in a schema. The enum
// may sit on the property itself or on the items of an array.
func enumValues(root jsonObject, path ...string) []string {
	var node any = root
	for _, seg := range path {
		obj := deref(node, root)
		if obj == nil {
			return nil
		}
		props, _ := obj["properties"].(jsonObject)
		sub, ok := props[seg]
		if !ok {
			return nil
		}
		node = sub
	}
	obj := deref(node, root)
	if obj == nil {
		return nil
	}
	if items, ok := obj["items"]; ok {
		if inner := deref(items, root); inner != nil {
			obj = inner
		}
	}
	raw, _ := obj["enum"].([]any)
	var out []string
	for _, v := range raw {
		s, ok := v.(string)
		if !ok {
			continue
		}
		out = append(out, s)
	}
	return out
}
