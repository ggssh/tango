/-
Lemmas for the unsigned types `uint16`, `uint32` and `uint64`: conversions,
shifts and byte masks. They move the facts to `Nat`, for `omega`, as the
lemmas for bytes in `Str.lean` do. The proofs of `math/bits` use them.
-/
import Go2Lean.Str

namespace Go2Lean

attribute [go_simp] UInt16.lt_iff_toNat_lt UInt16.le_iff_toNat_le
  UInt64.lt_iff_toNat_lt UInt64.le_iff_toNat_le

/-- `int(x)` for a `uint16` value `x`: the same value. -/
@[go_simp] theorem conv_uint16_int64 (x : UInt16) : (conv x : Int64).toInt = x.toNat := by
  have := UInt16.toNat_lt x
  show (Int64.ofInt (x.toNat : Int)).toInt = x.toNat
  rw [Int64.toInt_ofInt]
  exact Int.bmod_eq_of_le (by simp) (by simp; omega)

/-- `int(x)` for a `uint32` value `x`: the same value. -/
@[go_simp] theorem conv_uint32_int64 (x : UInt32) : (conv x : Int64).toInt = x.toNat := by
  have := UInt32.toNat_lt x
  show (Int64.ofInt (x.toNat : Int)).toInt = x.toNat
  rw [Int64.toInt_ofInt]
  exact Int.bmod_eq_of_le (by simp) (by simp; omega)

/-- `int(x)` for a `uint64` value `x`: the value modulo 2^64, from -2^63 to
2^63 - 1. `go_norm` removes the `bmod` when `x` is less than 2^63. -/
@[go_simp] theorem conv_uint64_int64 (x : UInt64) : (conv x : Int64).toInt = (x.toNat : Int).bmod (2 ^ 64) := by
  show (Int64.ofInt (x.toNat : Int)).toInt = _
  rw [Int64.toInt_ofInt]

