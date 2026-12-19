/-
Proofs of the contracts in Ring.

go2lean made this file. `go2lean gen` adds a proof for each new
function; it does not change the proofs that are here.
-/
import examples.ring.ring_gen

open Go2Lean Std.WP

namespace examples.ring

theorem New.correct : New.spec := by
  intro capacity
  go_verify [New]
go_spec New.correct

theorem Ring.Push.correct : Ring.Push.spec := by
  intro r x
  go_verify [Ring.Push]
go_spec Ring.Push.correct

theorem Ring.Pop.correct : Ring.Pop.spec := by
  intro r
  go_verify [Ring.Pop]
go_spec Ring.Pop.correct

theorem Ring.Len.correct : Ring.Len.spec := by
  intro r
  go_verify [Ring.Len]
go_spec Ring.Len.correct

end examples.ring
