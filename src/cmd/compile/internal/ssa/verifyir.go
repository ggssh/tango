// Copyright 2026 ByteDance Ltd. and/or its affiliates. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssa

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"cmd/compile/internal/base"
	"cmd/compile/internal/types"
)

const ssaCertificateVersion = "tango-ssa-cert/v0"

// verifyValueSnapshot is a bounded, serializable view of an SSA value.
// The certificate checker needs the opcode, type, constant/auxiliary state,
// and a shallow operand tree to match the small rules verified in Lean.
type verifyValueSnapshot struct {
	ID         int64
	Op         string
	Type       string
	TypeClass  string
	IsConst    bool
	Const      string
	AuxInt     string
	AuxPresent bool
	Args       []verifyValueSnapshot
}

type verifyCertificate struct {
	Version  string
	Package  string
	Function string
	Pass     string
	Block    int64
	Value    int64
	Pos      string
	// Complex marks rewrites outside the scalar 64-bit integer / bool fragment.
	// The Lean checker records these as unverified instead of accepting them.
	Complex bool
	Before  verifyValueSnapshot
	After   verifyValueSnapshot
}

type verifyRewriteRecorder struct {
	outPath  string
	pkg      string
	function string
	pass     string
	certs    []verifyCertificate
}

func newVerifyRewriteRecorder(f *Func) *verifyRewriteRecorder {
	outDir := os.Getenv("TANGO_VERIFY_SSA_OUT")
	if outDir == "" || f == nil || f.pass == nil {
		return nil
	}
	switch f.pass.name {
	case "opt", "middle opt", "late opt":
	default:
		return nil
	}

	pkg := ""
	if base.Ctxt != nil {
		pkg = base.Ctxt.Pkgpath
	}
	fullName := f.Name
	if pkg != "" && !strings.HasPrefix(f.Name, pkg+".") {
		fullName = pkg + "." + f.Name
	}
	if filter := os.Getenv("TANGO_VERIFY_FUNCS"); filter != "" {
		re, err := regexp.Compile(filter)
		if err != nil {
			fmt.Fprintf(os.Stderr, "ssa verify: invalid TANGO_VERIFY_FUNCS %q: %v\n", filter, err)
			return nil
		}
		if !re.MatchString(fullName) && !re.MatchString(f.Name) {
			return nil
		}
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "ssa verify: create output dir %q: %v\n", outDir, err)
		return nil
	}
	h := fnv.New64a()
	fmt.Fprintf(h, "%s|%s|%s", pkg, f.Name, f.pass.name)
	name := sanitizeVerifyName(fullName+"_"+f.pass.name) + "_" + strconv.FormatUint(h.Sum64(), 16) + ".jsonl"
	return &verifyRewriteRecorder{
		outPath:  filepath.Join(outDir, name),
		pkg:      pkg,
		function: f.Name,
		pass:     f.pass.name,
	}
}

func (r *verifyRewriteRecorder) record(b *Block, v *Value, before verifyValueSnapshot) {
	if r == nil || b == nil || v == nil {
		return
	}
	pos := ""
	if v.Pos.IsKnown() && b.Func != nil && b.Func.Config != nil && b.Func.Config.ctxt != nil {
		pos = b.Func.Config.ctxt.PosTable.Pos(v.Pos).String()
	}
	after := snapshotVerifyValue(v, 2)
	r.certs = append(r.certs, verifyCertificate{
		Version:  ssaCertificateVersion,
		Package:  r.pkg,
		Function: r.function,
		Pass:     r.pass,
		Block:    int64(b.ID),
		Value:    int64(v.ID),
		Pos:      pos,
		Complex:  verifyRewriteComplex(before, after, v.Op.HasSideEffects()),
		Before:   before,
		After:    after,
	})
}

func verifyRewriteComplex(before, after verifyValueSnapshot, sideEffects bool) bool {
	if sideEffects {
		return true
	}
	if before.AuxPresent || after.AuxPresent {
		return true
	}
	if before.AuxInt != after.AuxInt &&
		!strings.HasPrefix(before.Op, "Const") &&
		!strings.HasPrefix(after.Op, "Const") {
		return true
	}
	if before.TypeClass != after.TypeClass {
		return true
	}
	return before.TypeClass != "i64" && before.TypeClass != "bool"
}

func verifyTypeClass(t *types.Type) string {
	if t == nil {
		return "other"
	}
	if t.IsBoolean() {
		return "bool"
	}
	if t.IsTuple() || t.IsResults() {
		return "tuple"
	}
	if t.IsInteger() && t.Size() == 8 {
		return "i64"
	}
	return "other"
}

func (r *verifyRewriteRecorder) flush() {
	if r == nil || len(r.certs) == 0 {
		return
	}
	f, err := os.Create(r.outPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "ssa verify: create %q: %v\n", r.outPath, err)
		return
	}
	enc := json.NewEncoder(f)
	for _, cert := range r.certs {
		if err := enc.Encode(cert); err != nil {
			fmt.Fprintf(os.Stderr, "ssa verify: write %q: %v\n", r.outPath, err)
			break
		}
	}
	if err := f.Close(); err != nil {
		fmt.Fprintf(os.Stderr, "ssa verify: close %q: %v\n", r.outPath, err)
	}
}

func snapshotVerifyValue(v *Value, depth int) verifyValueSnapshot {
	if v == nil {
		return verifyValueSnapshot{}
	}
	op := v.Op.String()
	s := verifyValueSnapshot{
		ID:         int64(v.ID),
		Op:         op,
		AuxInt:     strconv.FormatUint(uint64(v.AuxInt), 10),
		AuxPresent: v.Aux != nil,
	}
	if v.Type != nil {
		s.Type = v.Type.String()
		s.TypeClass = verifyTypeClass(v.Type)
	} else {
		s.TypeClass = "other"
	}
	if strings.HasPrefix(op, "Const") {
		s.IsConst = true
		s.Const = strconv.FormatUint(uint64(v.AuxInt), 10)
	}
	if depth > 0 && len(v.Args) > 0 {
		s.Args = make([]verifyValueSnapshot, 0, len(v.Args))
		for _, a := range v.Args {
			s.Args = append(s.Args, snapshotVerifyValue(a, depth-1))
		}
	}
	return s
}

func sanitizeVerifyName(s string) string {
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '_' || r == '-' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	if b.Len() == 0 {
		return "function"
	}
	if b.Len() > 160 {
		return b.String()[:160]
	}
	return b.String()
}
