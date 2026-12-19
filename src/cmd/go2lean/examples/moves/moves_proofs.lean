/-
Proofs of the contracts in Moves.

go2lean made this file. `go2lean gen` adds a proof for each new
function; it does not change the proofs that are here.
-/
import examples.moves.moves_gen

open Go2Lean Std.WP

namespace examples.moves

theorem NewStack.correct : NewStack.spec := by
  intro n
  vcgen [NewStack]
  all_goals (try go_fn_inst)
  -- The loop step: element i is now i, and the others did not change.
  case vc7 =>
    go_norm
    rename_i mb b hmk hinv hlt hset _ _ _ _ _
    obtain ⟨hmb, ⟨⟨h0, _⟩, hsize⟩, hk⟩ := hinv
    obtain ⟨hb, hset⟩ := hset
    refine ⟨by omega, ⟨⟨by omega, by omega⟩, by omega⟩, ?_⟩
    intro k hk'
    rw [hset]
    by_cases hki : k.toNat = i.toInt.toNat
    · simp [hki]; omega
    · have hlt' : k < i.toInt := by omega
      simp only [hki, ite_false]
      exact hk k ⟨hk'.1, hlt'⟩
  all_goals (go_norm <;> grind)
go_spec NewStack.correct

theorem Stack.Pop.correct : Stack.Pop.spec := by
  intro s
  vcgen [Stack.Pop]
  all_goals (try go_fn_inst)
  -- The result: the part keeps the elements below the top, which the
  -- write of the top did not change.
  case vc13 =>
    go_norm
    rename_i st v part res _ _ _ _ hpart hv hw
    refine ⟨by omega, hv, ?_⟩
    intro i hi
    have h1 := hpart.2 i.toNat (by omega)
    have h2 := hw.2 i.toNat
    simp only [Int.toNat_zero, Nat.zero_add] at h1
    rw [h1, h2]
    have hne : i.toNat ≠ st.items.data.size - 1 := by omega
    simp [hne]
  all_goals (go_norm <;> grind)
go_spec Stack.Pop.correct

theorem Stack.Replace.correct : Stack.Replace.spec := by
  intro s n
  go_verify [Stack.Replace]
go_spec Stack.Replace.correct

theorem Ends.correct : Ends.spec := by
  intro a
  go_verify [Ends]
go_spec Ends.correct

theorem Grown.correct : Grown.spec := by
  intro n v
  go_verify [Grown]
go_spec Grown.correct

theorem Counts.correct : Counts.spec := by
  intro k v
  go_verify [Counts]
go_spec Counts.correct

end examples.moves
