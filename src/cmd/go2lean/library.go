package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func checkLeanTools() error {
	for _, tool := range []string{"lake", "lean"} {
		if _, err := exec.LookPath(tool); err != nil {
			return fmt.Errorf("%s not found in PATH; install elan from https://github.com/leanprover/elan and open a new shell", tool)
		}
	}
	return nil
}

const (
	upstreamRevision = "b15198212280132adb19092b5cde428217111076"
	leanLibraryEnv   = "TANGO_GO2LEAN_LIB"
	leanLibraryDir   = ".tangoverify/lean"
	leanLibraryStamp = ".tangoverify/lean.sha256"
)

// bundledLeanLibrary returns the Go2Lean Lean library shipped with Tango.
func bundledLeanLibrary() (string, error) {
	var candidates []string
	if p := os.Getenv(leanLibraryEnv); p != "" {
		candidates = append(candidates, p)
	}
	if root := runtime.GOROOT(); root != "" {
		candidates = append(candidates, filepath.Join(root, "src", "cmd", "go2lean", "lean"))
	}
	if wd, err := os.Getwd(); err == nil {
		candidates = append(candidates, filepath.Join(wd, "lean"))
	}
	for _, p := range candidates {
		abs, err := filepath.Abs(p)
		if err != nil {
			continue
		}
		if info, err := os.Stat(filepath.Join(abs, "Go2Lean.lean")); err == nil && !info.IsDir() {
			return abs, nil
		}
	}
	return "", fmt.Errorf("cannot find the bundled Go2Lean Lean library (expected under $GOROOT/src/cmd/go2lean/lean); set %s to its directory", leanLibraryEnv)
}

// syncLeanLibrary copies the bundled Lean library into moduleDir/.tangoverify/lean.
func syncLeanLibrary(moduleDir string) (string, error) {
	src, err := bundledLeanLibrary()
	if err != nil {
		return "", err
	}
	digest, err := treeDigest(src)
	if err != nil {
		return "", err
	}
	dest := filepath.Join(moduleDir, filepath.FromSlash(leanLibraryDir))
	stamp := filepath.Join(moduleDir, filepath.FromSlash(leanLibraryStamp))
	if b, err := os.ReadFile(stamp); err == nil && strings.TrimSpace(string(b)) == digest {
		if _, err := os.Stat(filepath.Join(dest, "Go2Lean.lean")); err == nil {
			return dest, nil
		}
	}
	parent := filepath.Dir(dest)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return "", err
	}
	tmp, err := os.MkdirTemp(parent, "lean-")
	if err != nil {
		return "", err
	}
	if err := os.Chmod(tmp, 0o755); err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	if err := copyTree(src, tmp); err != nil {
		return "", err
	}
	if err := os.RemoveAll(dest); err != nil {
		return "", err
	}
	if err := os.Rename(tmp, dest); err != nil {
		return "", err
	}
	if err := os.WriteFile(stamp, []byte(digest+"\n"), 0o644); err != nil {
		return "", err
	}
	return dest, nil
}

func treeDigest(root string) (string, error) {
	h := sha256.New()
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".lake", "lake-packages", ".git", "__pycache__":
				if path != root {
					return filepath.SkipDir
				}
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		fmt.Fprintf(h, "%s\x00%d\x00", filepath.ToSlash(rel), len(b))
		_, _ = h.Write(b)
		return nil
	})
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		if d.IsDir() {
			if d.Name() == ".lake" || d.Name() == "lake-packages" || d.Name() == ".git" || d.Name() == "__pycache__" {
				return filepath.SkipDir
			}
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		if !d.Type().IsRegular() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		outPath := filepath.Join(dst, rel)
		if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
			return err
		}
		mode := info.Mode().Perm()
		if mode == 0 {
			mode = 0o644
		}
		out, err := os.OpenFile(outPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
		if err != nil {
			in.Close()
			return err
		}
		_, copyErr := io.Copy(out, in)
		in.Close()
		if copyErr != nil {
			out.Close()
			return copyErr
		}
		return out.Close()
	})
}
