/-
Models of Go standard library functions.

Each model is a Lean function with a spec that is proved here, so a proof
that uses it trusts only the model: that it does what the Go function does.
The differential test checks each model against Go.

| Go | Model |
|---|---|
| `sort.Ints(a)`, `slices.Sort(a)` on `[]int` | `Std.sortInts` |
-/
import Go2Lean.Slice

open Std.WP

namespace Go2Lean.Std

/-- The order of `sort.Ints`. -/
def le64 (x y : Int64) : Bool := decide (x.toInt ≤ y.toInt)

/-- Go `sort.Ints(a)`: sorts `a` in increasing order. The slice is in-out. -/
def sortInts (a : Slice Int64) : GoM (Slice Int64) :=
  pure ⟨(a.data.toList.mergeSort le64).toArray, by
    simp only [List.size_toArray, List.length_mergeSort, Array.length_toList]
    exact a.size_lt⟩

theorem sortInts_pairwise (a : Slice Int64) :
    (a.data.toList.mergeSort le64).Pairwise (fun x y => le64 x y = true) :=
  List.pairwise_mergeSort (fun x y z hxy hyz => by simp [le64] at *; omega)
    (fun x y => by simp [le64]; omega) _

@[spec] theorem sortInts_spec (a : Slice Int64) :
    ⦃ True ⦄ sortInts a ⦃ fun r => r.size = a.size ∧ r.data.toList.Perm a.data.toList ∧
      ∀ p q : Int, (0 ≤ p ∧ p ≤ q) ∧ q < r.size → (r.at! p.toNat).toInt ≤ (r.at! q.toNat).toInt ⦄ := by
  vcgen [sortInts]
  · simp
  · simpa using List.mergeSort_perm _ _
  · rename_i p q hpq
    have hs := sortInts_pairwise a
    have hlen : (a.data.toList.mergeSort le64).length = a.data.size := by simp
    simp only [natCast_eq_cast, List.size_toArray, hlen] at hpq
    have hp : p.toNat < (a.data.toList.mergeSort le64).length := by rw [hlen]; omega
    have hq : q.toNat < (a.data.toList.mergeSort le64).length := by rw [hlen]; omega
    simp only [List.getElem!_toArray, List.getElem!_eq_getElem?_getD,
      List.getElem?_eq_getElem hp, List.getElem?_eq_getElem hq, Option.getD_some]
    by_cases heq : p = q
    · subst heq; exact Int.le_refl _
    · have h := (List.pairwise_iff_getElem.mp hs) p.toNat q.toNat hp hq (by omega)
      simpa [le64] using h

end Go2Lean.Std
