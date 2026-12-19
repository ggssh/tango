/-
Proofs of the contracts in Shapes.

go2lean made this file. `go2lean gen` adds a proof for each new
function; it does not change the proofs that are here.
-/
import examples.shapes.shapes_gen

open Go2Lean Std.WP

namespace examples.shapes

-- W*H ≤ 2^30 * 2^30 = 2^60: no overflow. omega cannot bound a product, so
-- the proof gives the bound.
theorem Rect.Area.correct : Rect.Area.spec := by
  intro r
  vcgen [Rect.Area]
  go_norm
  obtain ⟨⟨⟨hw0, hw⟩, hh0⟩, hh⟩ := ‹_ ∧ _›
  have := Int.mul_le_mul hw hh hh0 (by decide)
  have := Int.mul_nonneg hw0 hh0
  go_nowrap
go_spec Rect.Area.correct

theorem Square.Area.correct : Square.Area.spec := by
  intro s
  vcgen [Square.Area]
  go_norm
  obtain ⟨hs0, hs⟩ := ‹_ ∧ _›
  have := Int.mul_le_mul hs hs hs0 (by decide)
  have := Int.mul_nonneg hs0 hs0
  go_nowrap
go_spec Square.Area.correct

theorem Kind.correct : Kind.spec := by
  intro s
  vcgen [Kind]
  all_goals go_auto
  -- Neither a Rect nor a Square: the value is nil.
  case vc9 =>
    rename_i x h1 h2 heq
    subst heq
    cases s with
    | nil => simp
    | Rect v => exact absurd rfl (h1 v)
    | Square v => exact absurd rfl (h2 v)
go_spec Kind.correct

theorem SideOf.correct : SideOf.spec := by
  intro s
  go_verify [SideOf]
go_spec SideOf.correct

theorem UnitArea.correct : UnitArea.spec := by
  go_verify [UnitArea]
go_spec UnitArea.correct

end examples.shapes
