/-
Models of `sync/atomic` and `sync.Map` for sequential code (issue #70).

Atomic operations are plain operations when there is one goroutine. So an
`atomic.Int64` (or `Int32`, `Uint64`, `Uint32`, `Bool`) has the Lean type of
its value (`Int64`, `Int32`, `UInt64`, `UInt32`, `Bool`), and the methods and
the functions `atomic.AddInt64(&x, d)` and the like are in-out calls, as the
methods of `strings.Builder` are (see `State.lean`): a call gives its results
and then the new value, and the caller takes the new value back.

| Go | Model |
|---|---|
| `c.Load()`, `atomic.LoadInt64(&x)` | `Std.atomicLoad` |
| `c.Store(v)`, `atomic.StoreInt64(&x, v)` | `Std.atomicStore` |
| `c.Add(d)`, `atomic.AddInt64(&x, d)` | `Std.atomicAdd` (the new value, with the wrap-around of Go) |
| `c.Swap(v)`, `atomic.SwapInt64(&x, v)` | `Std.atomicSwap` (the old value) |
| `c.CompareAndSwap(old, new)`, `atomic.CompareAndSwapInt64(&x, old, new)` | `Std.atomicCompareAndSwap` |

A `sync.Map` is a map from a key to a value of type `any`. A key has one of
the basic types that Go can compare (`SyncKey`: the dynamic type is a case, so
`any(1)` and `any(int64(1))` are two keys, as in Go). A `SyncMap V` has a value
type `V` (the `GoAny` of the program). It is never nil: the zero value works.

| Go | Model |
|---|---|
| `m.Load(k)` | `Std.syncMapLoad` |
| `m.Store(k, v)` | `Std.syncMapStore` |
| `m.LoadOrStore(k, v)` | `Std.syncMapLoadOrStore` |
| `m.LoadAndDelete(k)` | `Std.syncMapLoadAndDelete` |
| `m.Delete(k)` | `Std.syncMapDelete` |

`Range`, `Swap`, `CompareAndSwap` and `Clear` of `sync.Map`, and `atomic.Value`
and `atomic.Pointer`, are not modelled.

**Shared memory.** An atomic or a `sync.Map` that is reached through a pointer or
a slice (a field of `*T`, `p.n.Add(1)`, `xs[i].Load()`) is memory that another
goroutine can change: code that the translator does not see (a goroutine of
the caller) can hold the same pointer, and that is not a data race, because
the operations are atomic. So each operation on such a place starts from a
value that the model does not know: `Std.syncShared x` takes a new tick of the
world (`GoIO`, as an input: issue #138) and gives `shared k x`, an `opaque`
value. Then the operation is the sequential one. Two `Load`s through a pointer
give two values that a proof cannot equate, and a `Load` after a `Store`
through a pointer does not give the stored value in a proof. An atomic in a
local variable (or a field of one, or of a value parameter) is not shared:
no other goroutine can reach it, so the sequential model is exact.

**Acquires.** A `Lock` or an `RLock` of a mutex in a struct that another goroutine
can reach (`s.mu.Lock()` with `s` a pointer) is an acquire: another goroutine can
have changed the struct in its own critical section, between an `Unlock` and this
`Lock`. So the lock gives the struct a value of a new tick (`Std.lockShared`,
`Std.lockSharedPtr`, issue #147), and the function runs in `GoIO`. The code after
the lock reads and writes that value: two reads in one critical section are equal,
and a read after a write in it gives the value written. `Unlock` does nothing.
An atomic in such a struct is the same (issue #152): another goroutine can write
the struct and then `s.ready.Store(true)`, and a `Load` (or an `Add`, a `Swap`, a
`CompareAndSwap`) that sees the atomic sees the struct too. So the translator gives
the struct a value of a new tick before the statement of the operation
(`Std.acquireShared`, `Std.acquireSharedPtr`), and the operation is then the
sequential one on the atomic of that value. A `Store` is a release, as an `Unlock`:
it makes no write of another goroutine visible, so it changes only the atomic.
`syncShared` stays for an atomic or a `sync.Map` that is not a field of such a
struct (an element of a slice, a package-level variable).

The compiled code of `shared` is the identity (`sharedImpl`): with one
goroutine, Go gives the value that the goroutine knows, so the differential
test can run the model.
-/
import Go2Lean.Monad
import Go2Lean.Int
import Go2Lean.Map
import Go2Lean.Str
import Go2Lean.Sys

open Std.WP

namespace Go2Lean

/-- The dynamic type and the value of a key of a `sync.Map`: the basic types of Go
that have no float and no complex part. -/
inductive SyncKey where
  | int (v : Int64)
  | int8 (v : Int8)
  | int16 (v : Int16)
  | int32 (v : Int32)
  | int64 (v : Int64)
  | uint (v : UInt64)
  | uint8 (v : UInt8)
  | uint16 (v : UInt16)
  | uint32 (v : UInt32)
  | uint64 (v : UInt64)
  | string (v : GoString)
  | bool (v : Bool)
  deriving DecidableEq

/-- A `sync.Map` that holds values of type `V`. -/
structure SyncMap (V : Type) where
  data : GoMap SyncKey V
  live : data.live = true

instance {V : Type} : Inhabited (SyncMap V) := ⟨⟨GoMap.make, rfl⟩⟩
@[simp, go_simp] theorem SyncMap.data_default {V : Type} : (default : SyncMap V).data = GoMap.make := rfl

instance {V : Type} : GoShow (SyncMap V) := ⟨fun _ => "{}"⟩

/-- The compiled code of `shared`: the value that the goroutine knows (a `placeholder`). -/
def sharedImpl {α : Type} [Inhabited α] (_k : Nat) (x : α) : α := placeholder "shared" fun _ => x

/-- The value of an atomic or a `sync.Map` that another goroutine can reach, at the
tick `k` of the world: a value that the proofs do not know. -/
@[implemented_by sharedImpl]
opaque shared {α : Type} [Inhabited α] (k : Nat) (x : α) : α

namespace Std

/-- An atomic or a `sync.Map` that another goroutine can reach, before an operation
on it: a value of a new tick of the world. -/
def syncShared {α : Type} [Inhabited α] (x : α) : GoIO α := do return shared (← World.fresh) x

@[spec] theorem syncShared_spec {α : Type} [Inhabited α] (x : α) :
    ⦃ fun _ => True ⦄ syncShared x ⦃ fun _ _ => True ⦄ := by
  vcgen [syncShared, World.fresh]

/-- A `sync.Map` that another goroutine can reach, before an operation on it: a map of a
new tick of the world, with fewer than 2^62 keys (no machine has the memory for more, as
for the lengths of `Url.lean`), so that a `Store` does not need to know its size. -/
def syncMapShared {V : Type} (m : SyncMap V) : GoIO (SyncMap V) := do
  let r := shared (← World.fresh) m
  return if r.data.size < 2 ^ 62 then r else default

@[spec] theorem syncMapShared_spec {V : Type} (m : SyncMap V) :
    ⦃ fun _ => True ⦄ syncMapShared m ⦃ fun r _ => r.data.size < 2 ^ 62 ⦄ := by
  vcgen [syncMapShared, World.fresh]
  split <;> simp_all

/-- An acquire on memory that another goroutine can reach (issues #147, #152): the
struct `x` that holds the mutex or the atomic is, after the acquire, a value of a new
tick of the world. Another goroutine can change the struct and then release the mutex
(`Unlock`) or write the atomic (`Store`), so the model does not know the struct after a
`Lock`, or after a `Load`, an `Add`, a `Swap` or a `CompareAndSwap`. The code after it
reads and writes this value as one goroutine does. -/
def acquireShared {α : Type} [Inhabited α] (x : α) : GoIO α := do
  return shared (← World.fresh) x

@[spec] theorem acquireShared_spec {α : Type} [Inhabited α] (x : α) :
    ⦃ fun _ => True ⦄ acquireShared x ⦃ fun _ _ => True ⦄ := by
  vcgen [acquireShared, World.fresh]

/-- `acquireShared` for a pointer to the struct: the value that the pointer points to
is new, and the pointer stays nil or not nil. -/
def acquireSharedPtr {α : Type} [Inhabited α] (p : Option α) : GoIO (Option α) := do
  let k ← World.fresh
  return p.map (shared k)

@[spec] theorem acquireSharedPtr_spec {α : Type} [Inhabited α] (p : Option α) :
    ⦃ fun _ => True ⦄ acquireSharedPtr p ⦃ fun r _ => (r ≠ none ↔ p ≠ none) ⦄ := by
  vcgen [acquireSharedPtr, World.fresh]
  cases p <;> simp

/-- A `Lock` or an `RLock` of a mutex that another goroutine can reach (issue #147):
`acquireShared` of the struct `x` that holds the mutex. The mutex `_m` is evaluated,
so a nil pointer panics as in Go. -/
def lockShared {μ α : Type} [Inhabited α] (_m : μ) (x : α) : GoIO α :=
  acquireShared x

@[spec] theorem lockShared_spec {μ α : Type} [Inhabited α] (m : μ) (x : α) :
    ⦃ fun _ => True ⦄ lockShared m x ⦃ fun _ _ => True ⦄ := by
  vcgen [lockShared]

/-- `lockShared` for a pointer to the struct that holds the mutex: `acquireSharedPtr`. -/
def lockSharedPtr {μ α : Type} [Inhabited α] (_m : μ) (p : Option α) : GoIO (Option α) :=
  acquireSharedPtr p

@[spec] theorem lockSharedPtr_spec {μ α : Type} [Inhabited α] (m : μ) (p : Option α) :
    ⦃ fun _ => True ⦄ lockSharedPtr m p ⦃ fun r _ => (r ≠ none ↔ p ≠ none) ⦄ := by
  vcgen [lockSharedPtr]

/-! ## sync/atomic -/

/-- Go `c.Load()` and `atomic.LoadT(&x)`. -/
def atomicLoad {α : Type} (x : α) : α := x

@[simp, go_simp] theorem atomicLoad_eq {α : Type} (x : α) : atomicLoad x = x := rfl

/-- Go `c.Store(v)` and `atomic.StoreT(&x, v)`: the new value. -/
def atomicStore {α : Type} (_x v : α) : GoM α := pure v

@[spec] theorem atomicStore_spec {α : Type} (x v : α) :
    ⦃ True ⦄ atomicStore x v ⦃ fun r => r = v ⦄ := by
  vcgen [atomicStore]

/-- Go `c.Add(d)` and `atomic.AddT(&x, d)`: the new value, and then the new value. -/
def atomicAdd {α : Type} [Add α] (x d : α) : GoM (α × α) := pure (x + d, x + d)

@[spec] theorem atomicAdd_spec {α : Type} [Add α] (x d : α) :
    ⦃ True ⦄ atomicAdd x d ⦃ fun (r, x') => r = x + d ∧ x' = x + d ⦄ := by
  vcgen [atomicAdd]

/-- Go `c.Swap(v)` and `atomic.SwapT(&x, v)`: the old value, and then the new value. -/
def atomicSwap {α : Type} (x v : α) : GoM (α × α) := pure (x, v)

@[spec] theorem atomicSwap_spec {α : Type} (x v : α) :
    ⦃ True ⦄ atomicSwap x v ⦃ fun (r, x') => r = x ∧ x' = v ⦄ := by
  vcgen [atomicSwap]

/-- Go `c.CompareAndSwap(old, new)` and `atomic.CompareAndSwapT(&x, old, new)`:
whether the value was `old`, and then the new value. -/
def atomicCompareAndSwap {α : Type} [DecidableEq α] (x old new : α) : GoM (Bool × α) :=
  if x = old then pure (true, new) else pure (false, x)

@[spec] theorem atomicCompareAndSwap_spec {α : Type} [DecidableEq α] (x old new : α) :
    ⦃ True ⦄ atomicCompareAndSwap x old new
    ⦃ fun (r, x') => (r = true ↔ x = old) ∧ x' = (if x = old then new else x) ⦄ := by
  vcgen [atomicCompareAndSwap]
  all_goals simp_all

/-! ## sync.Map -/

/-- Go `m.Load(k)`: the value (the zero value if there is none) and whether the key is in the map. -/
def syncMapLoad {V : Type} [Inhabited V] (m : SyncMap V) (k : SyncKey) : GoM (V × Bool) :=
  pure ((m.data.get? k).getD default, (m.data.get? k).isSome)

@[spec] theorem syncMapLoad_spec {V : Type} [Inhabited V] (m : SyncMap V) (k : SyncKey) :
    ⦃ True ⦄ syncMapLoad m k
    ⦃ fun (v, ok) => (ok = true ↔ (m.data.get? k).isSome = true) ∧
        (∀ w, m.data.get? k = some w → v = w ∧ ok = true) ∧
        (m.data.get? k = none → v = default ∧ ok = false) ⦄ := by
  vcgen [syncMapLoad]
  all_goals first
    | (cases h : m.data.get? k <;> simp_all; done)

/-- The map with `k` set to `v`. -/
def syncMapPut {V : Type} (m : SyncMap V) (k : SyncKey) (v : V) : GoM (SyncMap V) :=
  if h : m.data.has k = true ∨ m.data.size + 1 < 2 ^ 63 then
    pure ⟨m.data.put k v, GoMap.live_put m.data k v ⟨m.live, h⟩⟩
  else throw (.panic "out of memory")

@[spec] theorem syncMapPut_spec {V : Type} (m : SyncMap V) (k : SyncKey) (v : V) :
    ⦃ m.data.has k = true ∨ m.data.size + 1 < 2 ^ 63 ⦄ syncMapPut m k v
    ⦃ fun r => (∀ j, r.data.get? j = if j = k then some v else m.data.get? j) ∧
        r.data.size ≤ m.data.size + 1 ⦄ := by
  vcgen [syncMapPut]
  case vc1 h j => exact GoMap.get?_put m.data k j v ⟨m.live, h⟩
  case vc2 h =>
    show (m.data.put k v).size ≤ _
    rw [GoMap.size_put m.data k v ⟨m.live, h⟩]
    split <;> omega
  case vc3 hpre h => exact absurd hpre h

/-- Go `m.Store(k, v)`. -/
def syncMapStore {V : Type} (m : SyncMap V) (k : SyncKey) (v : V) : GoM (SyncMap V) :=
  syncMapPut m k v

@[spec] theorem syncMapStore_spec {V : Type} (m : SyncMap V) (k : SyncKey) (v : V) :
    ⦃ m.data.has k = true ∨ m.data.size + 1 < 2 ^ 63 ⦄ syncMapStore m k v
    ⦃ fun r => (∀ j, r.data.get? j = if j = k then some v else m.data.get? j) ∧
        r.data.size ≤ m.data.size + 1 ⦄ := by
  vcgen [syncMapStore]

/-- Go `m.LoadOrStore(k, v)`: the value that is in the map, whether it was there, and the new map. -/
def syncMapLoadOrStore {V : Type} (m : SyncMap V) (k : SyncKey) (v : V) : GoM (V × Bool × SyncMap V) :=
  match m.data.get? k with
  | some w => pure (w, true, m)
  | none => do
    let m' ← syncMapPut m k v
    pure (v, false, m')

@[spec] theorem syncMapLoadOrStore_spec {V : Type} (m : SyncMap V) (k : SyncKey) (v : V) :
    ⦃ m.data.has k = true ∨ m.data.size + 1 < 2 ^ 63 ⦄ syncMapLoadOrStore m k v
    ⦃ fun (a, loaded, m') =>
        ((∀ w, m.data.get? k = some w → a = w ∧ loaded = true ∧ m' = m) ∧
        (m.data.get? k = none → a = v ∧ loaded = false ∧ m'.data.get? k = some v ∧
          ∀ j, j ≠ k → m'.data.get? j = m.data.get? j)) ∧ m'.data.size ≤ m.data.size + 1 ⦄ := by
  unfold syncMapLoadOrStore
  split
  · rename_i w hw
    vcgen
    all_goals simp_all
  · rename_i hn
    vcgen [syncMapPut]
    case vc1 _ h =>
      refine ⟨⟨fun w hw => by simp_all, fun _ => ⟨rfl, rfl, ?_, ?_⟩⟩, ?_⟩
      · simp [GoMap.get?_put m.data k k v ⟨m.live, h⟩]
      · intro j hj
        simp [GoMap.get?_put m.data k j v ⟨m.live, h⟩, hj]
      · show (m.data.put k v).size ≤ _
        rw [GoMap.size_put m.data k v ⟨m.live, h⟩]
        split <;> omega
    case vc2 _ hpre h => exact absurd hpre h

/-- Go `m.LoadAndDelete(k)`: the value (the zero value if there is none), whether it was there, and the new map. -/
def syncMapLoadAndDelete {V : Type} [Inhabited V] (m : SyncMap V) (k : SyncKey) :
    GoM (V × Bool × SyncMap V) :=
  pure ((m.data.get? k).getD default, (m.data.get? k).isSome,
    ⟨m.data.erase k, by rw [GoMap.live_erase]; exact m.live⟩)

@[spec] theorem syncMapLoadAndDelete_spec {V : Type} [Inhabited V] (m : SyncMap V) (k : SyncKey) :
    ⦃ True ⦄ syncMapLoadAndDelete m k
    ⦃ fun (v, ok, m') => (∀ w, m.data.get? k = some w → v = w ∧ ok = true) ∧
        (m.data.get? k = none → v = default ∧ ok = false) ∧
        (∀ j, m'.data.get? j = if j = k then none else m.data.get? j) ∧
        m'.data.size ≤ m.data.size ⦄ := by
  vcgen [syncMapLoadAndDelete]
  refine ⟨?_, ?_, fun j => GoMap.get?_erase m.data k j, ?_⟩
  · intro w hw; simp [hw]
  · intro hn; simp [hn]
  · show (m.data.erase k).size ≤ _
    have := GoMap.size_erase m.data k
    split at this <;> omega

/-- Go `m.Delete(k)`. -/
def syncMapDelete {V : Type} (m : SyncMap V) (k : SyncKey) : GoM (SyncMap V) :=
  pure ⟨m.data.erase k, by rw [GoMap.live_erase]; exact m.live⟩

@[spec] theorem syncMapDelete_spec {V : Type} (m : SyncMap V) (k : SyncKey) :
    ⦃ True ⦄ syncMapDelete m k
    ⦃ fun r => (∀ j, r.data.get? j = if j = k then none else m.data.get? j) ∧
        r.data.size ≤ m.data.size ⦄ := by
  vcgen [syncMapDelete]
  case vc1 j => exact GoMap.get?_erase m.data k j
  case vc2 =>
    show (m.data.erase k).size ≤ _
    have := GoMap.size_erase m.data k
    split at this <;> omega

end Std

end Go2Lean
