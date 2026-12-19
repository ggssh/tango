/-
Proofs of the contracts in Summaries.

go2lean made this file. `go2lean gen` adds a proof for each new
function; it does not change the proofs that are here.
-/
import examples.summaries.summaries_gen

open Go2Lean Std.WP

namespace examples.summaries

theorem NewCounter.correct : NewCounter.spec := by
  intro n
  go_verify [NewCounter]
go_spec NewCounter.correct

theorem Counter.Next.correct : Counter.Next.spec := by
  intro c
  go_verify [Counter.Next]
go_spec Counter.Next.correct

theorem Ahead.correct : Ahead.spec := by
  intro n
  go_verify [Ahead]
go_spec Ahead.correct

theorem sum.correct : sum.spec := by
  intro p
  go_verify [sum]
go_spec sum.correct

theorem Shifted.correct : Shifted.spec := by
  intro x y
  go_verify [Shifted]
go_spec Shifted.correct

theorem List.Front.correct : List.Front.spec := by
  intro l
  go_verify [List.Front]
go_spec List.Front.correct

theorem First.correct : First.spec := by
  intro l
  go_verify [First]
go_spec First.correct

end examples.summaries
