/-
Proofs of the contracts of package statuses.

go2lean made this file. `go2lean gen` adds a proof for each new
function; it does not change the proofs that are here.
-/
import examples.statuses.statuses_gen

open Go2Lean Std.WP

namespace examples.statuses

theorem IsHealthy.correct : IsHealthy.spec := by
  intro c
  go_verify [IsHealthy]
go_spec IsHealthy.correct

theorem Code.correct : Code.spec := by
  intro s
  go_verify [Code]
go_spec Code.correct

theorem Blocked.correct : Blocked.spec := by
  intro phase isJob
  go_verify [Blocked]
go_spec Blocked.correct

end examples.statuses
