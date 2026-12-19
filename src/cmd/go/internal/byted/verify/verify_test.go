// Copyright 2026 ByteDance Ltd. and/or its affiliates. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package verify

import (
	"bytes"
	"encoding/json"
	"go/build"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"cmd/go/internal/cfg"
)

func TestCommandsRegistered(t *testing.T) {
	want := []string{"init", "gen", "needs", "quick", "proof", "run-diff", "explore", "refute", "version"}
	var got []string
	for _, cmd := range CmdVerify.Commands {
		got = append(got, cmd.Name())
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("commands = %v, want %v", got, want)
	}
}

func TestNeedsArgs(t *testing.T) {
	defer func(all, asJSON bool) {
		needsAll, needsJSON = all, asJSON
	}(needsAll, needsJSON)
	needsAll, needsJSON = true, true
	got := needsArgs(true, []string{"./a", "./b"})
	want := []string{"needs", "-all", "-json", "./a", "./b"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("needsArgs = %v, want %v", got, want)
	}
	got = needsArgs(false, []string{"./a"})
	want = []string{"needs", "-all", "./a"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("needsArgs human = %v, want %v", got, want)
	}
}

func TestNeedsReportBlocked(t *testing.T) {
	var empty needsReport
	if empty.blocked() {
		t.Fatal("empty needs report is blocked")
	}
	blocked := []string{
		`{"models":[{}]}`,
		`{"otherModules":[{}]}`,
		`{"unsupported":[{}]}`,
		`{"sharedMemory":[{}]}`,
		`{"other":[{}]}`,
		`{"packages":[{}]}`,
	}
	for _, src := range blocked {
		var rep needsReport
		if err := json.Unmarshal([]byte(src), &rep); err != nil {
			t.Fatal(err)
		}
		if !rep.blocked() {
			t.Errorf("%s: report is not blocked", src)
		}
	}
}

func TestWriteReport(t *testing.T) {
	rep := verifyReport{
		Mode:     "quick",
		Packages: []string{"./mathx"},
		Steps: []stepResult{{
			Name:       "needs",
			OK:         true,
			ExitCode:   0,
			DurationMs: 3,
		}},
	}
	var buf bytes.Buffer
	writeReport(&buf, rep, true)
	var got map[string]any
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, buf.String())
	}
	if got["mode"] != "quick" || got["ok"] != true {
		t.Fatalf("unexpected report: %v", got)
	}
	steps, ok := got["steps"].([]any)
	if !ok || len(steps) != 1 {
		t.Fatalf("steps = %#v", got["steps"])
	}
	step := steps[0].(map[string]any)
	if step["name"] != "needs" || step["exitCode"] != float64(0) || step["durationMs"] != float64(3) {
		t.Fatalf("unexpected step: %v", step)
	}
}

func TestTangoEnvPrefersGOROOTBin(t *testing.T) {
	oldGOROOT := cfg.GOROOT
	defer func() { cfg.GOROOT = oldGOROOT }()
	cfg.GOROOT = filepath.Join(t.TempDir(), "goroot")
	t.Setenv("PATH", "/usr/bin:/bin")
	env := tangoEnv()
	var got string
	for _, kv := range env {
		if strings.HasPrefix(kv, "PATH=") {
			got = strings.TrimPrefix(kv, "PATH=")
		}
	}
	wantPrefix := filepath.Join(cfg.GOROOT, "bin") + string(os.PathListSeparator)
	if !strings.HasPrefix(got, wantPrefix) {
		t.Fatalf("PATH = %q, want prefix %q", got, wantPrefix)
	}
	if strings.Count(got, "PATH=") != 0 {
		t.Fatalf("unexpected PATH entry: %q", got)
	}
}

func TestToolPathMissing(t *testing.T) {
	old := build.ToolDir
	build.ToolDir = t.TempDir()
	defer func() { build.ToolDir = old }()
	if _, err := toolPath(); err == nil || !strings.Contains(err.Error(), "go2lean tool not found") {
		t.Fatalf("toolPath error = %v", err)
	}
}
