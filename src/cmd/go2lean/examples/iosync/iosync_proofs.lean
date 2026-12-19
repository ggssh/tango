/-
Proofs of the contracts in Iosync.

go2lean made this file. `go2lean gen` adds a proof for each new
function; it does not change the proofs that are here.
-/
import examples.iosync.iosync_gen

open Go2Lean Std.WP

namespace examples.iosync

theorem Clamp.correct : Clamp.spec := by
  intro x lo hi
  go_verify [Clamp]
go_spec Clamp.correct

theorem Counter.Inc.correct : Counter.Inc.spec := by
  intro c
  go_verify [Counter.Inc]
go_spec Counter.Inc.correct

theorem Counter.Value.correct : Counter.Value.spec := by
  intro c
  go_verify [Counter.Value]
go_spec Counter.Value.correct

theorem Stats.Hit.correct : Stats.Hit.spec := by
  intro s
  go_verify [Stats.Hit]
go_spec Stats.Hit.correct

theorem Stats.Total.correct : Stats.Total.spec := by
  intro s
  go_verify [Stats.Total]
go_spec Stats.Total.correct

theorem Report.correct : Report.spec := by
  intro w xs
  go_verify [Report]
go_spec Report.correct

theorem ReportErr.correct : ReportErr.spec := by
  intro xs
  go_verify [ReportErr]
go_spec ReportErr.correct

theorem Show.correct : Show.spec := by
  intro x
  go_verify [Show]
go_spec Show.correct

theorem Copy.correct : Copy.spec := by
  intro w r
  go_verify [Copy]
go_spec Copy.correct

theorem Echo.correct : Echo.spec := by
  go_verify [Echo]
go_spec Echo.correct

theorem ExitOn.correct : ExitOn.spec := by
  intro n
  go_verify [ExitOn]
go_spec ExitOn.correct

theorem FatalOn.correct : FatalOn.spec := by
  intro n
  go_verify [FatalOn]
go_spec FatalOn.correct

theorem Getenv.correct : Getenv.spec := by
  intro key «def»
  go_verify [Getenv]
go_spec Getenv.correct

theorem Configure.correct : Configure.spec := by
  intro w
  go_verify [Configure]
go_spec Configure.correct

theorem ExitCode.correct : ExitCode.spec := by
  intro code
  go_verify [ExitCode]
go_spec ExitCode.correct

theorem FatalIfNegative.correct : FatalIfNegative.spec := by
  intro n
  go_verify [FatalIfNegative]
go_spec FatalIfNegative.correct

end examples.iosync
