/-
Proofs of the contracts of package mathx.

go2lean made this file. `go2lean gen` adds a proof for each new
function; it does not change the proofs that are here.
-/
import mathx.mathx_gen

open Go2Lean Std.WP

namespace mathx

theorem Clamp.correct : Clamp.spec := by
  intro x lo hi
  go_verify [Clamp]
go_spec Clamp.correct

theorem Gcd.correct : Gcd.spec := by
  intro a b
  go_verify [Gcd]
go_spec Gcd.correct

theorem Isqrt.correct : Isqrt.spec := by
  intro n
  go_verify [Isqrt]
go_spec Isqrt.correct

theorem Search.correct : Search.spec := by
  intro a target
  vcgen [Search]
  -- The bounds, the termination measure, no overflow and no panic.
  all_goals try (go_norm <;> omega)
  -- The loop starts with nothing on either side.
  case vc1 =>
    go_norm
    refine ⟨⟨⟨by omega, by omega⟩, by omega⟩, fun k hk => by omega, fun k hk => by omega⟩
  -- At the end, lo = hi: the two sides of the invariant give the contract.
  case vc4 =>
    rename_i hinv k hk
    go_norm
    exact hinv.2.1 k hk
  case vc5 =>
    rename_i hinv k hk
    go_norm
    exact hinv.2.2.1 k ⟨by omega, hk.2⟩
  -- a[mid] < target, thus lo := mid + 1.
  case vc8 =>
    rename_i hs mb hinv hlt v hveq hv
    go_norm
    obtain ⟨_, ⟨⟨_, _⟩, _⟩, hlo, hhi⟩ := hinv
    refine ⟨by omega, ⟨⟨by omega, by omega⟩, by omega⟩, fun k hk => ?_, hhi⟩
    by_cases hkl : k < lo.toInt
    · exact hlo k ⟨hk.1, hkl⟩
    · have := hs k (lo.toInt + (hi.toInt - lo.toInt) / 2) ⟨⟨hk.1, by omega⟩, by omega⟩
      omega
  -- target <= a[mid], thus hi := mid.
  case vc9 =>
    rename_i hs mb hinv hlt v hveq hv
    go_norm
    obtain ⟨_, ⟨⟨_, _⟩, _⟩, hlo, hhi⟩ := hinv
    refine ⟨by omega, ⟨⟨by omega, by omega⟩, by omega⟩, hlo, fun k hk => ?_⟩
    have := hs (lo.toInt + (hi.toInt - lo.toInt) / 2) k ⟨⟨by omega, hk.1⟩, hk.2⟩
    omega
  case vc10 =>
    rename_i hs mb hinv hexit
    go_norm
    obtain ⟨_, hb, hlo, hhi⟩ := hinv
    exact ⟨hb, hlo, hhi, by omega⟩
go_spec Search.correct

end mathx
