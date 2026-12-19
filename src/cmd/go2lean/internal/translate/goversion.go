package translate

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"go/version"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// go2lean reads the export data that the go command writes for the
// dependencies. A go2lean that was built with an older Go cannot read the
// export data of a newer Go: the reader panics ("export data version 4 is
// greater than maximum supported version 2"). So go2lean compares the Go
// version that the module needs with its own before it runs go list, and
// it recovers from that panic in case the comparison misses a case (issue
// #112).

// goModVersion finds the go.mod of the module of dir and gives the Go
// version that the module needs: the larger of its go line and its
// toolchain line (the go command builds with at least the toolchain), in
// the form "go1.27.0". what is the line that gives it, as in go.mod. If
// there is no go.mod or no version, it returns "".
func goModVersion(dir string) (v, what, gomod string) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", "", ""
	}
	for d := abs; ; d = filepath.Dir(d) {
		p := filepath.Join(d, "go.mod")
		b, err := os.ReadFile(p)
		if err == nil {
			v, what = goModLines(b)
			return v, what, p
		}
		if filepath.Dir(d) == d {
			return "", "", ""
		}
	}
}

// goModLines reads the go and toolchain lines of a go.mod file.
func goModLines(b []byte) (v, what string) {
	s := bufio.NewScanner(bytes.NewReader(b))
	for s.Scan() {
		line, _, _ := strings.Cut(s.Text(), "//")
		f := strings.Fields(line)
		if len(f) != 2 {
			continue
		}
		var w string
		switch f[0] {
		case "go":
			w = "go" + f[1]
		case "toolchain":
			w = f[1]
		default:
			continue
		}
		if !version.IsValid(w) {
			continue
		}
		if v == "" || version.Compare(w, v) > 0 {
			v, what = w, f[0]+" "+f[1]
		}
	}
	return v, what
}

// CheckGoVersion gives an error if the module of dir needs a newer
// language version of Go (major.minor) than the Go that go2lean was built
// with. Run it before the go command, which
// can switch to the newer Go of the module (GOTOOLCHAIN).
func CheckGoVersion(dir string) error {
	return checkGoVersionOf(dir, runtime.Version())
}

func checkGoVersionOf(dir, built string) error {
	if !version.IsValid(built) {
		// A development build of Go: the comparison means nothing, and
		// the panic is recovered.
		return nil
	}
	need, what, gomod := goModVersion(dir)
	// The format of export data changes only between minor releases, so
	// only the language versions (go1.24) are compared: a go2lean built
	// with go1.24.7 reads the export data of go1.24.9.
	if need == "" || version.Compare(version.Lang(need), version.Lang(built)) <= 0 {
		return nil
	}
	return newerGoError(fmt.Sprintf("the module needs %s (%s: %s)", need, gomod, what), built)
}

// ErrNewerGo is the error when the module needs a newer Go than the Go
// that go2lean was built with. The same error comes for each package, so
// go2lean stops at the first one.
var ErrNewerGo = errors.New("the module needs a newer Go than go2lean was built with")

type newerGo struct{ msg string }

func (e *newerGo) Error() string        { return e.msg }
func (e *newerGo) Is(target error) bool { return target == ErrNewerGo }

// newerGoError is the error for a module that needs a newer Go.
func newerGoError(need, built string) error {
	return &newerGo{fmt.Sprintf("%s, and go2lean was built with %s, which cannot read the export data of a newer Go.\n"+
		"Rebuild the Tango toolchain and its go2lean tool with the newer Go: run `(cd src && ./make.bash)` using the newer Go.", need, built)}
}

// exportDataError is the error for a panic of the reader of export data.
func exportDataError(r any, dir string) error {
	need := "the export data of a dependency could not be read (" + fmt.Sprint(r) + "); the go command is probably newer than go2lean"
	if v, what, gomod := goModVersion(dir); v != "" {
		need += fmt.Sprintf(" (the module needs %s, %s: %s)", v, gomod, what)
	}
	return newerGoError(need, runtime.Version())
}
