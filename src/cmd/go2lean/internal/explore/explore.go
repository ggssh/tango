// Package explore runs the bounded check of the concurrent programs of a
// package (the //lean:system functions): it searches all the interleavings
// for a deadlock or a panic, and prints the steps to it with their Go
// positions. It is the TLC of go2lean; the proof stub (S.safe) is the proof.
package explore

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"cmd/go2lean/internal/translate"
)

// Result is the output of the check of one system.
type Result struct {
	System string
	OK     bool
	Output string
}

// Run checks each system of the package in dir. leanDir is a Lean project
// with the Go2Lean library built.
func Run(dir, leanDir string) ([]Result, error) {
	res, err := translate.Dir(dir, translate.Options{})
	if err != nil {
		return nil, err
	}
	var out []Result
	for _, sys := range res.Systems {
		gen := strings.TrimSuffix(strings.TrimSpace(res.Gen), "end "+res.Namespace)
		src := gen + "\nend " + res.Namespace + "\n\ndef main : IO UInt32 := Go2Lean.Conc.explore " +
			res.Namespace + "." + sys + ".system\n"
		tmp, err := os.MkdirTemp("", "go2lean-explore")
		if err != nil {
			return nil, err
		}
		file := filepath.Join(tmp, "Explore.lean")
		if err := os.WriteFile(file, []byte(src), 0o644); err != nil {
			return nil, err
		}
		cmd := exec.Command("lake", "env", "lean", "--run", file)
		cmd.Dir = leanDir
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		runErr := cmd.Run()
		os.RemoveAll(tmp)
		if runErr != nil && !strings.Contains(stdout.String(), "DEADLOCK") && !strings.Contains(stdout.String(), "PANIC") {
			return nil, fmt.Errorf("%s: lean: %v\n%s%s", sys, runErr, stdout.String(), stderr.String())
		}
		out = append(out, Result{System: sys, OK: runErr == nil, Output: stdout.String()})
	}
	return out, nil
}
