namespace TangoVerification.GC

inductive Phase where
  | marking
  | evacuating
  | sweeping
  | idle
  deriving DecidableEq, Repr

inductive GABState where
  | active
  | pinned
  | evacuated
  | survivor
  deriving DecidableEq, Repr

structure GCState where
  phase : Phase
  gabState : Nat → GABState
  objGab : Nat → Nat
  alive : Nat → Bool
  payload : Nat → Nat
  marked : Nat → Bool
  forwardedTo : Nat → Option Nat
  roots : Nat → Bool
  refs : Nat → Nat → Bool
  survivorUsed : Nat
  survivorCap : Nat

inductive Reachable (st : GCState) : Nat → Prop where
  | root {o : Nat} : st.roots o = true → Reachable st o
  | edge {o q : Nat} : Reachable st o → st.refs o q = true → Reachable st q

def LiveInvariant (st : GCState) : Prop :=
  ∀ o, Reachable st o → st.alive o = true

structure MarkStep (st st' : GCState) : Prop where
  phaseBefore : st.phase = Phase.marking
  phaseAfter : st'.phase = Phase.evacuating
  rootsMarked : ∀ o, st.roots o = true → st'.marked o = true
  closed : ∀ o q, st'.marked o = true → st.refs o q = true → st'.marked q = true
  graphSame : st'.roots = st.roots ∧ st'.refs = st.refs
  aliveSame : st'.alive = st.alive

theorem MarkStep.reachable_marked
    {st st' : GCState} (h : MarkStep st st') {o : Nat}
    (hr : Reachable st o) : st'.marked o = true := by
  induction hr with
  | root hroot => exact h.rootsMarked _ hroot
  | edge _ href ih => exact h.closed _ _ ih href

theorem MarkStep.live_invariant
    {st st' : GCState} (h : MarkStep st st') (hsafe : LiveInvariant st) :
    LiveInvariant st' := by
  intro o hr
  have hr' : Reachable st o := by
    induction hr with
    | root hroot =>
        exact Reachable.root (by simpa [h.graphSame.1] using hroot)
    | edge _ href ih =>
        exact Reachable.edge ih (by simpa [h.graphSame.2] using href)
  have halive := hsafe o hr'
  rw [h.aliveSame]
  exact halive

def remapOne (o target x : Nat) : Nat :=
  if x = o then target else x

theorem remapOne_self (o target : Nat) : remapOne o target o = target := by
  simp [remapOne]

theorem remapOne_other {o target x : Nat} (hx : x ≠ o) :
    remapOne o target x = x := by
  simp [remapOne, hx]

theorem remapOne_eq_self_of_ne {o target x : Nat}
    (h : remapOne o target x ≠ target) :
    remapOne o target x = x := by
  unfold remapOne at h ⊢
  by_cases hx : x = o
  · subst x
    simp at h
  · simp [hx]

structure EvacuateOne (st st' : GCState) (o target : Nat) : Prop where
  phaseBefore : st.phase = Phase.evacuating
  phaseAfter : st'.phase = Phase.sweeping
  distinct : o ≠ target
  srcAlive : st.alive o = true
  srcUnpinned : st.gabState (st.objGab o) ≠ GABState.pinned
  srcNoForward : st.forwardedTo o = none
  dstEmpty : st.alive target = false
  dstSurvivor : st.gabState (st.objGab target) = GABState.survivor
  dstNoForward : st.forwardedTo target = none
  dstNoRoots : st.roots target = false
  dstNoRefs : ∀ q, st.refs target q = false
  payloadSame : st.payload target = st.payload o
  capacityBefore : st.survivorUsed + 1 ≤ st.survivorCap
  survivorUsedAfter : st'.survivorUsed = st.survivorUsed + 1
  survivorCapAfter : st'.survivorCap = st.survivorCap
  payloadAfter : st'.payload = st.payload
  aliveAfter : ∀ x, st'.alive x = true ↔
    ∃ p, st.alive p = true ∧ remapOne o target p = x
  aliveUnchangedOther : ∀ x, x ≠ o → x ≠ target → st'.alive x = st.alive x
  aliveTargetAfter : st'.alive target = true
  aliveSourceAfter : st'.alive o = false
  rootsAfter : ∀ x, st'.roots x = true ↔
    ∃ p, st.roots p = true ∧ remapOne o target p = x
  refsAfter : ∀ a q, st'.refs a q = true ↔
    ∃ p r, st.refs p r = true ∧ remapOne o target p = a ∧ remapOne o target r = q
  forwardedAfter : ∀ x, st'.forwardedTo x =
    if x = o then some target else st.forwardedTo x
  gabStateAfter : st'.gabState = st.gabState
  objGabAfter : st'.objGab = st.objGab
  markedAfter : st'.marked = st.marked

theorem EvacuateOne.reachable_mapped
    {st st' : GCState} {o target : Nat}
    (h : EvacuateOne st st' o target) {p : Nat}
    (hr : Reachable st p) :
    Reachable st' (remapOne o target p) := by
  induction hr with
  | root hroot =>
      apply Reachable.root
      exact (h.rootsAfter _).2 ⟨_, hroot, rfl⟩
  | edge _ href ih =>
      apply Reachable.edge ih
      exact (h.refsAfter _ _).2 ⟨_, _, href, rfl, rfl⟩

theorem EvacuateOne.reachable_live
    {st st' : GCState} {o target : Nat}
    (h : EvacuateOne st st' o target) (hsafe : LiveInvariant st)
    {p : Nat} (hr : Reachable st p) :
    st'.alive (remapOne o target p) = true := by
  exact (h.aliveAfter _).2 ⟨p, hsafe p hr, rfl⟩

theorem EvacuateOne.reachable_preimage
    {st st' : GCState} {o target q : Nat}
    (h : EvacuateOne st st' o target) (hsafe : LiveInvariant st)
    (hr : Reachable st' q) :
    ∃ p, Reachable st p ∧ remapOne o target p = q := by
  induction hr with
  | root hroot =>
      rcases (h.rootsAfter _).1 hroot with ⟨p, hroot', hmap⟩
      exact ⟨p, Reachable.root hroot', hmap⟩
  | @edge src dst hreach href ih =>
      rcases ih with ⟨p, hpReach, hpMap⟩
      rcases (h.refsAfter _ _).1 href with ⟨a, b, hab, haMap, hbMap⟩
      have hp_ne_target : p ≠ target := by
        intro hpt
        have hpTarget : Reachable st target := by
          simpa [hpt] using hpReach
        have halive := hsafe target hpTarget
        rw [h.dstEmpty] at halive
        cases halive
      have haReach : Reachable st a := by
        by_cases hsrc : src = target
        · have hoReach : Reachable st o := by
            have hp_o : p = o := by
              have hm := hpMap
              rw [hsrc] at hm
              unfold remapOne at hm
              by_cases hpo : p = o
              · exact hpo
              · simp [hpo] at hm
                exact False.elim (hp_ne_target hm)
            rw [hp_o] at hpReach
            exact hpReach
          have ha_ne_target : a ≠ target := by
            intro hat
            have hbad : st.refs target b = true := by
              rw [← hat]
              exact hab
            rw [h.dstNoRefs b] at hbad
            cases hbad
          have ha_o : a = o := by
            have hm := haMap
            rw [hsrc] at hm
            unfold remapOne at hm
            by_cases hao : a = o
            · exact hao
            · simp [hao] at hm
              exact False.elim (ha_ne_target hm)
          rw [ha_o]
          exact hoReach
        · have hp_ne_remap_target : remapOne o target p ≠ target := by
            rw [hpMap]
            exact hsrc
          have ha_ne_remap_target : remapOne o target a ≠ target := by
            rw [haMap]
            exact hsrc
          have hp_self := remapOne_eq_self_of_ne hp_ne_remap_target
          have ha_self := remapOne_eq_self_of_ne ha_ne_remap_target
          have hap : a = p := by
            calc
              a = remapOne o target a := ha_self.symm
              _ = src := haMap
              _ = remapOne o target p := hpMap.symm
              _ = p := hp_self
          rw [hap]
          exact hpReach
      have hbReach : Reachable st b := Reachable.edge haReach hab
      exact ⟨b, hbReach, hbMap⟩

theorem EvacuateOne.live_invariant
    {st st' : GCState} {o target : Nat}
    (h : EvacuateOne st st' o target) (hsafe : LiveInvariant st) :
    LiveInvariant st' := by
  intro q hr
  rcases h.reachable_preimage hsafe hr with ⟨p, hpReach, hpMap⟩
  have halive := h.reachable_live hsafe hpReach
  rwa [hpMap] at halive

theorem EvacuateOne.forwarded_target
    {st st' : GCState} {o target : Nat}
    (h : EvacuateOne st st' o target) :
    st'.forwardedTo o = some target ∧
      st'.alive target = true ∧
      st'.alive o = false ∧
      st'.payload target = st'.payload o ∧
      st'.forwardedTo target = none := by
  refine ⟨?_, h.aliveTargetAfter, h.aliveSourceAfter, ?_, ?_⟩
  · simp [h.forwardedAfter o]
  · rw [h.payloadAfter]
    exact h.payloadSame
  · rw [h.forwardedAfter target]
    have hto : target ≠ o := Ne.symm h.distinct
    simp [hto, h.dstNoForward]

theorem EvacuateOne.pinned_preserved
    {st st' : GCState} {o target x g : Nat}
    (h : EvacuateOne st st' o target)
    (hxgab : st.objGab x = g)
    (hpinned : st.gabState g = GABState.pinned) :
    st'.alive x = st.alive x ∧
      st'.forwardedTo x = st.forwardedTo x := by
  have hxo : x ≠ o := by
    intro hx
    apply h.srcUnpinned
    calc
      st.gabState (st.objGab o) = st.gabState g := by rw [← hx, hxgab]
      _ = GABState.pinned := hpinned
  have hxt : x ≠ target := by
    intro hx
    have hgab : st.gabState (st.objGab target) = GABState.pinned := by
      rw [← hx, hxgab, hpinned]
    have hps : GABState.pinned = GABState.survivor := hgab.symm.trans h.dstSurvivor
    cases hps
  constructor
  · exact h.aliveUnchangedOther x hxo hxt
  · simp [h.forwardedAfter x, hxo]

theorem EvacuateOne.capacity_ok
    {st st' : GCState} {o target : Nat}
    (h : EvacuateOne st st' o target) :
    st'.survivorUsed ≤ st'.survivorCap := by
  rw [h.survivorUsedAfter, h.survivorCapAfter]
  exact h.capacityBefore

inductive GCStep (st st' : GCState) : Prop where
  | mark (h : MarkStep st st') : GCStep st st'
  | evacuate {o target : Nat} (h : EvacuateOne st st' o target) : GCStep st st'

theorem GCStep.live_invariant
    {st st' : GCState} (h : GCStep st st') (hsafe : LiveInvariant st) :
    LiveInvariant st' := by
  cases h with
  | mark hm => exact hm.live_invariant hsafe
  | evacuate he => exact he.live_invariant hsafe

end TangoVerification.GC
