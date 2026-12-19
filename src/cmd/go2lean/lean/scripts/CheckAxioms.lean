/-
Fail if a theorem in the checked modules uses `sorry` or an axiom other than
the three standard axioms of Lean, or if a contract `F.spec` has no theorem
`F.correct`.

Run: lake env lean --run CheckAxioms.lean [module or file…]

An argument that ends in `.lean` is a file, relative to the project root: the
module of `examples/abs/abs_gen.lean` is `examples.abs.abs_gen`. Another
argument is a module name, such as `Go2Lean`. The script imports them and
checks the declarations of these modules and of their submodules. With no
argument, it checks the files that go2lean makes next to the Go code: each
`*_gen.lean` and `*_proofs.lean` under the current directory, but not in a
directory whose name starts with a dot or is `vendor` or `testdata`.
-/
import Lean

open Lean

/-- The axioms that a proof can use. `bv_decide` and `native_decide` proofs add
native axioms; they are not in this list. -/
def allowedAxioms : List Name := [``propext, ``Classical.choice, ``Quot.sound]

/-- The module of a file: one name part for each part of its path, without `.lean`. -/
def moduleOfFile (path : System.FilePath) : Name :=
  let parts := (path.withExtension "").components.filter (fun c => c != "." && c != "")
  parts.foldl Name.mkStr .anonymous

/-- The files that go2lean makes, under dir. -/
partial def go2leanFiles (dir : System.FilePath) : IO (Array System.FilePath) := do
  let mut out := #[]
  for e in ← dir.readDir do
    if e.fileName.startsWith "." || e.fileName == "vendor" || e.fileName == "testdata" then
      continue
    if ← e.path.isDir then
      out := out ++ (← go2leanFiles e.path)
    else if e.fileName.endsWith "_gen.lean" || e.fileName.endsWith "_proofs.lean" then
      out := out.push e.path
  return out

def main (args : List String) : IO UInt32 := do
  let roots ← if args.isEmpty then
      pure ((← go2leanFiles ".").toList.map moduleOfFile)
    else
      pure (args.map fun a => if a.endsWith ".lean" then moduleOfFile a else a.toName)
  if roots.isEmpty then
    IO.eprintln "no modules to check"
    return 1
  initSearchPath (← findSysroot)
  let imports : Array Import := (roots.map fun r => ({ module := r } : Import)).toArray
  let env ← importModules imports {} (trustLevel := 1024)
  -- A declaration is checked if its module is one of the roots or a submodule.
  let checked : Name → Bool := fun n =>
    match env.getModuleIdxFor? n with
    | some i =>
      let m := env.header.moduleNames[i.toNat]!
      roots.any (·.isPrefixOf m)
    | none => false
  let isThm : ConstantInfo → Bool
    | .thmInfo _ => true
    | _ => false
  let thms := env.constants.toList.filterMap fun (n, ci) =>
    if isThm ci && !n.isInternalDetail && checked n then some n else none
  let mut bad := 0
  let mut trusted : Array Name := #[]
  for n in thms do
    let axs ← (collectAxioms n : CoreM (Array Name)).toIO'
      { fileName := "CheckAxioms", fileMap := default } { env }
    -- A trusted contract (//lean:trusted) is an axiom F.trusted. It is
    -- permitted, and listed below.
    for a in axs do
      if a.isStr && a.getString! == "trusted" && !trusted.contains a then
        trusted := trusted.push a
    let extra := axs.filter fun a => !allowedAxioms.contains a && !(a.isStr && a.getString! == "trusted")
    unless extra.isEmpty do
      IO.eprintln s!"{n} uses {extra.toList}"
      bad := bad + 1
  -- Each generated contract F.spec needs a proof F.correct.
  let specs := env.constants.toList.filterMap fun (n, ci) =>
    match ci with
    | .defnInfo _ =>
      if n.isStr && n.getString! == "spec" && checked n then some n else none
    | _ => none
  let mut unproved := 0
  for n in specs do
    let c := n.getPrefix ++ `correct
    -- A trusted contract has the axiom F.trusted instead of a proof.
    unless env.contains c || env.contains (n.getPrefix ++ `trusted) do
      IO.eprintln s!"{n} has no proof {c}"
      unproved := unproved + 1
  IO.println s!"checked {thms.length} theorems, {bad} with sorry or other axioms"
  unless trusted.isEmpty do
    IO.println s!"the proofs trust these contracts (//lean:trusted): {trusted.toList}"
  IO.println s!"checked {specs.length} contracts, {unproved} without a proof"
  return if bad == 0 && unproved == 0 then 0 else 1
