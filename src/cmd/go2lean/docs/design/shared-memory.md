# Design: shared memory (aliasing) of slices and pointers

Issue #62. Status: agreed by Alex on 2026-12-09 (PR #83).

## 1. The problem

In the model now, a slice, a map and a pointer are values with one owner
(`Slice α`, `Map κ ν`, `Option T`). A function that writes one returns the new
value, and the caller takes it back. This is the same as Go when no other name
shares the memory. The translator rejects the code where memory can be shared
(`docs/subset.md`, "Shared memory" and "Pointers").

A run of `go2lean needs -all` over Kit and 39 popular modules found these
rejections:

| # | Construct | Modules | Uses |
|---|---|---|---|
| R1 | A copy of a pointer in a function that writes through a pointer | 24 | 454 |
| R2 | A slice expression in a function that writes | 22 | 548 |
| R3 | A slice argument that is written must be a variable | 21 | 383 |
| R4 | The address of a variable | 25 | 339 |
| R5 | A copy of a slice or map shares memory | 26 | 200 |
| R6 | A return of a pointer that is not new | 23 | 208 |
| R7 | This use of `append` | 21 | 214 |
| R8 | A slice in a struct shares memory | 21 | 161 |
| R9 | A function value in a struct | 22 | 57 |

Most of these uses do not need a heap. In most of them, the second name
points to a place that the translator knows: a variable, a field of it, an
element, or a part of a slice. Or the first name is not used again. A heap
is necessary only when the program keeps two names for one value and the
translator cannot know at translation time which value a name points to: a
doubly linked list, a graph, a node in a map and in a list, a pointer
comparison.

## 2. The proposal in short

Use two levels, and keep the model that we have for all code that it accepts
now.

1. **Places (no heap).** Extend the translator with *places*, *moves* and
   *borrows*. The Lean model of memory does not change. A name that points to
   a known place becomes that place in Lean. Most of R1 to R8 go here.
2. **A heap, for marked types only.** A struct type with `//lean:heap` lives in
   a heap. A pointer to it is an address. The functions that use the type run
   in a state monad. The rest of the program stays in the value model. This is
   for the data structures that really share nodes.

R9 is not about memory. It goes to a separate issue (see section 7).

Separation logic (`iris-lean`) stays the last choice, as `PLAN.md` says. Step 6
tests whether level 2 needs it.

## 3. Level 1: places, moves and borrows

### 3.1 Places

A *place* is a root and a path. The root is a local variable or a parameter.
The path is a list of steps: a field `.f`, a pointer step `*`, an index `[i]`,
a map key `[k]`, and a part of a slice `[i:j]`. For example, `l.head.Next.Val`,
`a[i:j]` and `s.items[k]`.

The translator gives each place two Lean functions: read the value at the place,
and write a new value at the place. For a field and an index these exist now
(`Ptr.modify`, `Slice.modify`, `{ s with f := v }`). For a part of a slice they
are new: `Slice.extract a i j` and `Slice.splice a i j b` (write `b` over
elements `i` to `j` of `a`). Each has a proved spec.

### 3.2 Aliases to a known place

When a function makes a new name for a place, the translator records the place
and does not make a copy:

```go
p := &x            // p is the place x
n := l.head        // n is the place l.head (a pointer value)
e := &a[i]         // e is the place a[i0], where i0 is the value of i now
b := a[i:j]        // b is the place a[i0:j0]
```

Each later use of the alias is a use of the place: `p.f = 1` writes `x.f`,
`b[k] = v` writes `a[i0+k]` (after the Go bounds check on `k` against
`j0 - i0`), and `len(b)` is `j0 - i0`. A write to `x` is visible through `p`,
as in Go. So both names can be used, also in the same statement.

This is correct while the place stays the same memory. The translator rejects
the alias if a step of the path changes while the alias is live:

- an assignment to the root or to a prefix of the path, other than through the
  path (`l.head = m` while `n` is live; `a = append(a, v)` while `b` is live,
  because `append` can move the elements);
- `append` on a part of a slice (`b = append(b, v)`), because Go can write the
  element after `b` in `a`; the model has no capacity;
- an alias whose place is not the same on all paths (`if c { p = &x } else { p = &y }`).
  A pointer that walks a list in a loop (`p = p.Next`) in a function that
  writes through `p` is in this case. Section 3.6 has a form for it.

The index values are fixed when the alias is made (`i0`, `j0`), as Go fixes the
address.

This covers most of R1 (a copy of a pointer), R2 (a slice expression), R4 (the
address of a variable, used in the function) and the local part of R5.

### 3.3 Borrows at a call

A call that writes a slice or pointer argument is an in-out call now, but the
argument must be a variable (R3). With places, the argument can be any place:

