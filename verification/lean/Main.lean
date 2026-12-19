import Lean.Data.Json
import TangoVerification

open Lean
open TangoVerification.SSA

private def usage : IO UInt32 := do
  IO.eprintln "usage: tango-verify-ssa [--strict] <certificate.jsonl>..."
  return 2

private def summaryJson
    (verified unverified rejected : Nat)
    (strict : Bool)
    (errors : Array String) : Json :=
  Json.mkObj [
    ("verified", (verified : Json)),
    ("unverified", (unverified : Json)),
    ("rejected", (rejected : Json)),
    ("total", ((verified + unverified + rejected) : Json)),
    ("strict", (strict : Json)),
    ("errors", Json.arr (errors.map Json.str))
  ]

def main (args : List String) : IO UInt32 := do
  let strict := args.contains "--strict"
  let files := args.filter (fun a => a != "--strict")
  if files.isEmpty then
    return ← usage

  let mut verified := 0
  let mut unverified := 0
  let mut rejected := 0
  let mut errors : Array String := #[]
  let mut inputError : Option String := none

  for file in files do
    try
      let content ← IO.FS.readFile file
      for line in content.splitOn "\n" do
        if line.isEmpty then
          continue
        match Json.parse line with
        | .error e =>
            rejected := rejected + 1
            errors := errors.push s!"{file}: JSON error: {e}"
        | .ok json =>
            match parseCert json with
            | .error e =>
                rejected := rejected + 1
                errors := errors.push s!"{file}: invalid certificate: {e}"
            | .ok cert =>
                match ruleOf cert with
                | some _rule =>
                    verified := verified + 1
                | none =>
                    unverified := unverified + 1
                    let kind := if cert.complex then "complex" else "unverified"
                    errors := errors.push (
                      s!"{file}: {kind} {cert.functionName}.{cert.value}: " ++
                        s!"{cert.before.op} -> {cert.after.op}")
    catch e =>
      inputError := some s!"{file}: {e}"

  IO.println (Json.compress (summaryJson verified unverified rejected strict errors))
  match inputError with
  | some e =>
      IO.eprintln s!"tango-verify-ssa: {e}"
      return 2
  | none =>
      if rejected > 0 || (strict && unverified > 0) then
        return 1
      else
        return 0
