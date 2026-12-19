/-
Proofs of the contracts of package replacer.

go2lean made this file. `go2lean gen` adds a proof for each new
function; it does not change the proofs that are here.
-/
import examples.replacer.replacer_gen

open Go2Lean Std.WP

namespace examples.replacer

/-- No old string is in `s`, so `Replace` gives `s` (`Strings.replacerText_not_found`). -/
theorem Paren.correct : Paren.spec := by
  intro s
  vcgen [Paren]
  all_goals first
    | (subst_vars; simp only [paren]; apply Strings.replacerText_not_found; simp_all)
    | go_auto
go_spec Paren.correct

/-- No old string is in `s`, so `Replace` gives `s` (`Strings.replacerText_not_found`). -/
theorem Escape.correct : Escape.spec := by
  intro s
  vcgen [Escape]
  all_goals first
    | (subst_vars; simp only [escapes]; apply Strings.replacerText_not_found; simp_all)
    | go_auto
go_spec Escape.correct

/-- The kernel computes the text. -/
theorem Example.correct : Example.spec := by
  vcgen [Example]
  all_goals first
    | (subst_vars; decide +kernel)
    | go_auto
go_spec Example.correct

theorem NoPairs.correct : NoPairs.spec := by
  intro s
  go_verify [NoPairs]
go_spec NoPairs.correct

/-- No old string is in `s`, so `Replace` gives `s`
(`Strings.replacerText_not_found`); a non-empty old string gives
`strings.ReplaceAll` (`Strings.replacerText_single`). -/
theorem One.correct : One.spec := by
  intro old new s
  vcgen [One]
  all_goals first
    | (subst_vars; simp only [Strings.replacerOf_ofList]; apply Strings.replacerText_not_found; simp_all)
    | (subst_vars; simp only [Strings.replacerOf_ofList]; apply Strings.replacerText_single; intro h
       simp_all [GoString.eq_default_iff])
    | go_auto
go_spec One.correct

theorem Two.correct : Two.spec := by
  intro o1 n1 o2 n2 s
  go_verify [Two]
go_spec Two.correct

theorem Three.correct : Three.spec := by
  intro o1 n1 o2 n2 o3 n3 s
  go_verify [Three]
go_spec Three.correct

theorem EmptyFirst.correct : EmptyFirst.spec := by
  intro e old new s
  go_verify [EmptyFirst]
go_spec EmptyFirst.correct

theorem EmptyLast.correct : EmptyLast.spec := by
  intro old new e s
  go_verify [EmptyLast]
go_spec EmptyLast.correct

theorem Overlap.correct : Overlap.spec := by
  intro s
  go_verify [Overlap]
go_spec Overlap.correct

theorem Longer.correct : Longer.spec := by
  intro s
  go_verify [Longer]
go_spec Longer.correct

theorem Bytes.correct : Bytes.spec := by
  intro s
  go_verify [Bytes]
go_spec Bytes.correct

/-- `strings.NewReplacer` panics: the proof unfolds it. -/
theorem Odd.correct : Odd.spec := by
  intro a b c s
  vcgen [Odd, Std.stringsNewReplacer]
  all_goals first
    | (simp [Slice.ofList] at *; done)
    | go_auto
go_spec Odd.correct

theorem Seeded.correct : Seeded.spec := by
  intro s t
  go_verify [Seeded]
go_spec Seeded.correct

theorem SeededShort.correct : SeededShort.spec := by
  intro s t
  go_verify [SeededShort]
go_spec SeededShort.correct

end examples.replacer
