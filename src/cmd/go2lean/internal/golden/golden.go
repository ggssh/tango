// Package golden runs golden tests for the translator.
//
// Each test case is a directory with an input file, input.go, and one of:
//
//   - expected.lean: the Lean output that the translator must make.
//   - expected.err: the error that the translator must give. The translator
//     must not drop Go code that a contract reaches and that it cannot
//     translate.
//
// A test case can also be a directory that a test of its own translates
// (see Check), as a package of a module is.
//
// Run the tests with -update to write the expected files from the actual
// results. Then examine the diff before you commit it.
package golden

import (
	"flag"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "write the expected files from the actual results")

const (
	inputFile    = "input.go"
	expectedLean = "expected.lean"
	expectedErr  = "expected.err"
)

// TranslateFunc translates the Go source of one test case to Lean, or returns
// an error.
type TranslateFunc func(src []byte) (string, error)

// Run runs one subtest for each directory in root that has an input.go file.
func Run(t *testing.T, root string, translate TranslateFunc) {
	t.Helper()
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, e := range entries {
		dir := filepath.Join(root, e.Name())
		if !e.IsDir() {
			continue
		}
		if _, err := os.Stat(filepath.Join(dir, inputFile)); err != nil {
			continue
		}
		n++
		t.Run(e.Name(), func(t *testing.T) { runCase(t, dir, translate) })
	}
	if n == 0 {
		t.Fatalf("no test cases in %s", root)
	}
}

func runCase(t *testing.T, dir string, translate TranslateFunc) {
	src, err := os.ReadFile(filepath.Join(dir, inputFile))
	if err != nil {
		t.Fatal(err)
	}
	got, terr := translate(src)
	Check(t, dir, got, terr)
}

// Check compares the output of a translation, or its error, with the
// expected file in dir, or writes it with -update. A test whose input is
// not one input.go file (a module, for example) calls it itself.
func Check(t *testing.T, dir, got string, terr error) {
	t.Helper()
	if *update {
		writeExpected(t, dir, got, terr)
		return
	}

	wantLean, leanErr := os.ReadFile(filepath.Join(dir, expectedLean))
	wantErr, errErr := os.ReadFile(filepath.Join(dir, expectedErr))
	switch {
	case leanErr == nil && errErr == nil:
		t.Fatalf("%s has both %s and %s; keep one", dir, expectedLean, expectedErr)
	case leanErr == nil:
		if terr != nil {
			t.Fatalf("translate: unexpected error: %v", terr)
		}
		if got != string(wantLean) {
			t.Errorf("output is not equal to %s (run with -update to accept):\n%s",
				expectedLean, diff(string(wantLean), got))
		}
	case errErr == nil:
		if terr == nil {
			t.Fatalf("translate: no error; want %q", strings.TrimSpace(string(wantErr)))
		}
		if strings.TrimSpace(terr.Error()) != strings.TrimSpace(string(wantErr)) {
			t.Errorf("error = %q; want %q", terr.Error(), strings.TrimSpace(string(wantErr)))
		}
	default:
		t.Fatalf("%s has no %s or %s; run with -update to make one", dir, expectedLean, expectedErr)
	}
}

func writeExpected(t *testing.T, dir, got string, terr error) {
	t.Helper()
	keep, drop := expectedLean, expectedErr
	content := got
	if terr != nil {
		keep, drop = expectedErr, expectedLean
		content = terr.Error() + "\n"
	}
	if err := os.WriteFile(filepath.Join(dir, keep), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dir, drop)); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
}

// diff gives the first line that is different, with its line number.
// It is sufficient to find a change; use git diff after -update for the rest.
func diff(want, got string) string {
	w, g := strings.Split(want, "\n"), strings.Split(got, "\n")
	for i := 0; i < len(w) || i < len(g); i++ {
		var wl, gl string
		if i < len(w) {
			wl = w[i]
		}
		if i < len(g) {
			gl = g[i]
		}
		if wl != gl {
			return "line " + strconv.Itoa(i+1) + ":\n  want: " + wl + "\n  got:  " + gl
		}
	}
	return "(no line is different; check the line endings)"
}
