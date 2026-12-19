/-
Proofs of the contracts in List.

go2lean made this file. `go2lean gen` adds a proof for each new
function; it does not change the proofs that are here.
-/
import examples.list.list_gen

open Go2Lean Std.WP

namespace examples.list

theorem List.PushFront.correct : List.PushFront.spec := by
  intro l v
  go_verify [List.PushFront]
go_spec List.PushFront.correct

theorem List.PopFront.correct : List.PopFront.spec := by
  intro l
  go_verify [List.PopFront]
go_spec List.PopFront.correct

theorem List.Len.correct : List.Len.spec := by
  intro l
  go_verify [List.Len]
go_spec List.Len.correct

end examples.list
