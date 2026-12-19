/-
Proofs of the contracts of package appends.

go2lean made this file. `go2lean gen` adds a proof for each new
function; it does not change the proofs that are here.
-/
import examples.appends.appends_gen

open Go2Lean Std.WP

namespace examples.appends

theorem Concat.correct : Concat.spec := by
  intro a b
  go_verify [Concat]
go_spec Concat.correct

theorem Twice.correct : Twice.spec := by
  intro a
  vcgen [Twice]
  all_goals (try go_fn_inst)
  -- The second copy: element len(a) + i of the result is element i of the
  -- first copy, which is element i of a.
  case vc5 =>
    go_norm
    rename_i _ out1 out2 i hi h1 h2 _ _
    obtain ⟨hs1, he1⟩ := h1
    obtain ⟨hs2, he2⟩ := h2
    have hk : (↑a.data.size + i).toNat = out1.data.size + i.toNat := by omega
    rw [hk, he2, ite_eq_right (by omega), Nat.add_sub_cancel_left, he1]
    simp
  all_goals (go_norm <;> grind)
go_spec Twice.correct

theorem Buf.Write.correct : Buf.Write.spec := by
  intro b p
  go_verify [Buf.Write]
go_spec Buf.Write.correct

theorem Buf.WriteString.correct : Buf.WriteString.spec := by
  intro b s
  go_verify [Buf.WriteString]
go_spec Buf.WriteString.correct

theorem AppendAll.correct : AppendAll.spec := by
  intro p xs
  go_verify [AppendAll]
go_spec AppendAll.correct

theorem Rotated.correct : Rotated.spec := by
  intro a
  vcgen [Rotated]
  all_goals (try go_fn_inst)
  -- The last element: element len(a) of out, after the append of out[:1],
  -- is element 0 of the part, which is element 0 of a.
  case vc11 =>
    go_norm
    rename_i _ out1 head out2 res h1 h2 _ _ _ _ hhead hres
    obtain ⟨hs1, he1⟩ := h1
    obtain ⟨hs2, he2⟩ := h2
    obtain ⟨hsh, heh⟩ := hhead
    obtain ⟨hsr, her⟩ := hres
    have hk : (↑a.data.size - 1 : Int).toNat = a.data.size - 1 := by omega
    have h0 : Int.toNat 0 + (Int.toNat 1 + (a.data.size - 1) - out1.data.size) = 0 := by
      simp only [Int.toNat_zero, Int.toNat_one]; omega
    rw [hk, her _ (by omega), he2, ite_eq_right (by omega), heh _ (by omega), he1, h0]
    simp
  all_goals (go_norm <;> grind)
go_spec Rotated.correct

theorem Joined.correct : Joined.spec := by
  intro p s
  go_verify [Joined]
go_spec Joined.correct

theorem AppendKey.correct : AppendKey.spec := by
  intro b k
  go_verify [AppendKey]
go_spec AppendKey.correct

theorem AppendEntry.correct : AppendEntry.spec := by
  intro b k v
  go_verify [AppendEntry]
go_spec AppendEntry.correct

theorem AppendKeys.correct : AppendKeys.spec := by
  intro b ks
  vcgen [AppendKeys]
  all_goals (try go_fn_inst)
  all_goals (try go_norm)
  all_goals (try omega)
  -- The bounds of b after a key: the key k = ks[i] has fewer than 100
  -- bytes, by the precondition at i.
  all_goals (try (
    have hks := (‹(_ ∧ _) ∧ _›).2
    have := hks i.toInt ⟨by omega, by omega⟩
    omega))
  all_goals grind
go_spec AppendKeys.correct

theorem Table.correct : Table.spec := by
  intro name k v
  go_verify [Table]
go_spec Table.correct

end examples.appends
