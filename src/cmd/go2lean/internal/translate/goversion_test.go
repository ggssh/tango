package translate

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestNewerGo checks that a module that needs a newer Go than go2lean was
// built with is a clear error, before go list runs (#112).
func TestNewerGo(t *testing.T) {
	dir := filepath.Join("testdata", "newergo", "p")
	for name, f := range map[string]func() error{
		"Dir":   func() error { _, err := Dir(dir, Options{}); return err },
		"Needs": func() error { _, err := Needs(dir, Options{}); return err },
	} {
		err := f()
		if err == nil {
			t.Fatalf("%s: no error", name)
		}
		for _, want := range []string{"needs go1.999", "go.mod: go 1.999", "built with " + runtime.Version(), "Rebuild the Tango toolchain", "./make.bash"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("%s: error %q has no %q", name, err, want)
			}
		}
	}
}

func TestGoModLines(t *testing.T) {
	for _, tc := range []struct{ in, v, what string }{
		{"module m\n\ngo 1.24\n", "go1.24", "go 1.24"},
		{"module m\n\ngo 1.24\n\ntoolchain go1.27.1 // pinned\n", "go1.27.1", "toolchain go1.27.1"},
		{"module m\n\ngo 1.27.0\ntoolchain go1.25.0\n", "go1.27.0", "go 1.27.0"},
		{"module m\n", "", ""},
	} {
		v, what := goModLines([]byte(tc.in))
		if v != tc.v || what != tc.what {
			t.Errorf("goModLines(%q) = %q, %q; want %q, %q", tc.in, v, what, tc.v, tc.what)
		}
	}
	dir := filepath.Join("testdata", "newergo", "p")
	if err := checkGoVersionOf(dir, "go1.999.0"); err != nil {
		t.Errorf("built with go1.999.0: %v", err)
	}
	if err := checkGoVersionOf(dir, "devel go1.30-abcdef"); err != nil {
		t.Errorf("a development build: %v", err)
	}
	if err := checkGoVersionOf(dir, "go1.24.7"); err == nil {
		t.Error("built with go1.24.7: no error")
	}
}

// TestGoVersionLang checks that only the language version (major.minor) is
// compared: the format of export data changes only between minor releases.
func TestGoVersionLang(t *testing.T) {
	for _, tc := range []struct {
		gomod, built string
		wantErr      bool
	}{
		{"module m\n\ngo 1.24\n\ntoolchain go1.24.9\n", "go1.24.7", false}, // a newer patch
		{"module m\n\ngo 1.24.9\n", "go1.24.7", false},
		{"module m\n\ngo 1.24\n", "go1.24.7", false},
		{"module m\n\ngo 1.24\n\ntoolchain go1.25.0\n", "go1.24.7", true}, // a newer minor
		{"module m\n\ngo 1.25rc1\n", "go1.24.7", true},
		{"module m\n\ngo 1.26\n", "go1.27.0", false},
	} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(tc.gomod), 0o644); err != nil {
			t.Fatal(err)
		}
		err := checkGoVersionOf(dir, tc.built)
		if (err != nil) != tc.wantErr {
			t.Errorf("%q, built with %s: error %v, want error %v", tc.gomod, tc.built, err, tc.wantErr)
		}
		if err != nil && !errors.Is(err, ErrNewerGo) {
			t.Errorf("%q: error %v is not ErrNewerGo", tc.gomod, err)
		}
	}
}

// panicImporter panics as the reader of export data does on the export
// data of a newer Go.
type panicImporter struct{}

func (panicImporter) Import(path string) (*types.Package, error) {
	panic(fmt.Errorf("cannot decode %q, export data version 4 is greater than maximum supported version 2", path))
}

// TestExportDataPanic checks that a panic of the reader of export data,
// which the comparison of versions can miss, is a clear error (#112).
func TestExportDataPanic(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "p.go", "package p\n\nimport \"strings\"\n\nvar _ = strings.ToUpper\n", 0)
	if err != nil {
		t.Fatal(err)
	}
	conf := &types.Config{Importer: panicImporter{}}
	_, err = checkTypes(conf, "p", fset, []*ast.File{f}, &types.Info{}, filepath.Join("testdata", "newergo", "p"))
	if err == nil {
		t.Fatal("no error")
	}
	for _, want := range []string{"export data version 4", "go1.999", "built with " + runtime.Version(), "Rebuild the Tango toolchain"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q has no %q", err, want)
		}
	}
	// Another panic is not hidden.
	conf.Importer = otherPanic{}
	defer func() {
		if r := recover(); r == nil || !errors.Is(r.(error), errOther) {
			t.Errorf("recover() = %v, want errOther", r)
		}
	}()
	checkTypes(conf, "p", fset, []*ast.File{f}, &types.Info{}, "")
}

var errOther = errors.New("other")

type otherPanic struct{}

func (otherPanic) Import(string) (*types.Package, error) { panic(errOther) }
