/-
Proofs of the contracts in Abs.

go2lean made this file. `go2lean gen` adds a proof for each new
function; it does not change the proofs that are here.
-/
import examples.abs.abs_gen

open Go2Lean Std.WP

namespace examples.abs

theorem Abs.correct : Abs.spec := by
  intro x
  go_verify [Abs]
go_spec Abs.correct

/-- The contract of `Abs` without the requires line. -/
def Abs.specNoRequires : Prop :=
  ∀ x : Int64, ⦃ True ⦄ Abs x ⦃ fun result => result.toInt ≥ 0 ⦄

/-- Without the requires line the contract is false: `Abs MinInt64` returns
`MinInt64`, which is negative. (If you try to prove `Abs.specNoRequires` with
`go_verify`, `bv_decide` gives this counterexample.) -/
theorem Abs.specNoRequires_false : ¬ Abs.specNoRequires := by
  intro h
  obtain ⟨r, hr, hpos⟩ := GoM.ok_of_triple (h Int64.minValue) trivial
  have hrun : Abs Int64.minValue = .ok Int64.minValue := rfl
  rw [hrun] at hr
  cases hr
  exact absurd hpos (by decide)

end examples.abs
