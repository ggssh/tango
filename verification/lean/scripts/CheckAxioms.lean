import Lean

/-!
Audit every theorem in the TangoVerification library.

Fail if a theorem depends on sorryAx, native_decide, or any axiom outside
Lean's standard propext, Classical.choice, and Quot.sound, or if the project
declares an axiom of its own.

Run: lake env lean --run scripts/CheckAxioms.lean
-/

open Lean

private def allowedAxioms : List Name :=
  [``propext, ``Classical.choice, ``Quot.sound]

private def isProjectModule (m : Name) : Bool :=
  m == `TangoVerification || (`TangoVerification).isPrefixOf m

def main : IO UInt32 := do
  initSearchPath (← findSysroot)
  let env ← importModules #[{ module := `TangoVerification }] {}
  let checked : Name → Bool := fun n =>
    match env.getModuleIdxFor? n with
    | some i => isProjectModule env.header.moduleNames[i.toNat]!
    | none => false

  let mut theoremCount := 0
  let mut declarationCount := 0
  let mut failures := 0
  for (n, ci) in env.constants.toList do
    unless checked n do
      continue
    match ci with
    | .axiomInfo _ =>
        IO.eprintln s!"{n}: project declares an axiom"
        failures := failures + 1
    | .thmInfo _ | .defnInfo _ | .opaqueInfo _ =>
        unless n.isInternalDetail do
          declarationCount := declarationCount + 1
          if ci matches .thmInfo _ then
            theoremCount := theoremCount + 1
          let axs ← (collectAxioms n : CoreM (Array Name)).toIO'
            { fileName := "CheckAxioms", fileMap := default } { env }
          let extra := axs.filter fun a => !allowedAxioms.contains a
          unless extra.isEmpty do
            IO.eprintln s!"{n}: disallowed axioms {extra.toList}"
            failures := failures + 1
    | _ => pure ()

  IO.println s!"checked {declarationCount} declaration(s) ({theoremCount} theorem(s)), {failures} failure(s)"
  return if failures == 0 then 0 else 1
