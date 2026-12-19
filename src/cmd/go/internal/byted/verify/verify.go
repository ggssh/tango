// Copyright 2026 ByteDance Ltd. and/or its affiliates. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package verify implements the "go verify" command.
package verify

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"cmd/go/internal/base"
	"cmd/go/internal/cfg"
)

const upstreamRevision = "b15198212280132adb19092b5cde428217111076"

// CmdVerify is the "go verify" command group.
var CmdVerify = &base.Command{
	UsageLine: "go verify",
	Short:     "verify Go code with go2lean and Lean 4",
	Long: "Verify runs go2lean on packages with //lean: contracts.\n\n" +
		"The commands are:\n" +
		"\tinit     initialize the Lean project for the current module\n" +
		"\tgen      translate Go packages into Lean models\n" +
		"\tneeds    list missing models and unsupported constructs\n" +
		"\tquick    run needs, differential tests and concurrent exploration\n" +
		"\tproof    generate models and check Lean proofs and axioms\n" +
		"\trun-diff compare Go implementations with their Lean models\n" +
		"\texplore  search concurrent programs for deadlocks\n" +
		"\trefute   prove that a contract is false for the given input\n" +
		"\tversion  print verifier versions\n\n" +
		"See 'go help verify' and doc/tangoverify.md for details.\n",
}

var (
	cmdInit    = &base.Command{UsageLine: "go verify init", Short: "initialize the Lean project", Long: "Init creates lakefile.toml, lean-toolchain and the local Go2Lean library for the current module."}
	cmdGen     = &base.Command{UsageLine: "go verify gen [packages]", Short: "translate Go into Lean models", Long: "Gen translates the named packages into Lean models and creates missing proof stubs."}
	cmdNeeds   = &base.Command{UsageLine: "go verify needs [flags] [packages]", Short: "list translation blockers", Long: "Needs lists missing standard-library models and unsupported Go constructs reached by contracts."}
	cmdQuick   = &base.Command{UsageLine: "go verify quick [flags] [packages]", Short: "run fast verification checks", Long: "Quick checks that contracts are translatable, runs differential tests and explores concurrent systems without checking full proofs."}
	cmdProof   = &base.Command{UsageLine: "go verify proof [flags] [packages]", Short: "check Lean proofs", Long: "Proof generates Lean models, builds all proofs and rejects sorry or unexpected axioms."}
	cmdDiff    = &base.Command{UsageLine: "go verify run-diff [flags] [packages]", Short: "compare Go and Lean behavior", Long: "Run-diff executes Go functions and their Lean models on generated inputs and reports differences."}
	cmdExplore = &base.Command{UsageLine: "go verify explore [packages]", Short: "search concurrent systems", Long: "Explore performs a bounded search for deadlocks and panics in //lean:system programs."}
	cmdRefute  = &base.Command{UsageLine: "go verify refute [flags] pkg.Func [args...]", Short: "prove a contract is false", Long: "Refute checks a concrete input in Go and the Lean model and proves that the contract is false for it."}
	cmdVersion = &base.Command{UsageLine: "go verify version", Short: "print verifier versions", Long: "Version prints the go2lean, Lean and platform versions used by go verify."}

	needsAll   bool
	needsJSON  bool
	quickJSON  bool
	proofJSON  bool
	diffCases  int
	diffSeed   int64
	refuteKeep bool
)

func init() {
	cmdNeeds.Flag.BoolVar(&needsAll, "all", false, "inspect all code, not only code reached by contracts")
	cmdNeeds.Flag.BoolVar(&needsJSON, "json", false, "print machine-readable JSON")
	cmdQuick.Flag.BoolVar(&quickJSON, "json", false, "print machine-readable JSON")
	cmdProof.Flag.BoolVar(&proofJSON, "json", false, "print machine-readable JSON")
	cmdDiff.Flag.IntVar(&diffCases, "cases", 0, "number of generated inputs per function")
	cmdDiff.Flag.Int64Var(&diffSeed, "seed", 0, "random seed for generated inputs")
	cmdRefute.Flag.BoolVar(&refuteKeep, "keep", false, "write the refutation theorem to a Lean file")

	cmdInit.Run = runInit
	cmdGen.Run = runGen
	cmdNeeds.Run = runNeeds
	cmdQuick.Run = runQuick
	cmdProof.Run = runProof
	cmdDiff.Run = runDiff
	cmdExplore.Run = runExplore
	cmdRefute.Run = runRefute
	cmdVersion.Run = runVersion

	CmdVerify.Commands = []*base.Command{
		cmdInit,
		cmdGen,
		cmdNeeds,
		cmdQuick,
		cmdProof,
		cmdDiff,
		cmdExplore,
		cmdRefute,
		cmdVersion,
	}
}