```go
sort.Ints(a[:k])           // a := splice a 0 k (sort (extract a 0 k))
s.items[0] = 1             // a field: this works now
fill(s.items)              // s := { s with items := fill s.items }
parse(&cfg)                // cfg := (parse (some cfg)).get
```

This is correct when nothing else uses the memory during the call. The
existing check "the same slice two times in one call" becomes "two arguments
whose places overlap, and one of them is written". Two places overlap if one is
a prefix of the other, or both are parts of the same slice. The translator does
not try to show that two parts are disjoint: `swapHalves(a[:k], a[k:])` stays
an error in level 1.

This covers R3 and the call part of R4.

### 3.4 Moves and copies that are not written

A copy `b := a` of a slice or a map (R5) is the same in the model and in Go
when one of these is true:

- **a move:** `a` is not used after the copy (a liveness check);
- **no writes:** neither name is written, and no `append` is done on either,
  while both are live.

A slice that goes into a struct (R8: `s.items = items`, `&T{items: items}`)
is a move of `items` if the function does not use `items` after it. For a
parameter, the move must also be true at the caller: see 3.5.

### 3.5 Summaries of functions

Some rules need facts about the called function. The translator computes a
summary for each function of the package (and reads it for each other package
of the program):

- the parameters that it writes (this exists now: in-out parameters);
- the parameters that it **keeps** (it stores them in a result or in a place
  that lives after the call). At the call, the argument must be a move: the
  caller does not use it again;
- the result that is **a place of a parameter** (R6: `func (l *List) Front() *Node { return l.head }`).
  At the call, the result is an alias of that place (3.2). In level 1 the
  caller can only read through it. A write through it is an error that names
  level 2.

The summary of a library model is written by hand, next to the model.

### 3.6 Walking a list and writing

`for p := l.head; p != nil; p = p.Next { p.Val++ }` changes the place of `p` in
each iteration. The model can do this as a recursive function on the owned list,
or with a zipper (the part that is done, and the rest). Both make the proofs
harder than the proofs of the loops now. Decision for level 1: keep it an error,
and count it in step 1 (section 6). If it is frequent, a later issue adds it.

### 3.7 What changes in the proofs (level 1)

- The model of memory does not change, so no existing spec or proof changes.
- New lemmas: `Slice.extract` and `Slice.splice` (size, and the element at each
  index), and `go_inst` instances for them.
- A contract can name a place as now.
- A loop invariant in a function with a part of a slice talks about the root
  (`a`), not about the alias. The translator rejects an alias in a contract
  (`//lean:invariant b[0] == 1`) in level 1, with an error that says to write
  the root.

### 3.8 Trust

The alias, liveness and overlap checks are Go code that is not verified. They
are part of the trust base, as the checks are now (`docs/trust.md`). To find
errors in them:

- golden tests for each accepted form and each rejected form;
- `run-diff` (the Go program and the Lean model give the same results) on an
  example for each form, with inputs where an error in the check would give
  different results;
