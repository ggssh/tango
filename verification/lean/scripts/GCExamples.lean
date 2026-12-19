import TangoVerification

open TangoVerification.GC

-- These checks exercise the public GC invariants as a client would use them.
example {st st' : GCState} (h : MarkStep st st') (hsafe : LiveInvariant st) :
    LiveInvariant st' :=
  h.live_invariant hsafe

example {st st' : GCState} {o target : Nat}
    (h : EvacuateOne st st' o target) (hsafe : LiveInvariant st) :
    LiveInvariant st' :=
  h.live_invariant hsafe

example {st st' : GCState} {o target : Nat}
    (h : EvacuateOne st st' o target) :
    st'.survivorUsed ≤ st'.survivorCap :=
  h.capacity_ok

example {st st' : GCState} {o target : Nat}
    (h : EvacuateOne st st' o target) :
    st'.forwardedTo o = some target ∧ st'.alive o = false := by
  have hf := h.forwarded_target
  exact ⟨hf.1, hf.2.2.1⟩

example {st st' : GCState} (h : GCStep st st') (hsafe : LiveInvariant st) :
    LiveInvariant st' :=
  h.live_invariant hsafe
