package translate

import (
	"path/filepath"
	"testing"

	"cmd/go2lean/internal/golden"
)

// TestOtherModule translates the packages of the module in
// testdata/othermodule/app, which use github.com/acme/lib, a package of
// another module (replaced by testdata/othermodule/lib). go2lean does not
// translate code from other modules, so each use in package uses is an
// error that gives the options (#80), and package trusted, which uses it
// only in a function with //lean:trusted, translates. Run with -update to
// write the expected files.
func TestOtherModule(t *testing.T) {
	for _, pkg := range []string{"uses", "trusted"} {
		t.Run(pkg, func(t *testing.T) {
			dir := filepath.Join("testdata", "othermodule", "app", pkg)
			var gen string
			res, err := Dir(dir, Options{})
			if err == nil {
				gen = res.Gen
			}
			golden.Check(t, dir, gen, err)
		})
	}
}
