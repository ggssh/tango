/-
Go integer types, and the `go_int` tactic.

Go integers have a fixed width and wrap around on overflow (Go specification,
"Integer overflow"). Thus `int64` is Lean `Int64`, `uint8` is `UInt8`, and so on.
Go `int` and `uint` are 64 bits wide on the platforms that go2lean supports.

Go `/` truncates toward zero, and so does Lean `Int64./`. Go `%` has the sign of
the dividend, and so does Lean `Int64.%`.
-/
import Std.WP
import Std.Tactic.BVDecide
import Go2Lean.SimpAttr

namespace Go2Lean

/-- Go `int`. -/
abbrev GoInt := Int64

/-- Go `uint`. -/
abbrev GoUint := UInt64

theorem bmod_of_range {x : Int} (h₁ : -2 ^ 63 ≤ x) (h₂ : x < 2 ^ 63) :
    x.bmod (2 ^ 64) = x :=
  Int.bmod_eq_of_le (by omega) (by omega)

theorem bmod_of_range' {x : Int} (h₁ : -9223372036854775808 ≤ x)
    (h₂ : x < 9223372036854775808) : x.bmod 18446744073709551616 = x :=
  Int.bmod_eq_of_le (by omega) (by omega)

/-- A quotient of a non-negative value that is in range is in range. -/
theorem bmod_ediv_of_nonneg {x y : Int} (h₁ : 0 ≤ x) (h₂ : x < 2 ^ 63) (h₃ : 0 ≤ y) :
    (x / y).bmod (2 ^ 64) = x / y := by
  have := Int.ediv_nonneg h₁ h₃
  have := Int.ediv_le_self y h₁
  exact Int.bmod_eq_of_le (by omega) (by omega)

theorem bmod_ediv_of_nonneg' {x y : Int} (h₁ : 0 ≤ x) (h₂ : x < 9223372036854775808) (h₃ : 0 ≤ y) :
    (x / y).bmod 18446744073709551616 = x / y :=
  bmod_ediv_of_nonneg h₁ (by omega) h₃

/-- `simp` writes `x.toInt.toNat` as `x.toNatClampNeg`, which `omega` does not
know. -/
theorem toNatClampNeg_eq (x : Int64) : x.toNatClampNeg = x.toInt.toNat := rfl

/-- `vcgen` and the integer lemmas make two forms of the same cast. `omega` reads
them as two different values, so `go_int` makes them one form. -/
theorem natCast_eq_cast (n : Nat) : (NatCast.natCast n : Int) = (n : Int) := rfl

end Go2Lean

