/-
The `go_simp` lemma set. `go_norm` uses it, and library files add lemmas to it,
for example `Slice.toInt_len`. Lean requires a simp set to be registered in its
own module.
-/
import Lean

register_simp_attr go_simp

/-- The `heap_simp` lemma set (issue #90): the lemmas that the translator
makes for the heap `Mem` of a package, which turn `HasStore.store h` into
the field of `h` for the store. `go_mem` uses it. -/
register_simp_attr heap_simp
