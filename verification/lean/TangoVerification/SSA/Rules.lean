import Init.Data.BitVec.Lemmas
import TangoVerification.SSA.Cert

namespace TangoVerification.SSA

open Lean

private def bv64 (n : Nat) : BitVec 64 := BitVec.ofNat 64 n

private def constNat (v : ValueSnap) : Option Nat :=
  if v.isConst then v.const.toNat? else none

-- The verifier interprets only scalar values. Unknown non-constant scalar
-- operations become opaque variables keyed by their SSA value ID.
inductive IntExpr64 where
  | var (id : Nat)
  | const (value : BitVec 64)
  | copy (arg : IntExpr64)
  | add64 (a b : IntExpr64)
  | sub64 (a b : IntExpr64)
  | mul64 (a b : IntExpr64)
  | and64 (a b : IntExpr64)
  | or64 (a b : IntExpr64)
  | xor64 (a b : IntExpr64)
  deriving DecidableEq, Repr

def evalIntExpr (env : Nat → BitVec 64) : IntExpr64 → BitVec 64
  | .var id => env id
  | .const value => value
  | .copy arg => evalIntExpr env arg
  | .add64 a b => evalIntExpr env a + evalIntExpr env b
  | .sub64 a b => evalIntExpr env a - evalIntExpr env b
  | .mul64 a b => evalIntExpr env a * evalIntExpr env b
  | .and64 a b => evalIntExpr env a &&& evalIntExpr env b
  | .or64 a b => evalIntExpr env a ||| evalIntExpr env b
  | .xor64 a b => evalIntExpr env a ^^^ evalIntExpr env b

inductive BoolExpr where
  | var (id : Nat)
  | const (value : Bool)
  | not (arg : BoolExpr)
  deriving DecidableEq, Repr

def evalBoolExpr (env : Nat → Bool) : BoolExpr → Bool
  | .var id => env id
  | .const value => value
  | .not arg => !evalBoolExpr env arg

private def parseIntAtom? (v : ValueSnap) : Option IntExpr64 :=
  if v.typeClass != "i64" then none
  else if v.op == "Const64" then
    if v.isConst && !v.auxPresent && v.auxInt == v.const then
      match constNat v with
      | some n =>
          if n < 18446744073709551616 then
            some (.const (bv64 n))
          else none
      | none => none
    else none
  else if v.isConst then none
  else some (.var v.id)

private def parseIntRoot? (v : ValueSnap) : Option IntExpr64 :=
  if v.typeClass != "i64" then none
  else if v.op == "Const64" then parseIntAtom? v
  else if v.auxPresent || v.auxInt != "0" then none
  else
    match v.op with
    | "Copy" =>
        match v.args with
        | [a] => .copy <$> parseIntAtom? a
        | _ => none
    | "Add64" =>
        match v.args with
        | [a, b] => .add64 <$> parseIntAtom? a <*> parseIntAtom? b
        | _ => none
    | "Sub64" =>
        match v.args with
        | [a, b] => .sub64 <$> parseIntAtom? a <*> parseIntAtom? b
        | _ => none
    | "Mul64" =>
        match v.args with
        | [a, b] => .mul64 <$> parseIntAtom? a <*> parseIntAtom? b
        | _ => none
    | "And64" =>
        match v.args with
        | [a, b] => .and64 <$> parseIntAtom? a <*> parseIntAtom? b
        | _ => none
    | "Or64" =>
        match v.args with
        | [a, b] => .or64 <$> parseIntAtom? a <*> parseIntAtom? b
        | _ => none
    | "Xor64" =>
        match v.args with
        | [a, b] => .xor64 <$> parseIntAtom? a <*> parseIntAtom? b
        | _ => none
    | _ => parseIntAtom? v

private def parseBoolAtom? (v : ValueSnap) : Option BoolExpr :=
  if v.typeClass != "bool" then none
  else if v.op == "ConstBool" then
    if v.isConst && !v.auxPresent && v.auxInt == v.const then
      match constNat v with
      | some 0 => some (.const false)
      | some 1 => some (.const true)
      | _ => none
    else none
  else if v.isConst then none
  else some (.var v.id)

private def parseBoolRoot? (v : ValueSnap) : Option BoolExpr :=
  if v.typeClass != "bool" then none
  else if v.op == "ConstBool" then parseBoolAtom? v
  else if v.auxPresent || v.auxInt != "0" then none
  else match v.op with
    | "Not" =>
        match v.args with
        | [a] => .not <$> parseBoolAtom? a
        | _ => none
    | _ => parseBoolAtom? v

