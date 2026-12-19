/-
Proofs of the contracts in Semantics.

go2lean made this file. `go2lean gen` adds a proof for each new
function; it does not change the proofs that are here.
-/
import examples.semantics.semantics_gen

open Go2Lean Std.WP

namespace examples.semantics

theorem Wrap.correct : Wrap.spec := by
  intro x
  go_verify [Wrap]
go_spec Wrap.correct

theorem Neg8.correct : Neg8.spec := by
  intro x
  go_verify [Neg8]
go_spec Neg8.correct

theorem Mul32.correct : Mul32.spec := by
  intro x y
  go_verify [Mul32]
go_spec Mul32.correct

theorem Div.correct : Div.spec := by
  intro a b
  go_verify [Div]
go_spec Div.correct

theorem Rem.correct : Rem.spec := by
  intro a b
  go_verify [Rem]
go_spec Rem.correct

theorem DivPanics.correct : DivPanics.spec := by
  intro a b
  go_verify [DivPanics]
go_spec DivPanics.correct

theorem ShiftR.correct : ShiftR.spec := by
  intro x
  go_verify [ShiftR]
go_spec ShiftR.correct

theorem ShiftL.correct : ShiftL.spec := by
  intro x
  go_verify [ShiftL]
go_spec ShiftL.correct

theorem ToInt8.correct : ToInt8.spec := by
  intro x
  go_verify [ToInt8]
go_spec ToInt8.correct

theorem ToUint32.correct : ToUint32.spec := by
  intro x
  go_verify [ToUint32]
go_spec ToUint32.correct

theorem ToInt64.correct : ToInt64.spec := by
  intro x
  go_verify [ToInt64]
go_spec ToInt64.correct

theorem SubU.correct : SubU.spec := by
  intro x y
  go_verify [SubU]
go_spec SubU.correct

theorem AndNot.correct : AndNot.spec := by
  intro x y
  go_verify [AndNot]
go_spec AndNot.correct

theorem Bits.correct : Bits.spec := by
  intro x y
  go_verify [Bits]
go_spec Bits.correct

theorem MinMax.correct : MinMax.spec := by
  intro a b c
  go_verify [MinMax]
go_spec MinMax.correct

end examples.semantics
