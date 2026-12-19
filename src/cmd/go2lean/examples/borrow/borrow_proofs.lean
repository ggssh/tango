/-
Proofs of the contracts in Borrow.

go2lean made this file. `go2lean gen` adds a proof for each new
function; it does not change the proofs that are here.
-/
import examples.borrow.borrow_gen

open Go2Lean Std.WP

namespace examples.borrow

theorem fill.correct : fill.spec := by
  intro a v
  vcgen [fill]
  all_goals (try go_fn_inst)
  -- The loop step: element i is now v, and the others did not change.
  case vc6 =>
    go_norm
    rename_i mb b hinv hlt hset _ _ _ _ _ _
    obtain ⟨hmb, ⟨⟨h0, _⟩, hsize⟩, hk⟩ := hinv
    obtain ⟨hb, hset⟩ := hset
    refine ⟨by omega, ⟨⟨by omega, by omega⟩, by omega⟩, ?_⟩
    intro k hk'
    rw [hset]
    by_cases hki : k.toNat = i.toInt.toNat
    · simp [hki]
    · have hlt' : k < i.toInt := by omega
      simp only [hki, ite_false]
      exact hk k ⟨hk'.1, hlt'⟩
  all_goals (go_norm <;> grind)
go_spec fill.correct

theorem FillPart.correct : FillPart.spec := by
  intro a i j v
  vcgen [FillPart]
  all_goals (try go_fn_inst)
  -- An element of the part: it is the element of r, which fill wrote.
  case vc9 =>
    go_norm
    rename_i h b hr a' x hx hb ha' _ _ _ _ _ _ _ _ _
    have hk := ha'.2 x.toNat
    rw [hk]
    split
    · have := hr.2 ((x.toNat - i.toInt.toNat : Nat) : Int) ⟨by omega, by omega⟩
      simpa using this
    · omega
  all_goals (go_norm <;> grind)
go_spec FillPart.correct

theorem ZeroPrefix.correct : ZeroPrefix.spec := by
  intro a k
  vcgen [ZeroPrefix]
  all_goals (try go_fn_inst)
  all_goals (go_norm <;> grind)
go_spec ZeroPrefix.correct

theorem NewHist.correct : NewHist.spec := by
  intro v
  go_verify [NewHist]
go_spec NewHist.correct

theorem FillRow.correct : FillRow.spec := by
  intro rows i v
  go_verify [FillRow]
go_spec FillRow.correct

theorem setTo.correct : setTo.spec := by
  intro p v
  go_verify [setTo]
go_spec setTo.correct

theorem Set.correct : Set.spec := by
  intro v
  go_verify [Set]
go_spec Set.correct

theorem Counter.Add.correct : Counter.Add.spec := by
  intro c d
  go_verify [Counter.Add]
go_spec Counter.Add.correct

theorem AddTwice.correct : AddTwice.spec := by
  intro n d
  go_verify [AddTwice]
go_spec AddTwice.correct

end examples.borrow