theorem add64_zero (x : BitVec 64) : x + 0 = x := by simp
theorem add64_zero_comm (x : BitVec 64) : 0 + x = x := by simp
theorem sub64_self (x : BitVec 64) : x - x = 0 := by simp
theorem sub64_const_to_add (x c : BitVec 64) : x - c = (-c) + x := by
  rw [BitVec.sub_eq_add_neg, BitVec.add_comm]
theorem mul64_one (x : BitVec 64) : x * 1 = x := by simp
theorem mul64_one_comm (x : BitVec 64) : 1 * x = x := by simp
theorem mul64_zero (x : BitVec 64) : x * 0 = 0 := by simp
theorem mul64_zero_comm (x : BitVec 64) : 0 * x = 0 := by simp
theorem and64_zero (x : BitVec 64) : x &&& 0 = 0 := by simp
theorem and64_zero_comm (x : BitVec 64) : 0 &&& x = 0 := by simp
theorem and64_allOnes (x : BitVec 64) : x &&& BitVec.allOnes 64 = x := by
  exact BitVec.and_allOnes
theorem and64_allOnes_comm (x : BitVec 64) : BitVec.allOnes 64 &&& x = x := by
  rw [BitVec.and_comm]
  exact BitVec.and_allOnes
theorem and64_self (x : BitVec 64) : x &&& x = x := by simp
theorem or64_zero (x : BitVec 64) : x ||| 0 = x := by simp
theorem or64_zero_comm (x : BitVec 64) : 0 ||| x = x := by simp
theorem or64_allOnes (x : BitVec 64) : x ||| BitVec.allOnes 64 = BitVec.allOnes 64 := by
  exact BitVec.or_allOnes
theorem or64_allOnes_comm (x : BitVec 64) : BitVec.allOnes 64 ||| x = BitVec.allOnes 64 := by
  rw [BitVec.or_comm]
  exact BitVec.or_allOnes
theorem or64_self (x : BitVec 64) : x ||| x = x := by simp
theorem xor64_zero (x : BitVec 64) : x ^^^ 0 = x := by simp
theorem xor64_zero_comm (x : BitVec 64) : 0 ^^^ x = x := by simp
theorem xor64_self (x : BitVec 64) : x ^^^ x = 0 := by simp
theorem bool_not_false : (!false) = true := rfl
theorem bool_not_true : (!true) = false := rfl

structure IntCheckResult (before after : IntExpr64) : Type where
  name : String
  sound : ∀ env : Nat → BitVec 64,
    evalIntExpr env before = evalIntExpr env after

structure BoolCheckResult (before after : BoolExpr) : Type where
  name : String
  sound : ∀ env : Nat → Bool,
    evalBoolExpr env before = evalBoolExpr env after

