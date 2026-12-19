// Copyright 2026 ByteDance Ltd. and/or its affiliates. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package formalssa

func addZero(x int64) int64 { return x + 0 }

func mulZero(x uint64) uint64 { return x * 0 }

func mulOne(x int64) int64 { return 1 * x }

func subSelf(x int64) int64 { return x - x }

func subConst(x int64) int64 { return x - 7 }

func andZero(x uint64) uint64 { return x & 0 }

func andAll(x uint64) uint64 { return x & ^uint64(0) }

func andSelf(x uint64) uint64 { return x & x }

func orZero(x uint64) uint64 { return x | 0 }

func orAll(x uint64) uint64 { return x | ^uint64(0) }

func orSelf(x uint64) uint64 { return x | x }

func xorZero(x uint64) uint64 { return x ^ 0 }

func xorSelf(x uint64) uint64 { return x ^ x }

// complexPtr intentionally produces pointer and memory rewrites outside the
// scalar certificate fragment.
func complexPtr(x []int64, i int) int64 { return x[i] }
