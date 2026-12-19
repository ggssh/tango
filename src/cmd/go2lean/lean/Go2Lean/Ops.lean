/-
Go integer operations that differ from Lean.

* Go panics on division and remainder by zero; Lean gives a value. `goDiv`
  and `goMod` panic.
* Go converts between integer types modulo 2^n. `conv` does that.

Other operations are the same in Go and Lean, so the translator uses the Lean
operators: `+ - *` wrap around; `/` truncates toward zero; `%` has the sign
of the dividend; `MinInt64 / -1` is `MinInt64`; `>>>` on a signed type is an
arithmetic shift. The translator accepts only constant shift counts that are
less than the width of the type.
-/
import Go2Lean.Monad

open Std.WP

namespace Go2Lean

/-- Go `x / y`. It panics if `y` is zero. -/
def goDiv {α : Type} [Div α] [OfNat α 0] [DecidableEq α] (x y : α) : GoM α :=
  if y = 0 then throw (.panic "integer divide by zero") else pure (x / y)

/-- Go `x % y`. It panics if `y` is zero. -/
def goMod {α : Type} [Mod α] [OfNat α 0] [DecidableEq α] (x y : α) : GoM α :=
  if y = 0 then throw (.panic "integer divide by zero") else pure (x % y)

@[spec] theorem goDiv_spec {α : Type} [Div α] [OfNat α 0] [DecidableEq α] (x y : α) :
    ⦃ y ≠ 0 ⦄ goDiv x y ⦃ fun r => r = x / y ⦄ := by
  vcgen [goDiv]
  contradiction

@[spec] theorem goMod_spec {α : Type} [Mod α] [OfNat α 0] [DecidableEq α] (x y : α) :
    ⦃ y ≠ 0 ⦄ goMod x y ⦃ fun r => r = x % y ⦄ := by
  vcgen [goMod]
  contradiction

/-- The Go integer types, with their values as mathematical integers. -/
class GoInteger (α : Type) where
  toGoInt : α → Int
  /-- The value modulo 2^n, as Go converts. -/
  ofGoInt : Int → α

instance : GoInteger Int8 := ⟨Int8.toInt, Int8.ofInt⟩
instance : GoInteger Int16 := ⟨Int16.toInt, Int16.ofInt⟩
instance : GoInteger Int32 := ⟨Int32.toInt, Int32.ofInt⟩
instance : GoInteger Int64 := ⟨Int64.toInt, Int64.ofInt⟩
instance : GoInteger UInt8 := ⟨fun x => x.toNat, UInt8.ofInt⟩
instance : GoInteger UInt16 := ⟨fun x => x.toNat, UInt16.ofInt⟩
instance : GoInteger UInt32 := ⟨fun x => x.toNat, UInt32.ofInt⟩
instance : GoInteger UInt64 := ⟨fun x => x.toNat, UInt64.ofInt⟩

/-- Go conversion `T(x)` between integer types. -/
def conv {α β : Type} [GoInteger α] [GoInteger β] (x : α) : β :=
  GoInteger.ofGoInt (GoInteger.toGoInt x)

end Go2Lean