- a differential test of aliasing (`internal/diff/alias_test.go`, issue
  #104): a grid of small functions, each a copy from a source to a
  destination and a write and a read through either name, where each
  function that the checks accept must give the same results in Go and in
  the model;
- the rules are syntactic and local where possible, so that a reader can check
  them.

## 4. Level 2: a heap for marked types

The translator has the first step of this level (PLAN.md 8.65, `docs/subset.md` *The heap*).

### 4.1 When

Level 1 cannot accept code that keeps two names for one node and decides at run
time which node a name points to: a doubly linked list, a tree with parent
pointers, a graph, an LRU cache with a map of nodes and a list of the same
nodes, a pointer comparison `p == q`, and a pointer that is kept after the
function ends (`&x` in a struct that is returned).

### 4.2 The model

- The programmer marks a struct type: `//lean:heap` in the doc comment of
  `type Node struct`. A `*Node` is then an address (`Ref Node`, a natural
  number, and `nil`), and `p == q` is the comparison of addresses.
- The heap has **one store for each marked type**: `Store Node := Array Node`
  (or a finite map). The state of a function that uses marked types is a
  record of these stores.
- A function that reads or writes a marked type runs in
  `HeapM := StateT Heap GoM`. `new(Node)` and `&Node{…}` add to the store.
  `p.f` reads the store, and panics for `nil`, as now.
- A slice of a marked type stays a value (`Slice (Ref Node)`). Level 2 does not
  make all slices shared. A slice that is really shared (two slices of one array
  with writes to both) stays an error; it can be a later step, with an array
  store of the same form.

Why one store for each type: a write to a `Node` cannot change a `List` or an
`Entry`. A proof gets this frame fact free, with no separation logic. A proof
must only reason about which nodes of the same type changed.

### 4.3 The boundary between the levels

- The translator puts each function that uses a marked type, directly or by a
  call, in `HeapM`. So a function in the value model never calls a function in
  `HeapM`.
- A function in `HeapM` calls a function of the value model as now: it reads the
  values, calls, and writes the in-out results back.
- A `//lean:system` function and a marked type together are an error at first.

### 4.4 What changes in the proofs (level 2)

- A spec of a `HeapM` function is a triple over the heap:
  `⦃ fun h => P h ⦄ F x ⦃ fun r h' => Q r h ⦄`. `vcgen` must handle `StateT`
  over `Except`. Step 6 checks this before more work.
- A contract reads the heap at the current state: `p.f` is the field of the node
  at `p` now, and `old(p.f)` is the field at the call.
- New contract terms: `modifies(p)` (the function writes only these nodes; the
  default is "no node"), and `reach(p, f)` (the nodes from `p` along field `f`).
  `length(p)` changes to count the nodes in the store.
- New tactics: frame lemmas (a write to address `a` does not change the node at
  `b ≠ a`), and `go_heap` extended to stores.

### 4.5 Cost

- No existing example changes: no example marks a type.
- The examples that use level 2 have longer proofs than the value model. The
  spike (step 6) measures this on a doubly linked list and an LRU cache. If the
  proofs of the spike need much work by hand, the next choice is separation
  logic for level 2 only.
- The spike (issue #89, PLAN.md 8.53, `spike/heap`): the model works as written
  here, `vcgen` needs nothing new, and the frame between stores is free. The
  list takes about 150 lines of proof, most of it automatic; the cache about
  550, nearly all by hand, for its invariant. The spike proposes to go on with
  this model (#90), not separation logic.

## 5. Cost to the existing examples

| Part | Model | Generated Lean of code accepted now | Proofs |
|---|---|---|---|
| Level 1 | No change | No change (golden tests show it) | No change |
| Level 2 | A new monad, for marked types only | No change | No change |

All 41 examples stay the same. New examples come with each step.

## 6. Plan in steps

Each step is one pull request with golden tests, `run-diff` and a new or extended
example. The sizes use the labels of the repository.

| Step | Work | Rows | Size |
|---|---|---|---|
| 1 (#84) | Measure. Split each `needs` reason by the rule of this design that accepts it (alias, borrow, move, copy that is not written, summary, list walk, level 2). Run the survey again. Change the order of steps 2 to 5 if the numbers say so. | all | s |
| 2 (#85) | Places in the translator. In-out calls with a place as the argument (field, element, part of a slice, `&x`). `Slice.extract`, `Slice.splice` and their specs. | R3, R4 | m |
| 3 (#86) | Aliases to a known place: `p := &x`, `n := l.head`, `b := a[i:j]` in a function that writes. The checks of 3.2. | R1, R2, R4 | m |
| 4 (#87) | Moves and copies that are not written (liveness). A slice into a struct as a move. | R5, R7, R8 | m |
| 5 (#88) | Summaries: kept parameters and results that are a place of a parameter. | R6, R8 | m |
| 6 (#89) | Spike of level 2, in Lean only, by hand: `HeapM`, stores for each type, `vcgen` over `StateT`, frame lemmas. Prove a doubly linked list and an LRU cache. Write the result and a go/no-go in `PLAN.md`. | — | m |
| 7 (#90) | Level 2 in the translator, if step 6 says go. | R1, R6 (rest) | l |

R9 (a function value in a struct) is a new issue (#91): a struct field of type
`A → GoM B`. It needs no heap. The struct loses `deriving Repr` and
`DecidableEq`, so the translator must not use `==` on it. Done in `PLAN.md` 8.44.

## 7. Decisions in this design

- Decided: keep the value model for all code that it accepts now, because the
  41 examples and their proofs then do not change, and proofs in the value model
  are short.
- Decided: places, moves and borrows (level 1) before a heap, because most
  rejected uses have a second name for a known place, and level 1 does not change
  the model.
- Decided: a heap only for types that the programmer marks, with one store for
  each type, because a write to one type then cannot change another, and this
  gives frame facts with no separation logic.
- Decided (Alex, 2026-12-09): a type goes into the heap only when the
  programmer marks it with `//lean:heap`, because the proofs of a type then stay
  in the value model until the programmer asks. The translator does not choose.
- Decided (Alex, 2026-12-09): the plan order of section 6. Step 1 first.
- Decided: R9 goes to a separate issue, because it is not about memory.

## 8. Open questions

- Step 1 can show that a large part of R1 is the list walk of 3.6. Then a step
  for the walk comes before level 2.
