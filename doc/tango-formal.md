# Tango Formal Verification

This document describes the compiler and runtime formal-verification layer
under `verification/lean` and the optional SSA rewrite certificate exporter in
`src/cmd/compile/internal/ssa`. It complements [Tango Verify](tangoverify.md),
which checks source-level Go contracts, by focusing on compiler rewrite rules
and Balanced GC design invariants.

The implementation is an executable Lean 4 model with machine-checked
theorems. It is deliberately narrower than a full proof of the Go memory
model, the Tango compiler, or the production runtime.

## Scope

The current milestone has two parts:

1. **SSA rewrite validation.** The compiler can optionally export the value
   immediately before and after a local generic value rewrite. A Lean checker
   verifies a selected fragment of 64-bit integer and boolean rules.
2. **GAB/Balanced GC model.** Lean defines a sequential abstract state machine
   for marking and evacuation, and proves that every modeled step preserves a
   reachable-objects-are-alive invariant.

No Lean dependency is added to the normal Tango build. Certificate export is
disabled unless `TANGO_VERIFY_SSA_OUT` is set, and the object files produced
with export enabled are byte-for-byte identical to normal compilation.

## Trust boundary

The trusted base consists of:

- the Lean kernel and the standard axioms `propext`, `Classical.choice`, and
  `Quot.sound`;
- the Tango compiler hook that produces SSA snapshots;
- the certificate schema and parser;
- the mapping from Go SSA opcodes to the Lean scalar semantics.

The Lean checker proves properties of the modeled expressions and state
machine. It does not prove that the Go exporter faithfully snapshots the
compiler's in-memory SSA graph. A malformed or forged certificate can claim a
rewrite that did not occur; validation is a regression and review aid, not an
attestation of an untrusted binary.

The current work does not verify:

- block-level SSA rewrites, lowering, instruction selection, register
  allocation, or generated machine code;
- the Go memory model, concurrency, atomics, or weak-memory behavior;
- write/read barriers, stack scanning, allocator behavior, object layout, or
  the production GAB/runtime implementation;
- pinning races or concurrent GC mutators.

## SSA certificate export

The exporter is implemented in
`src/cmd/compile/internal/ssa/verifyir.go` and hooked into
`applyRewrite` in `src/cmd/compile/internal/ssa/rewrite.go`.

Environment variables:

| Variable | Meaning |
| --- | --- |
| `TANGO_VERIFY_SSA_OUT` | Output directory. Export is disabled when unset or empty. |
| `TANGO_VERIFY_FUNCS` | Optional Go regular expression. It is matched against both `pkg.Func` and `Func`. |

Certificates are emitted only for the `opt`, `middle opt`, and `late opt`
passes, and only when the generated value rewriter returns `true`. Each
function/pass writes one JSON Lines file whose name includes the sanitized
package/function/pass and a stable hash.

The version is `tango-ssa-cert/v0`. Each line contains:

- `Version`, `Package`, `Function`, `Pass`, `Block`, `Value`, and `Pos`;
- `Complex`, which marks rewrites outside the scalar 64-bit integer / boolean
  fragment;
- `Before` and `After` bounded value snapshots of depth two.

A snapshot records the SSA value ID, opcode, Go type name, semantic type class,
constant flag/value, auxiliary integer `AuxInt`, auxiliary-payload presence
`AuxPresent`, and immediate argument snapshots. Constant and auxiliary
integers are encoded as unsigned decimal 64-bit values, so `Const64 [-1]`
appears as `18446744073709551615`.

Type classes are `i64` for 64-bit integer types, `bool`, `tuple` for
multi-value results, and `other`. A rewrite is marked `Complex: true` when
its before/after classes differ, its class is outside `i64`/`bool`, or the
rewritten root has side effects. It is also marked complex when an auxiliary
payload is present or a non-constant auxiliary integer changes, making flags
such as the bounded-shift bit on `Lsh64x64` visible in the certificate.

