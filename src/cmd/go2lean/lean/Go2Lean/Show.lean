/-
`GoShow` prints a value the same way as Go's `fmt.Sprint`, for the
differential test (`go2lean run-diff`): integers in decimal, `true` and
`false`, slices as `[1 2 3]`, and structs as `{1 2}` (the translator makes
the struct instances).
-/
import Go2Lean.Slice
import Go2Lean.Map
import Go2Lean.Str

namespace Go2Lean

class GoShow (α : Type) where
  goShow : α → String

export GoShow (goShow)

instance : GoShow Int8 := ⟨fun x => toString x.toInt⟩
instance : GoShow Int16 := ⟨fun x => toString x.toInt⟩
instance : GoShow Int32 := ⟨fun x => toString x.toInt⟩
instance : GoShow Int64 := ⟨fun x => toString x.toInt⟩
instance : GoShow UInt8 := ⟨fun x => toString x.toNat⟩
instance : GoShow UInt16 := ⟨fun x => toString x.toNat⟩
instance : GoShow UInt32 := ⟨fun x => toString x.toNat⟩
instance : GoShow UInt64 := ⟨fun x => toString x.toNat⟩
instance : GoShow Bool := ⟨fun b => if b then "true" else "false"⟩
instance : GoShow Unit := ⟨fun _ => "()"⟩
instance {α : Type} [GoShow α] : GoShow (Slice α) :=
  ⟨fun a => "[" ++ " ".intercalate (a.data.toList.map goShow) ++ "]"⟩

/-- A byte that is not printable ASCII prints as `\xHH`, as the Go side of the
differential test prints it: a Lean string cannot hold bytes that are not UTF-8. -/
def escByte (c : UInt8) : String :=
  if 0x20 ≤ c ∧ c < 0x7f ∧ c ≠ 0x5c then String.singleton (Char.ofNat c.toNat)
  else
    let h := "0123456789abcdef".toList
    "\\x" ++ String.singleton (h.getD (c.toNat / 16) '0') ++ String.singleton (h.getD (c.toNat % 16) '0')

instance : GoShow GoString := ⟨fun s => String.join (s.data.toList.map escByte)⟩
instance : GoShow (Option Err) := ⟨fun e => match e with | some e => goShow e.text | none => "<nil>"⟩

instance : Ord GoString := ⟨fun a b => compare a.data.toList b.data.toList⟩

/-- A map prints as Go prints it: `map[k1:v1 k2:v2]`, with the keys in order. -/
instance {K V : Type} [GoShow K] [GoShow V] [Ord K] : GoShow (GoMap K V) :=
  ⟨fun m =>
    let es := m.entries.toArray.qsort (fun a b => compare a.1 b.1 == .lt)
    "map[" ++ " ".intercalate (es.toList.map fun (k, v) => goShow k ++ ":" ++ goShow v) ++ "]"⟩

/-- The result of a call: the value, `panic`, or `exit` and the status that the process
gives (the code modulo 256: the operating system keeps its low 8 bits). -/
def showResult {α : Type} (fmt : α → String) : GoM α → String
  | .ok v => fmt v
  | .error (.panic _) => "panic"
  | .error (.exit c) => s!"exit {c % 256}"

end Go2Lean