open Lean Elab Tactic Meta in
/-- `go_bounds` adds `-2^63 ≤ x.toInt` and `x.toInt < 2^63` for each `x : Int64`
in the context, `x.toNat < 2^n` for each unsigned `x`, and `a.data.size < 2^63` for each slice `a`. `omega` needs these facts to show that there is no overflow. -/
elab "go_bounds" : tactic => liftMetaTactic fun g => g.withContext do
  let mut g := g
  for d in ← getLCtx do
    if d.isImplementationDetail then continue
    let ty ← instantiateMVars d.type
    if ty.isConstOf ``Int64 then
      for lem in [``Int64.le_toInt, ``Int64.toInt_lt] do
        let pf ← mkAppM lem #[d.toExpr]
        let (_, g') ← (← g.assert `hbound (← inferType pf) pf).intro1P
        g := g'
    for (t, lem) in [(``UInt8, ``UInt8.toNat_lt), (``UInt16, ``UInt16.toNat_lt),
        (``UInt32, ``UInt32.toNat_lt), (``UInt64, ``UInt64.toNat_lt)] do
      if ty.isConstOf t then
        let pf ← mkAppM lem #[d.toExpr]
        let (_, g') ← (← g.assert `hbound (← inferType pf) pf).intro1P
        g := g'
    -- A Go slice is shorter than 2^63 (Go2Lean.Slice.size_lt).
    if ty.isAppOfArity `Go2Lean.Slice 1 then
      let pf ← mkAppM `Go2Lean.Slice.size_lt #[d.toExpr]
      let (_, g') ← (← g.assert `hbound (← inferType pf) pf).intro1P
      g := g'
    -- A string and a map are smaller than 2^63 too.
    if ty.isConstOf `Go2Lean.GoString then
      let pf ← mkAppM `Go2Lean.GoString.size_lt #[d.toExpr]
      let (_, g') ← (← g.assert `hbound (← inferType pf) pf).intro1P
      g := g'
    if ty.isAppOfArity `Go2Lean.GoMap 2 then
      let pf ← mkAppM `Go2Lean.GoMap.size_lt #[d.toExpr]
      let (_, g') ← (← g.assert `hbound (← inferType pf) pf).intro1P
      g := g'
  -- A string has no more runes than bytes (GoString.size_runeSlice_le).
  let mut seen : Array Expr := #[]
  let mut terms : Array Expr := #[]
  terms := terms.push (← instantiateMVars (← g.getType))
  for d in ← getLCtx do
    unless d.isImplementationDetail do terms := terms.push (← instantiateMVars d.type)
  for t in terms do
    let found := (Expr.find? (fun e => e.isAppOfArity `Go2Lean.GoString.runeSlice 1) t)
    if let some e := found then
      let s := e.appArg!
      unless seen.contains s do
        seen := seen.push s
        let pf ← mkAppM `Go2Lean.GoString.size_runeSlice_le #[s]
        let (_, g') ← (← g.assert `hbound (← inferType pf) pf).intro1P
        g := g'
  return [g]

open Lean Elab Tactic Meta in
/-- `go_subst_some` substitutes each hypothesis `x = e` or `e = x` where `x`
is a variable of a struct, `Option` (a pointer) or slice type: the value of a
pointer or of a struct. It does not substitute integer variables, so that
proofs by hand keep the hypotheses that they name. -/
elab "go_subst_some" : tactic => do
  let substable (e : Expr) : MetaM Bool := do
    if !e.isFVar then return false
    let ty ← whnfR (← inferType e)
    let numeric := ty.isConstOf ``Int64 || ty.isConstOf ``Int || ty.isConstOf ``Nat ||
      ty.isConstOf ``Bool || ty.isConstOf ``Int32 || ty.isConstOf ``UInt64 ||
      ty.isConstOf ``Int8 || ty.isConstOf ``Int16 || ty.isConstOf ``UInt8 ||
      ty.isConstOf ``UInt16 || ty.isConstOf ``UInt32
    return !numeric && !(← inferType ty).isProp
  for _ in [0:64] do
    let some (fv, symm) ← withMainContext do
        let lctx ← getLCtx
        lctx.findDeclM? fun d => do
          if d.isImplementationDetail then return none
          let ty ← instantiateMVars d.type
          match ty.eq? with
          | some (_, lhs, rhs) =>
            if (← substable lhs) && !rhs.containsFVar lhs.fvarId! then
              return some (d.fvarId, true)
            else if (← substable rhs) && !lhs.containsFVar rhs.fvarId! then
              return some (d.fvarId, false)
            else return none
          | none => return none
      | return
    let _ := symm
    let ok ← liftMetaTacticAux fun g => do
      try
        let g' ← subst g fv
        return (true, [g'])
      catch _ => return (false, [g])
    unless ok do return

/-- `go_norm` puts a verification condition from `vcgen` in a form for `omega`
and `grind`.

1. It removes the loop-measure and lattice terms that `vcgen` makes.
2. It moves `Int64` facts in the goal and the hypotheses to `Int` with `toInt`.
   The arithmetic lemmas give `Int.bmod (2^64)` terms, that is, wrap-around.
3. It removes each `bmod` where `omega` shows that the value is in range,
   that is, where there is no overflow. -/
macro "go_norm" : tactic => `(tactic| (
  (try simp only [Option.some.injEq, Option.not_isSome, Option.isNone_iff_eq_none,
    Option.isSome_iff_ne_none, Bool.not_eq_true, Option.isSome_eq_false_iff, ne_eq,
    Classical.not_not] at *) <;>
  (try go_subst_some) <;>
  (try simp only [Option.some.injEq] at *) <;>
  (try go_subst_some) <;>
  (try simp only [Std.WP.Variant.evalsTo_ofMeasure, Std.WP.Assertion.NondetFun.evalsTo_pure,
    Std.WP.Variant.evalsBelow_ofMeasure_nat, Lean.Order.meet_prop_eq_and,
    Lean.Order.CompleteLattice.ofProp_prop_eq,
    Int64.lt_iff_toInt_lt, Int64.le_iff_toInt_le, ← Int64.toInt_inj,
    Int64.toInt_add, Int64.toInt_sub, Int64.toInt_neg, Int64.toInt_mul, Int64.toInt_div,
    Int64.toInt_mod, decide_eq_true_eq, decide_eq_false_iff_not, Bool.and_eq_true, Bool.or_eq_true,
    Int64.toInt_ofNat, Int64.toInt_ofNat', Int64.toInt_zero, Int64.toInt_minValue,
    Int64.size, Int.natCast_zero, Int.cast_ofNat_Int, Int.ofNat_eq_natCast,
    Go2Lean.natCast_eq_cast, Go2Lean.toNatClampNeg_eq, Int.reducePow, Nat.reduceMod, UInt8.reduceToNat, UInt16.reduceToNat, UInt32.reduceToNat, UInt64.reduceToNat,
    Int.natCast_add, Int.natCast_one, Classical.not_not,
    ne_eq, Bool.false_eq_true, false_implies, true_implies, Int.not_lt, Int.not_le,
    and_true, true_and, not_true_eq_false, not_false_eq_true, true_or, or_true,
    false_and, and_false, Option.some_ne_none, reduceCtorEq, Option.getD_some, go_simp] at *) <;>
  go_bounds <;>
  (try simp (disch := omega) only [Go2Lean.bmod_of_range, Go2Lean.bmod_of_range',
    Int.tdiv_eq_ediv_of_nonneg, Int.tmod_eq_emod_of_nonneg,
    Go2Lean.bmod_ediv_of_nonneg, Go2Lean.bmod_ediv_of_nonneg'] at *)))

/-- `go_int` proves a verification condition about Go integers: `go_norm`, then
`omega`. -/
macro "go_int" : tactic => `(tactic| (go_norm <;> omega))
