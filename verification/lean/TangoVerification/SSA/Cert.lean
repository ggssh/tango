import Lean.Data.Json

namespace TangoVerification.SSA

open Lean

structure ValueSnap where
  id : Nat
  op : String
  typeName : String
  typeClass : String
  isConst : Bool
  const : String
  auxInt : String
  auxPresent : Bool
  args : List ValueSnap
  deriving Repr

structure Cert where
  version : String
  packageName : String
  functionName : String
  passName : String
  block : Nat
  value : Nat
  pos : String
  complex : Bool
  before : ValueSnap
  after : ValueSnap
  deriving Repr

private def arrayOrEmpty (j : Json) (key : String) : Except String (Array Json) := do
  match j.getObjVal? key with
  | .error _ => return #[]
  | .ok Json.null => return #[]
  | .ok v => v.getArr?

private def getStringOrEmpty (j : Json) (key : String) : Except String String := do
  match j.getObjVal? key with
  | .error _ => return ""
  | .ok v => v.getStr?

private def validTypeClass (s : String) : Bool :=
  s == "i64" || s == "bool" || s == "tuple" || s == "other"

private partial def parseValueSnapDepth (j : Json) (remaining : Nat) :
    Except String ValueSnap := do
  if remaining == 0 then
    throw "snapshot nesting limit exceeded"
  let id ← (← j.getObjVal? "ID").getNat?
  let op ← (← j.getObjVal? "Op").getStr?
  let typeName ← (← j.getObjVal? "Type").getStr?
  let typeClass ← (← j.getObjVal? "TypeClass").getStr?
  if !validTypeClass typeClass then
    throw s!"invalid type class: {typeClass}"
  let isConst ← (← j.getObjVal? "IsConst").getBool?
  let const ← getStringOrEmpty j "Const"
  let auxInt ← (← j.getObjVal? "AuxInt").getStr?
  let auxPresent ← (← j.getObjVal? "AuxPresent").getBool?
  if isConst && const.toNat?.isNone then
    throw s!"invalid constant value: {const}"
  match auxInt.toNat? with
  | some n =>
      if n ≥ 18446744073709551616 then
        throw s!"AuxInt value out of range: {auxInt}"
  | none => throw s!"invalid AuxInt value: {auxInt}"
  if isConst && (op == "Const64" || op == "ConstBool") then
    match const.toNat? with
    | some n =>
        if n ≥ 18446744073709551616 then
          throw s!"constant value out of range: {const}"
        if auxInt != const then
          throw s!"constant/AuxInt mismatch: {const} vs {auxInt}"
    | none => pure ()
  let argsJson ← arrayOrEmpty j "Args"
  let args ← argsJson.toList.mapM fun a => parseValueSnapDepth a (remaining - 1)
  return { id, op, typeName, typeClass, isConst, const, auxInt, auxPresent, args }

def parseValueSnap (j : Json) : Except String ValueSnap :=
  parseValueSnapDepth j 8

def parseCert (j : Json) : Except String Cert := do
  let version ← (← j.getObjVal? "Version").getStr?
  let packageName ← getStringOrEmpty j "Package"
  let functionName ← (← j.getObjVal? "Function").getStr?
  let passName ← (← j.getObjVal? "Pass").getStr?
  let block ← (← j.getObjVal? "Block").getNat?
  let value ← (← j.getObjVal? "Value").getNat?
  let pos ← getStringOrEmpty j "Pos"
  let complex ← (← j.getObjVal? "Complex").getBool?
  let before ← parseValueSnap (← j.getObjVal? "Before")
  let after ← parseValueSnap (← j.getObjVal? "After")
  if version != "tango-ssa-cert/v0" then
    throw s!"unsupported certificate version: {version}"
  if value != before.id || value != after.id then
    throw s!"value id mismatch: certificate {value}, before {before.id}, after {after.id}"
  return {
    version, packageName, functionName, passName,
    block, value, pos, complex, before, after
  }

end TangoVerification.SSA