Example usage:

    TANGO_VERIFY_SSA_OUT=/tmp/ssa-certs TANGO_VERIFY_FUNCS='mypkg\.(add|sub)' \
        ../bin/go build ./mypkg
    (cd verification/lean && lake exe tango-verify-ssa --strict /tmp/ssa-certs/*.jsonl)

## Certificate checker

`verification/lean` is a standalone Lake project pinned to Lean
`v4.36.0`. Build and run it with:

    export PATH="$(pwd)/bin:$HOME/.elan/bin:$PATH"
    (cd verification/lean && lake build)
    (cd verification/lean && lake exe tango-verify-ssa --strict certs.jsonl)

The checker emits one JSON summary:

    {"verified":13,"unverified":0,"rejected":0,"total":13,"strict":true,"errors":[]}

Exit codes:

| Code | Meaning |
| --- | --- |
| `0` | No rejected certificates; in strict mode, no unverified certificates either. |
| `1` | At least one rejected certificate, or strict mode encountered `unverified`/`complex` rewrites. |
| `2` | Invalid CLI usage or an input file could not be read. |

Without `--strict`, unsupported scalar and complex rewrites are counted as
`unverified` and reported in `errors`, but the command exits `0`. Strict
mode is intended for CI and focused optimization work: a new rewrite cannot
silently pass without either a proof or an explicit rule/exporter update.

## Verified SSA fragment

The checker interprets 64-bit integer rules over `BitVec 64`, which matches
wrapping two's-complement arithmetic for signed types and modular arithmetic
for unsigned types. Unknown non-constant immediate operands are treated as
opaque variables keyed by SSA value ID, and `Copy` is modeled as the
identity. Supported non-constant root opcodes must have no auxiliary payload
and auxiliary integer zero; constant snapshots must have matching `Const`
and `AuxInt`.

The following rules are currently verified:

| Opcode | Verified rules |
| --- | --- |
| `Add64` | Constant folding; `x + 0` and `0 + x` to `Copy x`. |
| `Sub64` | Constant folding; `x - x` to `0`; `x - c` to `(-c) + x`. |
| `Mul64` | Constant folding; `x * 1` and `1 * x` to `Copy x`; `x * 0` and `0 * x` to `0`. |
| `And64` | Constant folding; `x & 0`/`0 & x` to `0`; `x & -1`/`-1 & x` and `x & x` to `Copy x`. |
| `Or64` | Constant folding; `x \| 0`/`0 \| x` and `x \| x` to `Copy x`; `x \| -1`/`-1 \| x` to `-1`. |
| `Xor64` | Constant folding; `x ^ 0`/`0 ^ x` to `Copy x`; `x ^ x` to `0`. |
| `Not` | `Not (ConstBool false)` to `true`; `Not (ConstBool true)` to `false`. |

Each successful branch constructs a `CheckedRule` containing the parsed
before/after expressions and a proof:

    ∀ env, evalIntExpr env before = evalIntExpr env after

or the corresponding boolean statement. The checker therefore cannot return
a verified result without constructing the equivalence proof. The theorem
`TangoVerification.SSA.checkedRule_sound` exposes that proof obligation to
clients.

Rules outside this fragment are reported as `unverified` when they remain in
the scalar 64-bit/boolean fragment, and as `complex` when they are outside
it. Examples include `Mul64 -> Lsh64x64`, tuple-producing operations, memory
operations, and pointer transformations such as `PtrIndex -> AddPtr`.

## GAB/Balanced GC abstract model

The model lives in `TangoVerification/GC/GAB.lean`.

Its state records:

- the current phase: `marking`, `evacuating`, `sweeping`, or `idle`;
- per-GAB and per-object GAB states: `active`, `pinned`, `evacuated`, or
  `survivor`;
- object liveness, payload identity, mark bits, forwarding pointers, roots,
  references, and survivor-space usage/capacity.

Reachability is the transitive closure of roots and references. The core
safety property is:

    LiveInvariant st := ∀ o, Reachable st o → st.alive o = true

The modeled mark step requires all roots to be marked, marking to be closed
under references, and the root/reference graph and liveness to remain
unchanged. It proves:

- every pre-state reachable object is marked after the step;
- the mark step preserves `LiveInvariant`.

The modeled evacuation step moves one live, unpinned, unforwarded object
`o` into a distinct, empty survivor slot `target`. The target must have the
`survivor` GAB state, no forwarding pointer, no roots, and no old references;
the move must fit in survivor capacity. The transition copies the payload,
remaps roots and references `o -> target`, marks `o` dead, marks `target`
alive, and records `forwardedTo o = some target`.

Proved evacuation properties include:

- every old reachable object maps to a reachable post-state object;
- every old reachable object's mapped copy is alive;
- the source is forwarded to the live target, the payload is preserved, and
  the source and target forwarding states are correct;
- pinned objects are neither evacuated nor forwarded;
- survivor usage stays within capacity;
- every post-state reachable object has a pre-state reachable preimage;
- `LiveInvariant` is preserved, and `GCStep.live_invariant` lifts this to
  every modeled mark or evacuation step.

This is a sequential design model. It deliberately omits concurrent mutators,
pin/unpin races, write barriers, stack scanning, allocator metadata, object
layout, and the actual runtime implementation.

## Tests and audits

Run the complete test and regression suite from the repository root:

    bash test/formal/test.sh

The script checks:

- Lake build of the Lean library and checker;
- an axiom audit that rejects `sorryAx`, `native_decide`-style axioms,
  project-declared axioms, and any axiom outside Lean's three standard ones;
- positive and negative GC client checks;
- verified, unverified, complex, malformed, incompatible, and out-of-range
  certificates;
- real SSA certificate export from the built Tango compiler;
- strict verification of 13 scalar compiler rewrites;
- identical compiler object output with certificate export disabled/enabled;
- rejection of a certificate that changes `AuxInt` on a supported opcode;
- explicit `complex` classification for pointer rewrites.

The axiom audit can also be run directly:

    (cd verification/lean && lake env lean --run scripts/CheckAxioms.lean)

## Extending the verification

To verify a new SSA rewrite:

1. Add a semantic pattern and its proof to `checkIntPair` or
   `checkBoolPair` in `TangoVerification/SSA/Rules.lean`. The proof must be
   constructed as part of the `CheckedRule` result.
2. Add a certificate fixture under `test/formal/testdata/certs` and cover both
   accepted and rejected/unverified behavior in `test/formal/test.sh`.
3. Update the supported-rule table in this document.

Do not add `sorry`, new `axiom` declarations, or `native_decide`. The
axiom audit treats them as failures.

To change the GC model, update the state/transition definitions together with
their invariants and proofs, and add client checks to
`verification/lean/scripts/GCExamples.lean`. An intentional unsafe example
belongs in a negative test that the test script expects to fail.

If the exporter changes snapshot semantics or adds fields required by the
checker, update `ssaCertificateVersion` and the Lean parser rather than
silently accepting incompatible certificates.
