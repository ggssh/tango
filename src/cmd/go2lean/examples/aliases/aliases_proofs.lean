/-
Proofs of the contracts in Aliases.

go2lean made this file. `go2lean gen` adds a proof for each new
function; it does not change the proofs that are here.
-/
import examples.aliases.aliases_gen

open Go2Lean Std.WP

namespace examples.aliases

theorem Moved.correct : Moved.spec := by
  intro x y
  go_verify [Moved]
go_spec Moved.correct

theorem Inc.correct : Inc.spec := by
  intro a i
  go_verify [Inc]
go_spec Inc.correct

theorem SetFirst.correct : SetFirst.spec := by
  intro l v
  go_verify [SetFirst]
go_spec SetFirst.correct

theorem Fill.correct : Fill.spec := by
  intro a i j v
  vcgen [Fill]
  all_goals (try go_fn_inst)
  all_goals (try (go_norm <;> omega))
  -- The loop is done: k is j - i, so the invariant covers the window.
  case vc6 hinv t ht =>
    go_norm
    obtain ⟨⟨⟨_, _⟩, _⟩, hin, _, _⟩ := hinv
    exact hin t ⟨ht.1, by omega⟩
  case vc7 hinv t ht =>
    go_norm
    obtain ⟨⟨⟨_, _⟩, _⟩, _, hout, _⟩ := hinv
    exact hout t ⟨ht.1, by omega⟩
  -- The loop step: w[k] is a[i + k], which is now v, and no other element
  -- changed.
  case vc15 hinv hlt hi1 b hb =>
    go_norm
    have hk1 : (k.toInt + 1).bmod (2 ^ 64) = k.toInt + 1 :=
      Int.bmod_eq_of_le (by omega) (by omega)
    rw [hk1]
    obtain ⟨hmb, ⟨⟨hk0, hkj⟩, hsz⟩, hin, hout⟩ := hinv
    obtain ⟨hbs, hbe⟩ := hb
    refine ⟨by omega, ⟨⟨by omega, by omega⟩, by omega⟩, ?_, ?_⟩
    · intro t ht
      rw [hbe]
      by_cases h : t.toNat = i_1.toInt.toNat
      · simp [h]
      · simp only [h, ite_false]
        exact hin t ⟨ht.1, by omega⟩
    · intro t ht
      rw [hbe]
      have h : t.toNat ≠ i_1.toInt.toNat := by omega
      simp only [h, ite_false]
      exact hout t ⟨⟨ht.1.1, by omega⟩, by omega⟩
  all_goals (go_norm <;> grind)
go_spec Fill.correct

end examples.aliases
