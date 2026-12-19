/-
Proofs of the contracts in Utf8.

go2lean made this file. `go2lean gen` adds a proof for each new
function; it does not change the proofs that are here.
-/
import Go2Lean.Gen.Utf8

open Go2Lean Std.WP

namespace Go2Lean.Utf8

set_option maxRecDepth 100000 in
/-- An entry of the table `first` that is not ASCII or invalid (below 0xF0)
has the length 2, 3 or 4 in its low three bits. The kernel checks the 256
entries. -/
theorem first_len (k : Nat) (hk : k < 256) (h : (first.data[k]!).toNat < 240) :
    2 ≤ (first.data[k]!).toNat % 8 ∧ (first.data[k]!).toNat % 8 ≤ 4 := by
  revert h; revert k; decide +kernel

theorem FullRune.correct : FullRune.spec := by
  intro p
  go_verify [FullRune]
go_spec FullRune.correct

theorem FullRuneInString.correct : FullRuneInString.spec := by
  intro s
  go_verify [FullRuneInString]
go_spec FullRuneInString.correct

theorem decodeRuneSlow.correct : decodeRuneSlow.spec := by
  intro p
  vcgen [decodeRuneSlow]
  -- The table: the length of a non-ASCII entry is from 2 to 4.
  all_goals go_norm
  all_goals subst_vars
  all_goals (try simp only [Int.toNat_natCast] at *)
  all_goals (try have := first_len (p.data[Int.toNat 0]!).toNat (UInt8.toNat_lt _))
  all_goals omega
go_spec decodeRuneSlow.correct

theorem DecodeRune.correct : DecodeRune.spec := by
  intro p
  go_verify [DecodeRune]
go_spec DecodeRune.correct

theorem decodeRuneInStringSlow.correct : decodeRuneInStringSlow.spec := by
  intro s
  vcgen [decodeRuneInStringSlow]
  -- The table: the length of a non-ASCII entry is from 2 to 4.
  all_goals go_norm
  all_goals subst_vars
  all_goals (try simp only [Int.toNat_natCast] at *)
  all_goals (try have := first_len (s.data[Int.toNat 0]!).toNat (UInt8.toNat_lt _))
  all_goals omega
go_spec decodeRuneInStringSlow.correct

theorem DecodeRuneInString.correct : DecodeRuneInString.spec := by
  intro s
  go_verify [DecodeRuneInString]
go_spec DecodeRuneInString.correct

theorem RuneStart.correct : RuneStart.spec := by
  intro b
  go_verify [RuneStart]
go_spec RuneStart.correct

theorem DecodeLastRune.correct : DecodeLastRune.spec := by
  intro p
  go_verify [DecodeLastRune]
go_spec DecodeLastRune.correct

theorem DecodeLastRuneInString.correct : DecodeLastRuneInString.spec := by
  intro s
  go_verify [DecodeLastRuneInString]
go_spec DecodeLastRuneInString.correct

theorem RuneLen.correct : RuneLen.spec := by
  intro r
  go_verify [RuneLen]
go_spec RuneLen.correct

theorem encodeRuneNonASCII.correct : encodeRuneNonASCII.spec := by
  intro p r
  go_verify [encodeRuneNonASCII]
go_spec encodeRuneNonASCII.correct

theorem EncodeRune.correct : EncodeRune.spec := by
  intro p r
  vcgen [EncodeRune]
  -- ASCII: p[0] = byte(r), and byte(r) = r for 0 <= r < 128.
  case vc3 =>
    go_norm
    obtain ⟨hsz, hk⟩ := ‹_ ∧ ∀ (k : Nat), _›
    have h0 := hk 0
    simp only [Int.toNat_zero, ite_true] at h0
    refine ⟨⟨by omega, by omega⟩, fun hr => ⟨trivial, ?_⟩⟩
    rw [Int.toNat_zero, h0, conv_int32_uint8]
    omega
  all_goals go_auto
go_spec EncodeRune.correct

theorem RuneCountInString.correct : RuneCountInString.spec := by
  intro s
  go_verify [RuneCountInString]
go_spec RuneCountInString.correct

theorem RuneCount.correct : RuneCount.spec := by
  intro p
  go_verify [RuneCount]
go_spec RuneCount.correct

theorem ValidRune.correct : ValidRune.spec := by
  intro r
  go_verify [ValidRune]
go_spec ValidRune.correct

theorem appendRuneNonASCII.correct : appendRuneNonASCII.spec := by
  intro p r
  go_verify [appendRuneNonASCII]
go_spec appendRuneNonASCII.correct

theorem AppendRune.correct : AppendRune.spec := by
  intro p r
  go_verify [AppendRune]
go_spec AppendRune.correct

theorem word_string.correct : word_string.spec := by
  intro s
  go_verify [word_string]
go_spec word_string.correct

theorem word_slice_byte.correct : word_slice_byte.spec := by
  intro s
  go_verify [word_slice_byte]
go_spec word_slice_byte.correct

set_option maxHeartbeats 2000000 in
/-- No panic: the checks of the length come before each index. -/
theorem Valid.correct : Valid.spec := by
  intro p
  go_verify [Valid]
go_spec Valid.correct

set_option maxHeartbeats 2000000 in
/-- No panic: the checks of the length come before each index. -/
theorem ValidString.correct : ValidString.spec := by
  intro s
  go_verify [ValidString]
go_spec ValidString.correct

end Go2Lean.Utf8
