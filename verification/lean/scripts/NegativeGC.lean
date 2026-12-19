import TangoVerification

open TangoVerification.GC

-- Expected to fail: evacuation only preserves liveness when the pre-state
-- already satisfies LiveInvariant.
example {st st' : GCState} {o target : Nat}
    (h : EvacuateOne st st' o target) : LiveInvariant st' :=
  h.live_invariant
