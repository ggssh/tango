/-
Go pointers, with one owner.

A pointer `*T` is `Option T`: `none` is nil, and `some v` is a pointer to `v`.
This is the model of a pointer that one variable or field owns, like a box in
Rust. The translator rejects code where two pointers to the same value can
both be used to change it (see `docs/subset.md`), so the model is the same as
Go for the code that it accepts. A linked list or a tree is a nested value;
a cycle cannot be built.
-/
import Go2Lean.Slice

open Std.WP

namespace Go2Lean

/-- Go `*p`. It panics if `p` is nil. -/
def Ptr.get {α : Type} (p : Option α) : GoM α :=
  match p with
  | some v => pure v
  | none => throw (.panic "invalid memory address or nil pointer dereference")

@[spec] theorem Ptr.get_spec {α : Type} (p : Option α) :
    ⦃ p ≠ none ⦄ Ptr.get p ⦃ fun v => p = some v ⦄ := by
  cases p
  · vcgen [Ptr.get]; contradiction
  · vcgen [Ptr.get]

/-- A change through a pointer, such as `p.f = v`: `f` changes the value.
It panics if `p` is nil. `vcgen` unfolds it. -/
@[spec] def Ptr.modify {α : Type} (p : Option α) (f : α → GoM α) : GoM (Option α) := do
  let v ← Ptr.get p
  return some (← f v)

/-- A change of an element, such as `a[i].f = v`. `vcgen` unfolds it. -/
@[spec] def Slice.modify {α : Type} [Inhabited α] (a : Slice α) (i : GoInt) (f : α → GoM α) :
    GoM (Slice α) := do
  let v ← a.get i
  a.set i (← f v)

@[simp, go_simp] theorem Option.getD_some' {α : Type} (v d : α) : (some v).getD d = v := rfl

end Go2Lean

open Lean Elab Tactic Meta in
/-- `go_heap` prepares a verification condition about pointers for `omega`:
it splits each conjunction in the hypotheses, uses each `x = some v` and
`x = none` to rewrite the other hypotheses and the goal, and substitutes the
values of pointers and structs. `go_verify` uses it; it changes the names of
hypotheses, so a proof by hand that names them uses `go_norm` only. -/
elab "go_heap" : tactic => do
  for _ in [0:16] do
    let before ← getMainGoal
    -- Split the conjunctions.
    for _ in [0:64] do
      let some h ← withMainContext do
          (← getLCtx).findDeclM? fun d => do
            if d.isImplementationDetail then return none
            if (← instantiateMVars d.type).isAppOfArity ``And 2 then return some d.fvarId
            return none
        | break
      liftMetaTactic fun g => do
        let gs ← g.cases h
        return gs.toList.map (·.mvarId)
    -- Rewrite with each hypothesis e = some v or e = none, where e is not a variable.
    let hyps ← withMainContext do
      let lctx ← getLCtx
      lctx.foldlM (init := #[]) fun acc d => do
        if d.isImplementationDetail then return acc
        match (← instantiateMVars d.type).eq? with
        | some (_, lhs, rhs) =>
          if !lhs.isFVar && (rhs.isAppOf ``Option.some || rhs.isAppOf ``Option.none) then
            return acc.push d.fvarId
          else return acc
        | none => return acc
    for h in hyps do
      try
        withMainContext do
          let hs ← Term.exprToSyntax (mkFVar h)
          evalTactic (← `(tactic| simp only [$hs:term, Option.some.injEq, reduceCtorEq] at *))
      catch _ => pure ()
    evalTactic (← `(tactic| try go_subst_some))
    evalTactic (← `(tactic| try simp only [go_simp, Option.getD_some, Option.some.injEq,
      Option.getD_none, Int.natCast_add, Int.natCast_one, not_false_eq_true, iff_self,
      and_true, true_and, iff_true, true_iff, not_true_eq_false, reduceCtorEq] at *))
    if (← getUnsolvedGoals).isEmpty then return
    if (← getMainGoal) == before then return
