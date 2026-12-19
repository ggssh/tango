package main

import (
	_ "embed"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"cmd/go2lean/internal/translate"
)

//go:embed assets/lean-toolchain
var leanToolchain string

// lakefileTemplate is the lakefile.toml of a Go module. The Lean files are
// next to the Go files, so srcDir is the module root, and roots lists the
// Lean modules of the packages: go2lean gen adds them.
const lakefileTemplate = `name = "%[1]s"
defaultTargets = ["Verify"]

[leanOptions]
autoImplicit = false
# Std.WP, vcgen and the loop invariant syntax are experimental in Lean 4.36.
experimental.vcgen = true
experimental.intrinsic = true

[[require]]
name = "go2lean"
path = ".tangoverify/lean"

# The Lean files of each package are next to its Go files:
# <dir>/<pkg>_gen.lean (made by go2lean gen) and <dir>/<pkg>_proofs.lean.
[[lean_lib]]
name = "Verify"
srcDir = "."
# go2lean gen adds the Lean modules of each package that it translates. (They
# are roots, not globs: Lake 4.36 cannot read a glob with a name in «».)
roots = []
`

const tangoVerifyDocs = "https://github.com/ggssh/tango/blob/feature/tangoverify/doc/tangoverify.md"

// docsURL is the guide to writing contracts and fixing proofs.
func docsURL() string {
	return tangoVerifyDocs
}

// lakePackageName gives the name of the Lake package of a Go module: the
// last part of the module path.
func lakePackageName(modPath string) string {
	name := translate.LeanPart(modPath[strings.LastIndex(modPath, "/")+1:])
	if name == "go2lean" {
		// The name of the library that it requires.
		name += "_module"
	}
	return name
}

// initProject makes the Lake project of the Go module in dir, next to its
// go.mod. It does not change a file that is there, but it adds .lake/ and
// .tangoverify/ to a .gitignore that does not have them.
func initProject(dir, modPath string, stdout io.Writer) error {
	files := []struct{ name, content string }{
		{"lean-toolchain", leanToolchain},
		{"lakefile.toml", fmt.Sprintf(lakefileTemplate, lakePackageName(modPath))},
	}
	for _, f := range files {
		path := filepath.Join(dir, f.name)
		if _, err := os.Stat(path); err == nil {
			fmt.Fprintf(stdout, "%s: is there, not changed\n", displayPath(path))
			continue
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		if err := writeFile(path, f.content); err != nil {
			return err
		}
		fmt.Fprintf(stdout, "%s: made\n", displayPath(path))
	}
	ignore := filepath.Join(dir, ".gitignore")
	b, err := os.ReadFile(ignore)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	s := string(b)
	var added []string
	for _, entry := range []string{".lake/", ".tangoverify/"} {
		if strings.Contains("\n"+s, "\n"+entry) || strings.Contains("\n"+s, "\n/"+entry) {
			continue
		}
		if s != "" && !strings.HasSuffix(s, "\n") {
			s += "\n"
		}
		s += entry + "\n"
		added = append(added, entry)
	}
	if len(added) > 0 {
		if err := writeFile(ignore, s); err != nil {
			return err
		}
		for _, entry := range added {
			fmt.Fprintf(stdout, "%s: added %s\n", displayPath(ignore), entry)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "lean", "lakefile.toml")); err == nil {
		fmt.Fprintf(stdout, "\n%s has a Lean project of an older go2lean. Move each proof file\n"+
			"lean/<Root>/Proofs/<Pkg>.lean to <dir>/<pkg>_proofs.lean, change its imports and its\n"+
			"namespace to the names in the <pkg>_gen.lean that go verify gen writes, and remove lean/.\n\n",
			displayPath(filepath.Join(dir, "lean")))
	}
	if _, err := syncLeanLibrary(dir); err != nil {
		return err
	}
	fmt.Fprintln(stdout, "Next: add //lean: contracts to your Go functions, then run go verify quick ./... or go verify proof ./...")
	fmt.Fprintln(stdout, "Coding agents and people: read the docs here:", docsURL())
	return nil
}