type stepResult struct {
	Name       string `json:"name"`
	OK         bool   `json:"ok"`
	ExitCode   int    `json:"exitCode"`
	DurationMs int64  `json:"durationMs"`
	Output     string `json:"output,omitempty"`
}

type verifyReport struct {
	Mode     string       `json:"mode"`
	Packages []string     `json:"packages"`
	OK       bool         `json:"ok"`
	Steps    []stepResult `json:"steps"`
}

type needsReport struct {
	Models       []json.RawMessage `json:"models"`
	OtherModules []json.RawMessage `json:"otherModules"`
	Unsupported  []json.RawMessage `json:"unsupported"`
	SharedMemory []json.RawMessage `json:"sharedMemory"`
	Other        []json.RawMessage `json:"other"`
	Packages     []json.RawMessage `json:"packages"`
}

func (r needsReport) blocked() bool {
	return len(r.Models)+len(r.OtherModules)+len(r.Unsupported)+len(r.SharedMemory)+len(r.Other)+len(r.Packages) > 0
}

func runInit(ctx context.Context, cmd *base.Command, args []string) {
	if len(args) != 0 {
		cmd.Usage()
		return
	}
	base.SetExitStatus(runInherited(ctx, "init"))
}

func runGen(ctx context.Context, cmd *base.Command, args []string) {
	if len(args) == 0 {
		cmd.Usage()
		return
	}
	base.SetExitStatus(runInherited(ctx, append([]string{"gen"}, args...)...))
}

func runNeeds(ctx context.Context, cmd *base.Command, args []string) {
	if len(args) == 0 {
		cmd.Usage()
		return
	}
	base.SetExitStatus(runInherited(ctx, needsArgs(needsJSON, args)...))
}

func needsArgs(asJSON bool, packages []string) []string {
	args := []string{"needs"}
	if needsAll {
		args = append(args, "-all")
	}
	if asJSON {
		args = append(args, "-json")
	}
	return append(args, packages...)
}

func runQuick(ctx context.Context, cmd *base.Command, args []string) {
	if len(args) == 0 {
		cmd.Usage()
		return
	}
	rep := verifyReport{Mode: "quick", Packages: args}
	needsOut, needsCode, d := runCaptured(ctx, needsArgs(true, args)...)
	var nr needsReport
	parseErr := json.Unmarshal(needsOut, &nr)
	needsOK := needsCode == 0 && parseErr == nil && !nr.blocked()
	step := stepResult{Name: "needs", OK: needsOK, ExitCode: needsCode, DurationMs: d.Milliseconds()}
	if !needsOK {
		if needsCode == 0 {
			step.ExitCode = 1
		}
		step.Output = string(needsOut)
		rep.Steps = append(rep.Steps, step)
		if quickJSON {
			emitReport(rep, false)
		} else {
			// Print the human-readable diagnosis when the child only produced JSON.
			_, _, _ = runCapturedHuman(ctx, needsArgs(false, args)...)
		}
		base.SetExitStatus(1)
		return
	}
	rep.Steps = append(rep.Steps, step)
	for _, name := range []string{"run-diff", "explore"} {
		out, code, d := runCaptured(ctx, append([]string{name}, args...)...)
		ok := code == 0
		s := stepResult{Name: name, OK: ok, ExitCode: code, DurationMs: d.Milliseconds()}
		if !ok {
			s.Output = string(out)
		}
		rep.Steps = append(rep.Steps, s)
		if !quickJSON && len(out) > 0 {
			os.Stdout.Write(out)
		}
		if !ok {
			if quickJSON {
				emitReport(rep, false)
			}
			base.SetExitStatus(1)
			return
		}
	}
	if quickJSON {
		emitReport(rep, true)
	} else {
		fmt.Fprintln(os.Stdout, "go verify quick: ok")
	}
}

func runProof(ctx context.Context, cmd *base.Command, args []string) {
	if len(args) == 0 {
		cmd.Usage()
		return
	}
	if !proofJSON {
		base.SetExitStatus(runInherited(ctx, append([]string{"check"}, args...)...))
		return
	}
	out, code, d := runCaptured(ctx, append([]string{"check"}, args...)...)
	ok := code == 0
	s := stepResult{Name: "proof", OK: ok, ExitCode: code, DurationMs: d.Milliseconds()}
	if !ok {
		s.Output = string(out)
	}
	rep := verifyReport{Mode: "proof", Packages: args, OK: ok, Steps: []stepResult{s}}
	emitReport(rep, ok)
	if !ok {
		base.SetExitStatus(1)
	}
}