-- Each branch returns both a stable rule name and a proof that the matched
-- transformation preserves the value of every 64-bit integer expression.
private def checkIntPair (before after : IntExpr64) :
    Option (IntCheckResult before after) :=
  match before, after with
  | .add64 (.const c) (.const d), .const r =>
      if h : r = c + d then
        some { name := "add64_const", sound := by intro env; simp [evalIntExpr, h] }
      else none
  | .add64 (.const c) x, .copy y =>
      if hc : c = 0 then
        if hxy : x = y then
          some { name := "add64_zero_left", sound := (by
            intro env
            dsimp [evalIntExpr]
            rw [hc, hxy]
            exact add64_zero_comm _) }
        else none
      else none
  | .add64 x (.const c), .copy y =>
      if hc : c = 0 then
        if hxy : x = y then
          some { name := "add64_zero_right", sound := (by
            intro env
            dsimp [evalIntExpr]
            rw [hc, hxy]
            exact add64_zero _) }
        else none
      else none
  | .sub64 (.const c) (.const d), .const r =>
      if h : r = c - d then
        some { name := "sub64_const", sound := by intro env; simp [evalIntExpr, h] }
      else none
  | .sub64 x (.const c), .add64 (.const nc) y =>
      if hxy : x = y then
        if hnc : nc = -c then
          some { name := "sub64_const_to_add", sound := (by
            intro env
            simp [evalIntExpr, hxy, hnc, sub64_const_to_add]) }
        else none
      else none
  | .sub64 x y, .const r =>
      if hxy : x = y then
        if hr : r = 0 then
          some { name := "sub64_self", sound := (by
            intro env
            dsimp [evalIntExpr]
            rw [hxy, hr]
            exact sub64_self _) }
        else none
      else none
  | .mul64 (.const c) (.const d), .const r =>
      if h : r = c * d then
        some { name := "mul64_const", sound := by intro env; simp [evalIntExpr, h] }
      else none
  | .mul64 (.const c) _, .const r =>
      if hc : c = 0 then
        if hr : r = 0 then
          some { name := "mul64_zero_left", sound := (by
            intro env
            dsimp [evalIntExpr]
            rw [hc, hr]
            exact mul64_zero_comm _) }
        else none
      else none
  | .mul64 _ (.const c), .const r =>
      if hc : c = 0 then
        if hr : r = 0 then
          some { name := "mul64_zero_right", sound := (by
            intro env
            dsimp [evalIntExpr]
            rw [hc, hr]
            exact mul64_zero _) }
        else none
      else none
  | .mul64 (.const c) x, .copy y =>
      if hc : c = 1 then
        if hxy : x = y then
          some { name := "mul64_one_left", sound := (by
            intro env
            dsimp [evalIntExpr]
            rw [hc, hxy]
            exact mul64_one_comm _) }
        else none
      else none
  | .mul64 x (.const c), .copy y =>
      if hc : c = 1 then
        if hxy : x = y then
          some { name := "mul64_one_right", sound := (by
            intro env
            dsimp [evalIntExpr]
            rw [hc, hxy]
            exact mul64_one _) }
        else none
      else none
  | .and64 (.const c) (.const d), .const r =>
      if h : r = c &&& d then
        some { name := "and64_const", sound := by intro env; simp [evalIntExpr, h] }
      else none
  | .and64 (.const c) _, .const r =>
      if hc : c = 0 then
        if hr : r = 0 then
          some { name := "and64_zero_left", sound := (by
            intro env
            dsimp [evalIntExpr]
            rw [hc, hr]
            exact and64_zero_comm _) }
        else none
      else none
  | .and64 _ (.const c), .const r =>
      if hc : c = 0 then
        if hr : r = 0 then
          some { name := "and64_zero_right", sound := (by
            intro env
            dsimp [evalIntExpr]
            rw [hc, hr]
            exact and64_zero _) }
        else none
      else none
  | .and64 (.const c) x, .copy y =>
      if hc : c = BitVec.allOnes 64 then
        if hxy : x = y then
          some { name := "and64_allOnes_left", sound := (by
            intro env
            dsimp [evalIntExpr]
            rw [hc, hxy]
            exact and64_allOnes_comm _) }
        else none
      else none
  | .and64 x (.const c), .copy y =>
      if hc : c = BitVec.allOnes 64 then
        if hxy : x = y then
          some { name := "and64_allOnes_right", sound := (by
            intro env
            dsimp [evalIntExpr]
            rw [hc, hxy]
            exact and64_allOnes _) }
        else none
      else none
  | .and64 x y, .copy z =>
      if hxy : x = y then
        if hxz : z = x then
          some { name := "and64_self", sound := (by
            intro env
            dsimp [evalIntExpr]
            have hzy : z = y := hxz.trans hxy
            rw [hxy, hzy]
            exact and64_self _) }
        else none
      else none
  | .or64 (.const c) (.const d), .const r =>
      if h : r = c ||| d then
        some { name := "or64_const", sound := by intro env; simp [evalIntExpr, h] }
      else none
  | .or64 (.const c) x, .copy y =>
      if hc : c = 0 then
        if hxy : x = y then
          some { name := "or64_zero_left", sound := (by
            intro env
            dsimp [evalIntExpr]
            rw [hc, hxy]
            exact or64_zero_comm _) }
        else none
      else none
  | .or64 x (.const c), .copy y =>
      if hc : c = 0 then
        if hxy : x = y then
          some { name := "or64_zero_right", sound := (by
            intro env
            dsimp [evalIntExpr]
            rw [hc, hxy]
            exact or64_zero _) }
        else none
      else none
  | .or64 (.const c) _, .const r =>
      if hc : c = BitVec.allOnes 64 then
        if hr : r = BitVec.allOnes 64 then
          some { name := "or64_allOnes_left", sound := (by
            intro env
            dsimp [evalIntExpr]
            rw [hc, hr]
            exact or64_allOnes_comm _) }
        else none
      else none
  | .or64 _ (.const c), .const r =>
      if hc : c = BitVec.allOnes 64 then
        if hr : r = BitVec.allOnes 64 then
          some { name := "or64_allOnes_right", sound := (by
            intro env
            dsimp [evalIntExpr]
            rw [hc, hr]
            exact or64_allOnes _) }
        else none
      else none
  | .or64 x y, .copy z =>
      if hxy : x = y then
        if hxz : z = x then
          some { name := "or64_self", sound := (by
            intro env
            dsimp [evalIntExpr]
            have hzy : z = y := hxz.trans hxy
            rw [hxy, hzy]
            exact or64_self _) }
        else none
      else none
  | .xor64 (.const c) (.const d), .const r =>
      if h : r = c ^^^ d then
        some { name := "xor64_const", sound := by intro env; simp [evalIntExpr, h] }
      else none
  | .xor64 (.const c) x, .copy y =>
      if hc : c = 0 then
        if hxy : x = y then
          some { name := "xor64_zero_left", sound := (by
            intro env
            dsimp [evalIntExpr]
            rw [hc, hxy]
            exact xor64_zero_comm _) }
        else none
      else none
  | .xor64 x (.const c), .copy y =>
      if hc : c = 0 then
        if hxy : x = y then
          some { name := "xor64_zero_right", sound := (by
            intro env
            dsimp [evalIntExpr]
            rw [hc, hxy]
            exact xor64_zero _) }
        else none
      else none
  | .xor64 x y, .const r =>
      if hxy : x = y then
        if hr : r = 0 then
          some { name := "xor64_self", sound := (by
            intro env
            dsimp [evalIntExpr]
            rw [hxy, hr]
            exact xor64_self _) }
        else none
      else none
  | _, _ => none

