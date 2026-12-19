/-
Proofs of the contracts in Sort.

go2lean made this file. `go2lean gen` adds a proof for each new
function; it does not change the proofs that are here.
-/
import examples.sort.sort_gen

open Go2Lean Std.WP

namespace examples.sort

set_option maxHeartbeats 1000000 in
theorem InsertionSort.correct : InsertionSort.spec := by
  intro a
  vcgen [InsertionSort]
  -- Bounds, termination, no overflow and no panic.
  all_goals try (go_norm <;> omega)
  -- The outer loop starts: a[0..1) is sorted.
  case vc1 =>
    go_norm
    refine ⟨by omega, List.Perm.refl _, fun p q h => ?_⟩
    obtain rfl : p = q := by omega
    exact Int.le_refl _
  -- The outer loop ends: i ≥ len(a), so all of a is sorted.
  case vc3 =>
    rename_i hinv
    go_norm
    exact hinv.2.1.2
  case vc4 =>
    rename_i hinv p q hpq
    go_norm
    obtain ⟨_, _, hs, hend⟩ := hinv
    exact hs p q ⟨⟨hpq.1, by omega⟩, hpq.2⟩
  -- The inner loop starts with j = i.
  case vc5 =>
    rename_i mb hinv hlt
    go_norm
    obtain ⟨_, _, hsp, hs⟩ := hinv
    refine ⟨⟨⟨by omega, by omega⟩, hlt⟩, hsp, fun p q h => hs p q ⟨h, by omega⟩,
      fun p q h => ?_, fun p q h => by omega⟩
    obtain rfl : p = q := by omega
    exact Int.le_refl _
  -- The inner loop ends: a[0..i] is sorted, which is the outer invariant for i+1.
  case vc6 =>
    rename_i mb houter hlt hinner
    go_norm
    obtain ⟨hmb, _, ⟨hsz0, _⟩, _⟩ := houter
    obtain ⟨⟨⟨hj0, hji⟩, hi⟩, ⟨hsz, hperm⟩, h1, h2, h3, hexit⟩ := hinner
    refine ⟨by omega, by omega, ⟨hsz, hperm⟩, fun p q h => ?_⟩
    obtain ⟨⟨⟨hp, hpq⟩, hq⟩, _⟩ := h
    by_cases hqj : q < j.toInt
    · exact h1 p q ⟨⟨hp, hpq⟩, hqj⟩
    by_cases hpj : j.toInt ≤ p
    · exact h2 p q ⟨⟨hpj, hpq⟩, by omega⟩
    by_cases hqj' : j.toInt < q
    · exact h3 p q ⟨⟨⟨hp, by omega⟩, hqj'⟩, by omega⟩
    -- p < j = q: a[p] ≤ a[j-1] ≤ a[j].
    obtain rfl : q = j.toInt := by omega
    have := h1 p (j.toInt - 1)
    by_cases hpe : p = j.toInt - 1
    · subst hpe; omega
    · omega
  -- The inner loop ends because a[j-1] ≤ a[j].
  case vc11 =>
    rename_i mb1 houter hlt mb hinner htrue hj vprev hvprev vcur hvcur hle
    go_norm
    obtain ⟨_, hb, hsp, h1, h2, h3⟩ := hinner
    exact ⟨hb, hsp, h1, h2, h3, by omega⟩
  -- One step: a[j-1] > a[j], swap them, j := j - 1.
  case vc16 =>
    rename_i mb1 houter hlt mb hinner htrue hj vprev hvprev vcur hvcur hgt r hswap
    go_norm
    obtain ⟨hmb, ⟨⟨hj0, hji⟩, hi⟩, ⟨hsz, hperm⟩, h1, h2, h3⟩ := hinner
    obtain ⟨hrsz, hr, hrperm⟩ := hswap
    refine ⟨by omega, ⟨⟨by omega, by omega⟩, by omega⟩, ⟨by omega, hrperm.trans hperm⟩,
      fun p q h => ?_, fun p q h => ?_, fun p q h => ?_⟩
    -- The swap changes only a[j-1] and a[j]. In each case, one or two
    -- instances of the old invariants give the new one.
    · -- a[0..j-1) is sorted: the swap does not change it.
      rw [hr p.toNat, hr q.toNat]
      repeat' split
      all_goals (have := h1 p q; omega)
    · -- a[j-1..i] is sorted: the new a[j-1] is the old a[j], which is the
      -- smallest of a[j-1..i].
      rw [hr p.toNat, hr q.toNat]
      repeat' split
      all_goals (have := h2 p q; have := h2 j.toInt q; have := h3 (j.toInt - 1) q; omega)
    · -- Across j-1: the new a[j] is the old a[j-1], which is at least a[0..j-1).
      rw [hr p.toNat, hr q.toNat]
      repeat' split
      all_goals (have := h1 p (j.toInt - 1); have := h3 p q; omega)
  -- The inner loop ends because j = 0.
  case vc17 =>
    rename_i mb1 houter hlt mb hinner ht1 hj0 ht2
    go_norm
    obtain ⟨_, hb, hsp, h1, h2, h3⟩ := hinner
    exact ⟨hb, hsp, h1, h2, h3, by omega⟩
  case vc24 =>
    rename_i mb hinv hend
    go_norm
    obtain ⟨_, h1, hsp, hs⟩ := hinv
    exact ⟨h1, hsp, hs, hend⟩
go_spec InsertionSort.correct

end examples.sort
