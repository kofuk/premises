package entity

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEventCodeTranslations(t *testing.T) {
	// Read the declared constants so new codes need no separate test list.
	fset := token.NewFileSet()
	var files []*ast.File
	for _, name := range []string{"commontypes.go", "codes.go"} {
		file, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, file)
	}
	var config types.Config
	pkg, err := config.Check("entity", fset, files, nil)
	if err != nil {
		t.Fatal(err)
	}
	eventCode := pkg.Scope().Lookup("EventCode").Type()
	keys := make(map[string]string)
	for _, name := range pkg.Scope().Names() {
		c, ok := pkg.Scope().Lookup(name).(*types.Const)
		if ok && types.Identical(c.Type(), eventCode) {
			keys[name] = "status.code_" + c.Val().ExactString()
		}
	}
	if len(keys) == 0 {
		t.Fatal("no EventCode constants found")
	}

	locales, err := filepath.Glob("../../../frontend/src/i18n/*.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(locales) == 0 {
		t.Fatal("no frontend translations found")
	}
	for _, path := range locales {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var translations map[string]string
		if err := json.Unmarshal(data, &translations); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		for name, key := range keys {
			if strings.TrimSpace(translations[key]) == "" {
				t.Errorf("%s: missing translation %q for %s", path, key, name)
			}
		}
	}
}
