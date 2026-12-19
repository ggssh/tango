#!/usr/bin/env bash
# Copyright 2026 ByteDance Ltd. and/or its affiliates. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

set -euo pipefail

TEST_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
TANGO_ROOT="$(cd "${TEST_DIR}/../.." && pwd)"
GO_BIN="${TANGO_ROOT}/bin/go"
LEAN_DIR="${TANGO_ROOT}/verification/lean"
CERTS="${TEST_DIR}/testdata/certs"

if [ ! -x "${GO_BIN}" ]; then
    echo "formal test: missing ${GO_BIN}; run src/make.bash first" >&2
    exit 1
fi
if [ -d "${HOME}/.elan/bin" ]; then
    export PATH="${HOME}/.elan/bin:${PATH}"
fi
export PATH="${TANGO_ROOT}/bin:${PATH}"
unset GOROOT

for tool in lake lean; do
    if ! command -v "${tool}" >/dev/null 2>&1; then
        echo "formal test: ${tool} not found; install elan and Lean 4.36.0" >&2
        exit 1
    fi
done

tmp="$(mktemp -d)"
trap 'rm -rf "${tmp}"' EXIT

verify() {
    (cd "${LEAN_DIR}" && lake exe tango-verify-ssa "$@")
}

echo "== Lean build =="
(cd "${LEAN_DIR}" && lake build)

echo "== axiom audit =="
audit="$(cd "${LEAN_DIR}" && lake env lean --run scripts/CheckAxioms.lean)"
printf '%s\n' "${audit}"
grep -q ' 0 failure(s)' <<<"${audit}"

echo "== GC positive checks =="
(cd "${LEAN_DIR}" && lake env lean scripts/GCExamples.lean)

echo "== GC negative check =="
if (cd "${LEAN_DIR}" && lake env lean scripts/NegativeGC.lean) >"${tmp}/negative-gc.out" 2>&1; then
    echo "negative GC proof unexpectedly compiled" >&2
    exit 1
fi
grep -q 'EvacuateOne.live_invariant' "${tmp}/negative-gc.out"

echo "== verified certificates =="
if ! verify --strict "${CERTS}/positive.jsonl" >"${tmp}/positive.out"; then
    cat "${tmp}/positive.out" >&2
    exit 1
fi
cat "${tmp}/positive.out"
grep -q '"verified":6' "${tmp}/positive.out"
grep -q '"unverified":0' "${tmp}/positive.out"
grep -q '"rejected":0' "${tmp}/positive.out"

echo "== unsupported scalar rule =="
verify "${CERTS}/unverified.jsonl" >"${tmp}/unverified.out"
cat "${tmp}/unverified.out"
grep -q '"unverified":1' "${tmp}/unverified.out"
if verify --strict "${CERTS}/unverified.jsonl" >"${tmp}/unverified-strict.out"; then
    echo "strict mode unexpectedly accepted an unverified scalar rule" >&2
    exit 1
fi
grep -q 'unverified mulToShift.8' "${tmp}/unverified-strict.out"

echo "== auxiliary-state change =="
verify "${CERTS}/bad-aux.jsonl" >"${tmp}/bad-aux.out"
cat "${tmp}/bad-aux.out"
grep -q '"unverified":1' "${tmp}/bad-aux.out"
if verify --strict "${CERTS}/bad-aux.jsonl" >"${tmp}/bad-aux-strict.out"; then
    echo "strict mode unexpectedly accepted an AuxInt-changing rewrite" >&2
    exit 1
fi

echo "== complex rewrite =="
verify "${CERTS}/complex.jsonl" >"${tmp}/complex.out"
cat "${tmp}/complex.out"
grep -q '"unverified":1' "${tmp}/complex.out"
grep -q 'complex complexAdd.8' "${tmp}/complex.out"
if verify --strict "${CERTS}/complex.jsonl" >"${tmp}/complex-strict.out"; then
    echo "strict mode unexpectedly accepted a complex rewrite" >&2
    exit 1
fi

echo "== malformed and incompatible certificates =="
for name in bad-version bad-id bad-const invalid-json; do
    if verify "${CERTS}/${name}.jsonl" >"${tmp}/${name}.out"; then
        echo "${name} certificate was unexpectedly accepted" >&2
        exit 1
    fi
    cat "${tmp}/${name}.out"
    grep -q '"rejected":1' "${tmp}/${name}.out"
done

echo "== input error exit code =="
set +e
verify "${tmp}/does-not-exist.jsonl" >"${tmp}/missing.out" 2>"${tmp}/missing.err"
status=$?
set -e
if [ "${status}" -ne 2 ]; then
    echo "missing input returned ${status}, want 2" >&2
    exit 1
fi

echo "== compiler certificate export =="
SSA_SRC="${TEST_DIR}/testdata/ssa/ssa.go"
SCALAR_RE='formalssa\.(addZero|mulZero|mulOne|subSelf|subConst|andZero|andAll|andSelf|orZero|orAll|orSelf|xorZero|xorSelf)$'

env -u TANGO_VERIFY_SSA_OUT -u TANGO_VERIFY_FUNCS \
    "${GO_BIN}" tool compile -p formalssa -o "${tmp}/base.o" "${SSA_SRC}"
env TANGO_VERIFY_SSA_OUT="${tmp}/scalar" TANGO_VERIFY_FUNCS="${SCALAR_RE}" \
    "${GO_BIN}" tool compile -p formalssa -o "${tmp}/verified.o" "${SSA_SRC}"

if ! cmp -s "${tmp}/base.o" "${tmp}/verified.o"; then
    echo "enabling SSA certificate export changed compiler output" >&2
    exit 1
fi

scalar_files="$(find "${tmp}/scalar" -maxdepth 1 -type f | wc -l)"
if [ "${scalar_files}" -ne 13 ]; then
    echo "got ${scalar_files} scalar certificate files, want 13" >&2
    exit 1
fi
grep -q '"Function":"addZero"' "${tmp}"/scalar/*.jsonl
grep -q '"Function":"subConst"' "${tmp}"/scalar/*.jsonl

verify --strict "${tmp}"/scalar/*.jsonl >"${tmp}/compiler.out"
cat "${tmp}/compiler.out"
grep -q '"verified":13' "${tmp}/compiler.out"
grep -q '"unverified":0' "${tmp}/compiler.out"
grep -q '"rejected":0' "${tmp}/compiler.out"

echo "== compiler complex rewrite =="
env TANGO_VERIFY_SSA_OUT="${tmp}/complex" TANGO_VERIFY_FUNCS='formalssa\.complexPtr$' \
    "${GO_BIN}" tool compile -p formalssa -o "${tmp}/complex.o" "${SSA_SRC}"
grep -q '"Complex":true' "${tmp}"/complex/*.jsonl
grep -q '"Function":"complexPtr","Pass":"middle opt".*"Complex":true' "${tmp}"/complex/*.jsonl
grep -q '"Function":"complexPtr","Pass":"opt".*"Complex":true' "${tmp}"/complex/*.jsonl

verify "${tmp}"/complex/*.jsonl >"${tmp}/compiler-complex.out"
cat "${tmp}/compiler-complex.out"
grep -q '"rejected":0' "${tmp}/compiler-complex.out"
grep -q 'complex complexPtr\.[0-9]*: PtrIndex -> AddPtr' "${tmp}/compiler-complex.out"
if verify --strict "${tmp}"/complex/*.jsonl >"${tmp}/compiler-complex-strict.out"; then
    echo "strict mode unexpectedly accepted complex compiler rewrites" >&2
    exit 1
fi

echo "Tango formal verification tests passed"