func runDiff(ctx context.Context, cmd *base.Command, args []string) {
	if len(args) == 0 {
		cmd.Usage()
		return
	}
	child := []string{"run-diff"}
	if diffCases != 0 {
		child = append(child, fmt.Sprintf("-cases=%d", diffCases))
	}
	if diffSeed != 0 {
		child = append(child, fmt.Sprintf("-seed=%d", diffSeed))
	}
	child = append(child, args...)
	base.SetExitStatus(runInherited(ctx, child...))
}

func runExplore(ctx context.Context, cmd *base.Command, args []string) {
	if len(args) == 0 {
		cmd.Usage()
		return
	}
	base.SetExitStatus(runInherited(ctx, append([]string{"explore"}, args...)...))
}

func runRefute(ctx context.Context, cmd *base.Command, args []string) {
	if len(args) == 0 {
		cmd.Usage()
		return
	}
	child := []string{"refute"}
	if refuteKeep {
		child = append(child, "-keep")
	}
	child = append(child, args...)
	base.SetExitStatus(runInherited(ctx, child...))
}

func runVersion(ctx context.Context, cmd *base.Command, args []string) {
	if len(args) != 0 {
		cmd.Usage()
		return
	}
	out, code, _ := runCaptured(ctx, "version")
	if code != 0 {
		fmt.Fprint(os.Stderr, string(out))
		base.SetExitStatus(code)
		return
	}
	fmt.Printf("Tango go2lean %s (upstream %s, Lean %s, %s/%s)\n",
		strings.TrimSpace(string(out)), upstreamRevision, leanToolchainVersion(), runtime.GOOS, runtime.GOARCH)
}

func leanToolchainVersion() string {
	root := cfg.GOROOT
	if root == "" {
		root = runtime.GOROOT()
	}
	b, err := os.ReadFile(filepath.Join(root, "src", "cmd", "go2lean", "lean", "lean-toolchain"))
	if err != nil {
		return "unknown"
	}
	return strings.TrimSpace(string(b))
}

func emitReport(rep verifyReport, ok bool) {
	writeReport(os.Stdout, rep, ok)
}

func writeReport(w io.Writer, rep verifyReport, ok bool) {
	rep.OK = ok
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	_ = enc.Encode(rep)
}

func runInherited(ctx context.Context, args ...string) int {
	tool, err := toolPath()
	if err != nil {
		fmt.Fprintf(os.Stderr, "go verify: %v\n", err)
		return 2
	}
	cmd := exec.CommandContext(ctx, tool, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = tangoEnv()
	return exitCode(cmd.Run())
}

// runCapturedHuman prints the human-readable output of a command and ignores its status.
func runCapturedHuman(ctx context.Context, args ...string) ([]byte, int, time.Duration) {
	out, code, d := runCaptured(ctx, args...)
	if len(out) > 0 {
		os.Stdout.Write(out)
	}
	return out, code, d
}

func runCaptured(ctx context.Context, args ...string) ([]byte, int, time.Duration) {
	tool, err := toolPath()
	if err != nil {
		return []byte(err.Error() + "\n"), 2, 0
	}
	start := time.Now()
	cmd := exec.CommandContext(ctx, tool, args...)
	cmd.Env = tangoEnv()
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	code := exitCode(cmd.Run())
	return buf.Bytes(), code, time.Since(start)
}

func toolPath() (string, error) {
	p, err := base.ToolPath("go2lean")
	if err != nil {
		return "", errors.New("go2lean tool not found; rebuild the Tango toolchain")
	}
	return p, nil
}

func tangoEnv() []string {
	root := cfg.GOROOT
	if root == "" {
		root = runtime.GOROOT()
	}
	env := append([]string(nil), os.Environ()...)
	if root == "" {
		return env
	}
	path := filepath.Join(root, "bin")
	if old := os.Getenv("PATH"); old != "" {
		path += string(os.PathListSeparator) + old
	}
	for i, kv := range env {
		if strings.HasPrefix(kv, "PATH=") {
			env[i] = "PATH=" + path
			return env
		}
	}
	return append(env, "PATH="+path)
}

func exitCode(err error) int {
	if err == nil {
		return 0
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		if code := ee.ExitCode(); code >= 0 {
			return code
		}
		return 1
	}
	return 1
}
