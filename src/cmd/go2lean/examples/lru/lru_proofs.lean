/-
Proofs of the contracts in Lru.

go2lean made this file. `go2lean gen` adds a proof for each new
function; it does not change the proofs that are here.
-/
import examples.lru.lru_gen

open Go2Lean Std.WP

namespace examples.lru

theorem New.correct : New.spec := by
  intro K V _ _ _ _ capacity
  go_verify [New]
go_spec New.correct

theorem find.correct : find.spec := by
  intro K V _ _ _ _ entries k
  vcgen [find]
  all_goals go_auto
  -- One iteration that does not find k: no entry before i + 1 has key k.
  case vc9 =>
    rename_i mb hinv hlt hr e he hne
    go_norm
    obtain ⟨_, ⟨_, _⟩, ⟨_, _⟩, _, hall⟩ := hinv
    refine ⟨by omega, ⟨by omega, by omega⟩, ⟨by omega, by omega⟩, fun h => by omega, fun _ j hj => ?_⟩
    by_cases hji : j < i.toInt
    · exact hall (by omega) j ⟨hj.1, hji⟩
    · obtain rfl : j = i.toInt := by omega
      exact hne
go_spec find.correct

theorem Cache.Get.correct : Cache.Get.spec := by
  intro K V _ _ _ _ c k
  go_verify [Cache.Get]
go_spec Cache.Get.correct

theorem Cache.Put.correct : Cache.Put.spec := by
  intro K V _ _ _ _ c k v
  vcgen [Cache.Put]
  all_goals go_auto
  -- A new entry when the cache is not full: append puts it at the old length.
  case vc28 =>
    rename_i x4 hx4 s hpush hv
    obtain ⟨hsz, hk⟩ := hpush
    refine ⟨(x4.entries.data.size : Int), ⟨⟨by omega, ?_⟩, ?_⟩, ?_⟩
    · simp [hsz]; omega
    · simp [hk]
    · simp [hk]
go_spec Cache.Put.correct

theorem Cache.Len.correct : Cache.Len.spec := by
  intro K V _ _ _ _ c
  go_verify [Cache.Len]
go_spec Cache.Len.correct

end examples.lru
