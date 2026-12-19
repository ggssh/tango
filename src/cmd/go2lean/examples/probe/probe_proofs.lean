/-
Proofs of the contracts in Probe.

go2lean made this file. `go2lean gen` adds a proof for each new
function; it does not change the proofs that are here.
-/
import examples.probe.probe_gen

open Go2Lean Std.WP

namespace examples.probe

/-- The contract of `parsePort`, by hand: the spec of `strconv.ParseUint`
with a nil error (`parseUint_decimal`) and with an error
(`parseUint_decimal_err`). -/
theorem parsePort.correct : parsePort.spec := by
  intro s
  vcgen [parsePort]
  all_goals rename_i r e h hs
  all_goals
    have ⟨d1, d2, d3⟩ := Strconv.parseUint_decimal s 16 (by decide)
    have ⟨f1, f2⟩ := Strconv.parseUint_decimal_err s 16 (by decide)
    have h16 : (16 : Int64).toInt.toNat = 16 := by decide
    rw [← h] at d1 d2 d3 f1 f2
    simp only [h16, Nat.reducePow, Nat.reduceSub] at d1 d2 d3 f1 f2
    simp only [conv_uint64_uint16, Nat.mod_eq_of_lt d3]
  · exact d2 (d1.2 ⟨hs.1, by omega⟩)
  · rw [f1 (by omega)]; rfl
  · rcases f2 hs with h0 | h0 <;> rw [h0] <;> simp
  · subst hs
    have : Strconv.decimal default = -1 := by decide
    rcases f2 (by omega) with h0 | h0
    · rw [h0]; rfl
    · exfalso
      have : (Strconv.parseUint default 10 16).1 = 0 := by decide
      rw [← h] at this
      simp only at this
      rw [this] at h0
      simp at h0
go_spec parsePort.correct

theorem Probe.GetFailureThreshold.correct : Probe.GetFailureThreshold.spec := by
  intro p
  vcgen [Probe.GetFailureThreshold]
  all_goals rename_i h1 h2
  all_goals try simp only [conv_int32_int64]
  all_goals first
    | rfl
    | (rw [h1] at h2; exact absurd h2 (by decide))
    | (exact absurd (Int32.toInt_inj.1 (by rw [h2]; rfl)) h1)
go_spec Probe.GetFailureThreshold.correct

theorem Probe.GetSuccessThreshold.correct : Probe.GetSuccessThreshold.spec := by
  intro p
  vcgen [Probe.GetSuccessThreshold]
  all_goals rename_i h1 h2
  all_goals try simp only [conv_int32_int64]
  all_goals first
    | rfl
    | (rw [h1] at h2; exact absurd h2 (by decide))
    | (exact absurd (Int32.toInt_inj.1 (by rw [h2]; rfl)) h1)
go_spec Probe.GetSuccessThreshold.correct

end examples.probe
