#!/usr/bin/env bash
# Copyright 2026 ByteDance Ltd. and/or its affiliates. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

set -euo pipefail

TEST_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
TANGO_ROOT="$(cd "${TEST_DIR}/../.." && pwd)"
GO_BIN="${TANGO_ROOT}/bin/go"

if [ ! -x "${GO_BIN}" ]; then
    echo "go verify test: missing ${GO_BIN}; run src/make.bash first" >&2
    exit 1
fi
if [ -d "${HOME}/.elan/bin" ]; then
    export PATH="${HOME}/.elan/bin:${PATH}"
fi
export PATH="${TANGO_ROOT}/bin:${PATH}"
unset GOROOT

for tool in lake lean; do
    if ! command -v "${tool}" >/dev/null 2>&1; then
        echo "go verify test: ${tool} not found; install elan and Lean 4.36.0" >&2
        exit 1
    fi
done

tmp="$(mktemp -d)"
trap 'rm -rf "${tmp}"' EXIT

cd "${TEST_DIR}"
echo "== version =="
"${GO_BIN}" verify version

echo "== init (twice) =="
"${GO_BIN}" verify init
"${GO_BIN}" verify init

echo "== gen is deterministic =="
before="$(sha256sum mathx/mathx_gen.lean)"
"${GO_BIN}" verify gen ./mathx
after="$(sha256sum mathx/mathx_gen.lean)"
if [ "${before}" != "${after}" ]; then
    echo "go verify gen changed mathx_gen.lean" >&2
    exit 1
fi

echo "== Go unit tests =="
"${GO_BIN}" test ./...

echo "== needs JSON =="
"${GO_BIN}" verify needs -json ./mathx > "${tmp}/needs.json"
grep -q '"models"' "${tmp}/needs.json"

echo "== quick =="
"${GO_BIN}" verify quick ./mathx
"${GO_BIN}" verify quick -json ./mathx > "${tmp}/quick.json"
grep -q '"mode": "quick"' "${tmp}/quick.json"
grep -q '"ok": true' "${tmp}/quick.json"

echo "== proof =="
"${GO_BIN}" verify proof ./mathx
"${GO_BIN}" verify proof -json ./mathx > "${tmp}/proof.json"
grep -q '"mode": "proof"' "${tmp}/proof.json"
grep -q '"ok": true' "${tmp}/proof.json"

echo "== failed proof =="
cp -a "${TEST_DIR}" "${tmp}/broken"
rm -rf "${tmp}/broken/.lake" "${tmp}/broken/.tangoverify"
sed -i 's/go_verify \[Clamp\]/sorry/' "${tmp}/broken/mathx/mathx_proofs.lean"
if (cd "${tmp}/broken" && "${GO_BIN}" verify proof ./mathx) > "${tmp}/broken.out" 2>&1; then
    echo "go verify proof unexpectedly accepted sorry" >&2
    exit 1
fi
grep -q 'sorry' "${tmp}/broken.out"

echo "== unsupported construct =="
cp -a "${TEST_DIR}/testdata/unsupported" "${tmp}/unsupported"
(
    cd "${tmp}/unsupported"
    "${GO_BIN}" verify init
    if "${GO_BIN}" verify quick ./bad > "${tmp}/unsupported.out" 2>&1; then
        echo "go verify quick unexpectedly accepted reflect" >&2
        exit 1
    fi
)
grep -q 'no model' "${tmp}/unsupported.out"

echo "== refute =="
cp -a "${TEST_DIR}/testdata/refute" "${tmp}/refute"
(
    cd "${tmp}/refute"
    "${GO_BIN}" verify init
    "${GO_BIN}" verify refute ./bad.Inc -1 > "${tmp}/refute.out" 2>&1
)
grep -q 'contract of Inc is false' "${tmp}/refute.out"

echo "go verify tests passed"
