/-
Proofs of the contracts in Features.

go2lean made this file. `go2lean gen` adds a proof for each new
function; it does not change the proofs that are here.
-/
import examples.features.features_gen

open Go2Lean Std.WP

namespace examples.features

theorem Clamp.correct : Clamp.spec := by
  intro x lo hi
  go_verify [Clamp]
go_spec Clamp.correct

theorem Sign.correct : Sign.spec := by
  intro x
  go_verify [Sign]
go_spec Sign.correct

theorem Move.correct : Move.spec := by
  intro p
  go_verify [Move]
go_spec Move.correct

theorem Widen.correct : Widen.spec := by
  intro r
  go_verify [Widen]
go_spec Widen.correct

theorem Swap.correct : Swap.spec := by
  intro a b
  go_verify [Swap]
go_spec Swap.correct

theorem Shadow.correct : Shadow.spec := by
  intro x
  go_verify [Shadow]
go_spec Shadow.correct

theorem Low8.correct : Low8.spec := by
  intro x
  go_verify [Low8]
go_spec Low8.correct

theorem SafeDiv.correct : SafeDiv.spec := by
  intro n d
  go_verify [SafeDiv]
go_spec SafeDiv.correct

theorem add.correct : add.spec := by
  intro x y
  go_verify [add]
go_spec add.correct

theorem Sum3.correct : Sum3.spec := by
  intro a b c
  go_verify [Sum3]
go_spec Sum3.correct

theorem Bits.correct : Bits.spec := by
  intro x
  go_verify [Bits]
go_spec Bits.correct

theorem CountDown.correct : CountDown.spec := by
  intro n
  go_verify [CountDown]
go_spec CountDown.correct

end examples.features
