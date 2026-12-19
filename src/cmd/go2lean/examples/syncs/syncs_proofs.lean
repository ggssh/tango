/-
Proofs of the contracts in Syncs.

go2lean made this file. `go2lean gen` adds a proof for each new
function; it does not change the proofs that are here.
-/
import examples.syncs.syncs_gen

open Go2Lean Std.WP

namespace examples.syncs

theorem Counter.Inc.correct : Counter.Inc.spec := by
  intro c
  go_verify [Counter.Inc]
go_spec Counter.Inc.correct

theorem Counter.Get.correct : Counter.Get.spec := by
  intro c
  go_verify [Counter.Get]
go_spec Counter.Get.correct

theorem CountTo.correct : CountTo.spec := by
  intro n
  go_verify [CountTo]
go_spec CountTo.correct

theorem AddAll.correct : AddAll.spec := by
  intro xs
  go_verify [AddAll]
go_spec AddAll.correct

theorem Swap.correct : Swap.spec := by
  intro old v
  go_verify [Swap]
go_spec Swap.correct

theorem SwapNew.correct : SwapNew.spec := by
  intro old v
  go_verify [SwapNew]
go_spec SwapNew.correct

theorem Claim.correct : Claim.spec := by
  intro already
  go_verify [Claim]
go_spec Claim.correct

theorem CAS.correct : CAS.spec := by
  intro cur old new
  go_verify [CAS]
go_spec CAS.correct

theorem Total.correct : Total.spec := by
  intro x d
  go_verify [Total]
go_spec Total.correct

theorem Cas.correct : Cas.spec := by
  intro x old new
  go_verify [Cas]
go_spec Cas.correct

theorem Remember.correct : Remember.spec := by
  intro name other
  go_verify [Remember]
go_spec Remember.correct

theorem Lookup.correct : Lookup.spec := by
  go_verify [Lookup]
go_spec Lookup.correct

theorem Once.correct : Once.spec := by
  intro key first second
  go_verify [Once]
go_spec Once.correct

theorem Forget.correct : Forget.spec := by
  intro key
  go_verify [Forget]
go_spec Forget.correct

theorem Take.correct : Take.spec := by
  intro key v
  go_verify [Take]
go_spec Take.correct

theorem Types.correct : Types.spec := by
  go_verify [Types]
go_spec Types.correct

end examples.syncs
