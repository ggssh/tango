/-
Proofs of the contracts in State.

go2lean made this file. `go2lean gen` adds a proof for each new
function; it does not change the proofs that are here.
-/
import examples.state.state_gen

open Go2Lean Std.WP

namespace examples.state

theorem Stars.correct : Stars.spec := by
  intro n
  go_verify [Stars]
go_spec Stars.correct

theorem Quote.correct : Quote.spec := by
  intro s
  go_verify [Quote]
go_spec Quote.correct

theorem Indent.correct : Indent.spec := by
  intro s depth
  go_verify [Indent]
go_spec Indent.correct

theorem RuneBytes.correct : RuneBytes.spec := by
  intro r
  go_verify [RuneBytes]
go_spec RuneBytes.correct

theorem Copy.correct : Copy.spec := by
  intro p
  go_verify [Copy]
go_spec Copy.correct

theorem Append.correct : Append.spec := by
  intro b s
  go_verify [Append]
go_spec Append.correct

theorem Report.correct : Report.spec := by
  intro w name n
  go_verify [Report]
go_spec Report.correct

theorem Sink.Line.correct : Sink.Line.spec := by
  intro s text
  go_verify [Sink.Line]
go_spec Sink.Line.correct

theorem Sink.Text.correct : Sink.Text.spec := by
  intro s
  go_verify [Sink.Text]
go_spec Sink.Text.correct

theorem Reset.correct : Reset.spec := by
  intro b
  go_verify [Reset]
go_spec Reset.correct

theorem FromString.correct : FromString.spec := by
  intro s
  go_verify [FromString]
go_spec FromString.correct

theorem Grow.correct : Grow.spec := by
  intro n
  go_verify [Grow]
go_spec Grow.correct

end examples.state
