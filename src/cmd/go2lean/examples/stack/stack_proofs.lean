/-
Proofs of the contracts of package stack.

go2lean made this file. `go2lean gen` adds a proof for each new
function; it does not change the proofs that are here.
-/
import examples.stack.stack_gen

open Go2Lean Std.WP

namespace examples.stack

theorem New.correct : New.spec := by
  intro h0
  go_verify_heap [New]
go_spec New.correct

theorem Stack.Push.correct : Stack.Push.spec := by
  intro s v
  intro h0
  go_verify_heap [Stack.Push, Stack.peeks]
go_spec Stack.Push.correct

theorem Stack.Pop.correct : Stack.Pop.spec := by
  intro s
  intro h0
  go_verify_heap [Stack.Pop]
go_spec Stack.Pop.correct

theorem Stack.Len.correct : Stack.Len.spec := by
  intro s
  intro h0
  go_verify_heap [Stack.Len]
go_spec Stack.Len.correct

end examples.stack
