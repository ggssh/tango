# Tango Verify

Tango Verify integrates a fork of
[go2lean](https://github.com/kitproj/go2lean) into the Tango toolchain. It
translates Go packages with `//lean:` contracts into Lean 4 models and checks
the generated proofs with the Lean kernel.

The first milestone is source-level verification. It does not change the Go
compiler SSA pipeline, LLVM backend, or the behavior of ordinary
`go build` and `go test` commands.

## Prerequisites

- A Tango toolchain built from this tree.
- [elan](https://github.com/leanprover/elan) with Lean
  `leanprover/lean4:v4.36.0` available on `PATH`.

Tango's normal toolchain build does not require Lean. The Lean toolchain is
only needed when a command runs or checks Lean code.

## Commands

    go verify init
    go verify gen [packages...]
    go verify needs [-all] [-json] [packages...]
    go verify quick [-json] [packages...]
    go verify proof [-json] [packages...]
    go verify run-diff [-cases N] [-seed N] [packages...]
    go verify explore [packages...]
    go verify refute [-keep] pkg.Func [args...]
    go verify version

`init` creates `lakefile.toml` and `lean-toolchain` next to `go.mod`,
adds `.lake/` and `.tangoverify/` to `.gitignore`, and copies the bundled
Go2Lean library into `.tangoverify/lean`.

`quick` is the fast developer loop. It runs `needs` first and fails if the
contracts reach unsupported constructs or missing models. It then runs
`run-diff` to compare Go behavior with the Lean model and `explore` for
bounded deadlock exploration. It does not require completed proofs.

`proof` generates Lean models, builds the proof files, and rejects `sorry`
or unexpected axioms. It is the authoritative check for committed proof
obligations.

The `-json` flag on `quick` and `proof` emits one JSON object with the
mode, package list, overall status, and per-step status, exit code, duration,
and failure output. `needs -json` uses go2lean's native JSON report.

## Typical workflow

    cd path/to/module
    go verify init
    go verify gen ./...
    go verify quick ./...
    go verify proof ./...

Commit `lakefile.toml`, `lean-toolchain`, generated `*_gen.lean` files, and
`*_proofs.lean` files. Do not commit `.lake/` or `.tangoverify/`.

CI should cache `~/.elan/toolchains` and `.lake`, and should run both
`go verify gen ./...` plus a diff check and `go verify proof ./...`. A change
to Go code can invalidate a proof even when no proof file changed.

## Bundled Lean library

The Go2Lean Lean library is stored under
`$GOROOT/src/cmd/go2lean/lean`. Before executing Lean, go2lean copies this
library into the target module's `.tangoverify/lean` directory and records a
content hash in `.tangoverify/lean.sha256`. The generated `lakefile.toml`
uses the local relative dependency `path = ".tangoverify/lean"`, so checking
a project does not fetch Tango or Go2Lean from the network.

Set `TANGO_GO2LEAN_LIB` to override the bundled library directory when
developing the fork or testing a local Lean library change.

## Trust boundary and limits

A proof checks the Lean model of the Go function. The trusted base includes
the Lean kernel, the Go2Lean semantics library, the Go-to-Lean translator,
the Go toolchain and runtime, and the local Lean build cache. Differential
tests and bounded exploration reduce translator risk but do not replace a
proof.

The current go2lean subset supports many Go language features and selected
standard-library models. It does not support `unsafe`, cgo, reflection, or
assembly, and has limits on shared pointers, cross-module models, and
concurrency outside the modeled `//lean:system` subset. Unsupported code
must be extracted into a supported pure-Go helper or placed behind an
explicit `//lean:trusted` boundary.

This source-level milestone does not itself verify compiler SSA
transformations or generated machine code. The separate scalar SSA
certificate checker and GAB/Balanced GC model are described in
[Tango Formal Verification](tango-formal.md).

## Fork provenance

The in-tree fork under `src/cmd/go2lean` is pinned to upstream
`kitproj/go2lean` commit
`b15198212280132adb19092b5cde428217111076` (MIT License). Tango-specific
changes are limited to import paths, packaging as a built-in Go tool, local
Lean library distribution, and Tango command instructions.

## Development tests

From the Tango repository root:

    export PATH="$(pwd)/bin:$HOME/.elan/bin:$PATH"
    (cd src/cmd/go2lean/lean && lake build)
    (cd src && ../bin/go test cmd/go2lean/... cmd/go/internal/byted/verify)
    bash test/tangoverify/test.sh

The go2lean tests exercise the in-tree translator, differential tests, proof
generation, refutation, and concurrent exploration. The Tango Verify script
tests the built-in command, local Lean library synchronization, JSON reports,
failed proofs, unsupported constructs, and refutations.
