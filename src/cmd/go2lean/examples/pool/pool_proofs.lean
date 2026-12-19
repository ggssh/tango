/-
Proofs of the contracts in Pool.

go2lean made this file. `go2lean gen` adds a proof for each new
function; it does not change the proofs that are here.
-/
import examples.pool.pool_gen

open Go2Lean Std.WP

namespace examples.pool

set_option maxRecDepth 100000 in
/-- No reachable state of the program that Pool starts is deadlocked or panicked. -/
theorem Pool.safe : Conc.Safe Pool.system :=
  Conc.cert_safe _ (conc_cert% Pool.system) false (by decide +kernel)

end examples.pool
