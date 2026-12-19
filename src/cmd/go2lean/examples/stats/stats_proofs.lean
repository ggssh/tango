/-
Proofs of the contracts in Stats.

go2lean made this file. `go2lean gen` adds a proof for each new
function; it does not change the proofs that are here.
-/
import examples.stats.stats_gen

open Go2Lean Std.WP

namespace examples.stats

theorem Median.correct : Median.spec := by
  intro a
  go_verify [Median]
go_spec Median.correct

theorem UsesTrusted.correct : UsesTrusted.spec := by
  intro x
  go_verify [UsesTrusted]
go_spec UsesTrusted.correct

end examples.stats