private def checkBoolPair (before after : BoolExpr) :
    Option (BoolCheckResult before after) :=
  match before, after with
  | .not (.const false), .const r =>
      if hr : r = true then
        some { name := "bool_not_false", sound := (by
          intro env
          dsimp [evalBoolExpr]
          rw [hr]
          exact bool_not_false) }
      else none
  | .not (.const true), .const r =>
      if hr : r = false then
        some { name := "bool_not_true", sound := (by
          intro env
          dsimp [evalBoolExpr]
          rw [hr]
          exact bool_not_true) }
      else none
  | _, _ => none

-- A checked rule carries the proof obligation that the rewrite preserves
-- evaluation for every scalar environment. The executable verifier cannot
-- return a verified result without constructing this proof.
inductive CheckedRule (c : Cert) : Type where
  | int (name : String) (before after : IntExpr64)
      (parsedBefore : parseIntRoot? c.before = some before)
      (parsedAfter : parseIntRoot? c.after = some after)
      (sound : ∀ env : Nat → BitVec 64,
        evalIntExpr env before = evalIntExpr env after)
  | bool (name : String) (before after : BoolExpr)
      (parsedBefore : parseBoolRoot? c.before = some before)
      (parsedAfter : parseBoolRoot? c.after = some after)
      (sound : ∀ env : Nat → Bool,
        evalBoolExpr env before = evalBoolExpr env after)

def checkCert (c : Cert) : Option (CheckedRule c) :=
  if c.complex then none
  else if c.before.typeClass == "i64" && c.after.typeClass == "i64" then
    match hb : parseIntRoot? c.before, ha : parseIntRoot? c.after with
    | some before, some after =>
        match checkIntPair before after with
        | some result => some (.int result.name before after hb ha result.sound)
        | none => none
    | _, _ => none
  else if c.before.typeClass == "bool" && c.after.typeClass == "bool" then
    match hb : parseBoolRoot? c.before, ha : parseBoolRoot? c.after with
    | some before, some after =>
        match checkBoolPair before after with
        | some result => some (.bool result.name before after hb ha result.sound)
        | none => none
    | _, _ => none
  else none

def CheckedRule.name {c : Cert} : CheckedRule c → String
  | .int name _ _ _ _ _ => name
  | .bool name _ _ _ _ _ => name

def ruleOf (c : Cert) : Option String :=
  (checkCert c).map CheckedRule.name

theorem checkedRule_sound {c : Cert} (rule : CheckedRule c) :
    match rule with
    | .int _ before after _ _ _ =>
        ∀ env : Nat → BitVec 64,
          evalIntExpr env before = evalIntExpr env after
    | .bool _ before after _ _ _ =>
        ∀ env : Nat → Bool,
          evalBoolExpr env before = evalBoolExpr env after := by
  cases rule with
  | int _ _ _ _ _ sound => exact sound
  | bool _ _ _ _ _ sound => exact sound

end TangoVerification.SSA
