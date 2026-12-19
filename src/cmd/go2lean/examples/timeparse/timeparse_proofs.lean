/-
Proofs of the contracts in Timeparse.

go2lean made this file. `go2lean gen` adds a proof for each new
function; it does not change the proofs that are here.
-/
import examples.timeparse.timeparse_gen

open Go2Lean Std.WP

namespace examples.timeparse

theorem Deadline.correct : Deadline.spec := by
  intro s
  go_verify [Deadline]
go_spec Deadline.correct

theorem Timeout.correct : Timeout.spec := by
  intro s «def»
  go_verify [Timeout]
go_spec Timeout.correct

theorem Span.correct : Span.spec := by
  intro «from» to
  go_verify [Span]
go_spec Span.correct

theorem Rounded.correct : Rounded.spec := by
  intro s
  go_verify [Rounded]
go_spec Rounded.correct

end examples.timeparse
