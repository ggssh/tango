/-
Proofs of the contracts in Parse.

go2lean made this file. `go2lean gen` adds a proof for each new
function; it does not change the proofs that are here.
-/
import examples.parse.parse_gen

open Go2Lean Std.WP

namespace examples.parse

theorem Digit.correct : Digit.spec := by
  intro s
  go_verify [Digit]
go_spec Digit.correct

theorem DigitSum.correct : DigitSum.spec := by
  intro s
  go_verify [DigitSum]
go_spec DigitSum.correct

theorem Describe.correct : Describe.spec := by
  intro err
  go_verify [Describe]
go_spec Describe.correct

theorem MustDigit.correct : MustDigit.spec := by
  intro s
  go_verify [MustDigit]
go_spec MustDigit.correct

theorem Vowels.correct : Vowels.spec := by
  intro s
  go_verify [Vowels]
go_spec Vowels.correct

end examples.parse