/-- `uint64(x)` for an `int` value `x`: the value modulo 2^64. -/
@[go_simp] theorem conv_int64_uint64 (x : Int64) : (conv x : UInt64).toNat = (x.toInt % 18446744073709551616).toNat := by
  show (UInt64.ofInt x.toInt).toNat = _
  simp only [UInt64.ofInt, UInt64.toNat_ofNat']
  have h1 : 0 ≤ x.toInt % 18446744073709551616 := Int.emod_nonneg _ (by decide)
  have h2 : x.toInt % 18446744073709551616 < 18446744073709551616 := Int.emod_lt_of_pos _ (by decide)
  omega

/-- `uint8(x)` for an `int` value `x`: the value modulo 2^8. -/
@[go_simp] theorem conv_int64_uint8 (x : Int64) : (conv x : UInt8).toNat = (x.toInt % 256).toNat := by
  show (UInt8.ofInt x.toInt).toNat = _
  simp only [UInt8.ofInt, UInt8.toNat_ofNat']
  have h1 : 0 ≤ x.toInt % 256 := Int.emod_nonneg _ (by decide)
  have h2 : x.toInt % 256 < 256 := Int.emod_lt_of_pos _ (by decide)
  omega

/-- A sum that wraps, modulo 2^64: the sum. With `conv_int64_uint64`,
`uint(lo+hi)` of Go's binary search is the sum of `lo` and `hi`. -/
@[go_simp] theorem bmod_emod_two_pow_64 (x : Int) :
    x.bmod (2 ^ 64) % 18446744073709551616 = x % 18446744073709551616 :=
  Int.bmod_emod

/-- `uint8(x)` for a `uint16` value `x`: the value modulo 256. -/
@[go_simp] theorem conv_uint16_uint8 (x : UInt16) : (conv x : UInt8).toNat = x.toNat % 256 := by
  show (UInt8.ofInt (x.toNat : Int)).toNat = _
  simp only [UInt8.ofInt, UInt8.toNat_ofNat']
  omega

/-- `uint8(x)` for a `uint32` value `x`: the value modulo 256. -/
@[go_simp] theorem conv_uint32_uint8 (x : UInt32) : (conv x : UInt8).toNat = x.toNat % 256 := by
  show (UInt8.ofInt (x.toNat : Int)).toNat = _
  simp only [UInt8.ofInt, UInt8.toNat_ofNat']
  omega

/-- `uint8(x)` for a `uint64` value `x`: the value modulo 256. -/
@[go_simp] theorem conv_uint64_uint8 (x : UInt64) : (conv x : UInt8).toNat = x.toNat % 256 := by
  show (UInt8.ofInt (x.toNat : Int)).toNat = _
  simp only [UInt8.ofInt, UInt8.toNat_ofNat']
  omega

/-- `uint32(x)` for a `uint64` value `x`: the value modulo 2^32. -/
@[go_simp] theorem conv_uint64_uint32 (x : UInt64) : (conv x : UInt32).toNat = x.toNat % 4294967296 := by
  show (UInt32.ofInt (x.toNat : Int)).toNat = _
  simp only [UInt32.ofInt, UInt32.toNat_ofNat']
  omega

/-- `uint64(x)` for a `uint32` value `x`: the same value. -/
@[go_simp] theorem conv_uint32_uint64 (x : UInt32) : (conv x : UInt64).toNat = x.toNat := by
  have := UInt32.toNat_lt x
  show (UInt64.ofInt (x.toNat : Int)).toNat = _
  simp only [UInt64.ofInt, UInt64.toNat_ofNat']
  omega

/-- `x >> k` on a `uint16`. -/
@[go_simp] theorem uint16_toNat_shiftRight (a b : UInt16) :
    (a >>> b).toNat = a.toNat / 2 ^ (b.toNat % 16) := by
  rw [UInt16.toNat_shiftRight, Nat.shiftRight_eq_div_pow]

/-- `x >> k` on a `uint32`. -/
@[go_simp] theorem uint32_toNat_shiftRight (a b : UInt32) :
    (a >>> b).toNat = a.toNat / 2 ^ (b.toNat % 32) := by
  rw [UInt32.toNat_shiftRight, Nat.shiftRight_eq_div_pow]

/-- `x >> k` on a `uint64`. -/
@[go_simp] theorem uint64_toNat_shiftRight (a b : UInt64) :
    (a >>> b).toNat = a.toNat / 2 ^ (b.toNat % 64) := by
  rw [UInt64.toNat_shiftRight, Nat.shiftRight_eq_div_pow]

/-! `x & 0xff`: `x % 256`. -/
@[go_simp] theorem uint16_and_255 (a : UInt16) : (a &&& 255).toNat = a.toNat % 256 := by
  rw [UInt16.toNat_and]; exact Nat.and_two_pow_sub_one_eq_mod a.toNat 8
@[go_simp] theorem uint32_and_255 (a : UInt32) : (a &&& 255).toNat = a.toNat % 256 := by
  rw [UInt32.toNat_and]; exact Nat.and_two_pow_sub_one_eq_mod a.toNat 8
@[go_simp] theorem uint64_and_255 (a : UInt64) : (a &&& 255).toNat = a.toNat % 256 := by
  rw [UInt64.toNat_and]; exact Nat.and_two_pow_sub_one_eq_mod a.toNat 8

/-- The sum of two bytes that is less than 256 does not wrap. -/
theorem uint8_toNat_add_of_lt (a b : UInt8) (h : a.toNat + b.toNat < 256) :
    (a + b).toNat = a.toNat + b.toNat := by
  rw [UInt8.toNat_add]; omega

/-- An entry of a table of bytes, from its value at each index below the
size: `t[i]!` is 0 for an index out of range. -/
theorem table_le (t : Slice UInt8) (m : Nat) (h : ∀ k, k < t.data.size → (t.data[k]!).toNat ≤ m)
    (i : Nat) : (t.data[i]!).toNat ≤ m := by
  by_cases hi : i < t.data.size
  · exact h i hi
  · simp only [hi, not_false_eq_true, getElem!_neg]; exact Nat.zero_le _

open Lean Elab Tactic Meta in
/-- `go_table h₁ h₂ …` adds the fact `hₖ i` to the context for each entry
`t.data[i]!` of a table in the goal or in the context that the fact is about.
Each `hₖ` is a lemma `∀ i : Nat, P t.data[i]!`, such as one from `table_le`.
Then `omega` can use the bounds of the entries. -/
elab "go_table " lems:ident+ : tactic => withMainContext do
  let mut terms : Array Expr := #[← instantiateMVars (← getMainTarget)]
  for d in ← getLCtx do
    unless d.isImplementationDetail do terms := terms.push (← instantiateMVars d.type)
  let entries ← IO.mkRef (#[] : Array Expr)
  for t in terms do
    forEachExpr t fun e => do
      if e.isAppOfArity ``GetElem?.getElem! 8 then
        entries.modify fun es => if es.contains e then es else es.push e
  let mut g ← getMainGoal
  for lem in lems do
    let c ← realizeGlobalConstNoOverloadWithInfo lem
    for e in ← entries.get do
      let i := e.appArg!
      if (← inferType i).isConstOf ``Nat then
        let pf ← mkAppM c #[i]
        let ty ← instantiateMVars (← inferType pf)
        if (ty.find? (· == e)).isSome then
          let (_, g') ← (← g.assert `htable ty pf).intro1P
          g := g'
  replaceMainGoal [g]

theorem forall_int_inst {n : Int} {P : Int → Prop} (h : ∀ i : Int, 0 ≤ i ∧ i < n → P i) (j : Nat)
    (hj : (j : Int) < n) : P (j : Int) := h j ⟨Int.natCast_nonneg j, hj⟩

open Lean Elab Tactic Meta in
/-- `go_inst_int` adds, for each hypothesis `∀ i : Int, 0 ≤ i ∧ i < n → P i`
(a `forall` of a contract, such as "no stride is 0"), the fact
`j < n → P j` for each index `j` that the goal reads with `xs[j]!`. -/
elab "go_inst_int" : tactic => do
  let idxs ← withMainContext do
    let goal ← instantiateMVars (← getMainTarget)
    let mut out : Array Expr := #[]
    let mut stack := #[goal]
    while h : stack.size > 0 do
      let e := stack.back
      stack := stack.pop
      if e.isAppOf ``GetElem?.getElem! && e.getAppNumArgs ≥ 2 && !e.hasLooseBVars then
        let i := e.appArg!
        if (← inferType i).isConstOf ``Nat && !out.contains i then out := out.push i
      match e with
      | .app f a => stack := stack.push f |>.push a
      | .mdata _ b => stack := stack.push b
      | _ => pure ()
    return out
  let foralls ← withMainContext do
    (← getLCtx).foldlM (init := #[]) fun acc d => do
      if d.isImplementationDetail then return acc
      match ← instantiateMVars d.type with
      | .forallE _ (.const ``Int []) _ _ => return acc.push d.fvarId
      | _ => return acc
  for h in foralls do
    for i in idxs do
      liftMetaTactic fun g => g.withContext do
        let some pf ← observing? (mkAppM ``forall_int_inst #[mkFVar h, i]) | return [g]
        let (_, g') ← (← g.assert `hinst (← inferType pf) pf).intro1P
        return [g']
      let hi := mkIdent `hinst
      evalTactic (← `(tactic| try simp only [Int.toNat_natCast] at $hi:ident))

set_option hygiene false in
/-- `go_inst_ne` proves a goal `¬ e = 0` for an unsigned entry `e` of a slice,
from a `forall` of the contract that says that no entry is 0 (such as "no
stride is 0" in `unicode`). -/
macro "go_inst_ne" : tactic => `(tactic| (
  go_inst_int
  intro hz
  try simp only [Int.toNat_natCast] at hz
  simp only [hz, UInt8.toNat_zero, UInt16.toNat_zero, UInt32.toNat_zero, UInt64.toNat_zero, Int.natCast_zero, not_true_eq_false, imp_false] at hinst
  omega))

end Go2Lean
