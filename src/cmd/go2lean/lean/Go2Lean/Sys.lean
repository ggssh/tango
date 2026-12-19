/-
Models of the output, process and synchronisation functions: `fmt.Print*`,
`fmt.Fprint*`, `log.*`, `io.Writer.Write`, `io.Copy`, `os.Exit`,
`os.Getenv`, `flag`, `time.Now`, and the methods of `sync.Mutex` and
`sync.RWMutex`.

| Go | Model |
|---|---|
| `fmt.Print(args...)`, `fmt.Println(args...)` | `Std.fmtPrint`, `Std.fmtPrintln` |
| `fmt.Printf(format, args...)` | `Std.fmtPrintf` |
| `fmt.Fprint(w, args...)`, `fmt.Fprintln(w, args...)` | `Std.fmtFprint`, `Std.fmtFprintln` |
| `fmt.Fprintf(w, format, args...)` | `Std.fmtFprintf` |
| `log.Print`, `log.Printf`, `log.Println` | `Std.logPrint`, `Std.logPrintf`, `Std.logPrintln` |
| `log.Fatal`, `log.Fatalf`, `log.Fatalln` | `Std.logFatal`, `Std.logFatalf`, `Std.logFatalln` |
| `os.Exit(code)` | `Std.osExit` |
| `os.Getenv(key)` | `Std.osGetenv` |
| `w.Write(p)` for an `io.Writer` or `*os.File` | `Std.writerWrite` |
| `io.Copy(w, r)` | `Std.ioCopy` |
| `flag.Parse()` | `Std.flagParse` |
| `flag.String`, `flag.Int`, `flag.Bool` | `Std.flagString`, `Std.flagInt`, `Std.flagBool` |
| `time.Now()` | `Std.timeNow` |
| `m.Lock()`, `m.Unlock()` on a `sync.Mutex` | `Std.mutexLock`, `Std.mutexUnlock` |
| `m.Lock()`, `m.Unlock()`, `m.RLock()`, `m.RUnlock()` on a `sync.RWMutex` | `Std.rwLock`, `Std.rwUnlock`, `Std.rwRLock`, `Std.rwRUnlock` |

Output is an effect that a proof does not depend on: a model of a function that
writes does nothing. So a
proof is about what the function returns and not about what it writes. For the
same reason the results of a function that writes (the count and the error of
`fmt.Fprintf`) are not available: the translator permits the call as a
statement only.

`os.Exit` and `log.Fatal` end the program (`GoError.exit`). A contract permits
them with `//lean:may_panic`, as it permits a panic. No deferred call runs.

`os.Getenv`, `flag` values and `time.Now` are inputs that the model does not
know. Each is an opaque value (`opaque` with no definition that a proof can
open). The model gives the same value for the same key (or flag name), which is
true if the program does not change its environment (`Os.lean` has `os.Setenv`,
and the translator rejects a read after it in the same function). `time.Now()` is `nowTime`, a `Time`
that the model does not know (`Time.lean` has the methods of `Time`). It is an
input: `Std.timeNow` runs in `GoIO` (`Monad.lean`), and its value is `nowTime`
of a new tick, so two calls give two values that a proof cannot equate, as in
Go (issue #138).

A `Mutex` has no state. In code that is not a `//lean:system` function, there is
one goroutine, and a call of `Lock` or `Unlock` does nothing. But a `Lock` or an
`RLock` of a mutex in a struct that another goroutine can reach gives the struct a
value of a new tick of the world (`Std.lockShared` and `Std.lockSharedPtr` in
`Sync.lean`, issue #147): another goroutine can take the mutex between an
`Unlock` and the `Lock` and change the struct. The translator
rejects a second `Lock` of a locked mutex (a deadlock in Go) or an `Unlock` of
an unlocked one (a fatal error in Go) when one function does both
(`internal/translate/mutexuse.go`); through two functions the model does not
find them, and `//lean:system` does.
-/
import Go2Lean.Strings

open Std.WP

namespace Go2Lean

/-- An argument of a function that writes, of a type that `fmtArg` has no case for. The
translator still evaluates it, because it can panic. -/
def fmtOpaque {α : Type} (_ : α) : FmtArg := .val "?" ""

/-- A sink that the program writes to: `os.Stdout`, `os.Stderr`, or an `io.Writer` parameter.
The model does not know what is written. -/
structure Writer where
  deriving DecidableEq, Repr, Inhabited

/-- A source that the program reads from: `os.Stdin`, or an `io.Reader` parameter. -/
structure Reader where
  deriving DecidableEq, Repr, Inhabited

/-- An `*os.File` that is not nil: `os.Stdin`, `os.Stdout` or `os.Stderr`, or a file that
`os.Open`, `os.Create` or `os.OpenFile` gave (`Os.lean`). -/
inductive File where
  | stdin
  | stdout
  | stderr
  | opened (name : GoString)
  deriving DecidableEq, Repr, Inhabited

/-- An `*os.File` as an `io.Writer`. -/
def File.writer (_ : File) : Writer := {}

/-- An `*os.File` as an `io.Reader`. -/
def File.reader (_ : File) : Reader := {}

/-- The zero `time.Time` (January 1, year 1, 00:00:00 UTC), in nanoseconds since the Unix epoch. -/
def zeroTimeNs : Int := -62135596800 * 1000000000

/-- A `time.Time`: an instant, in nanoseconds since the Unix epoch (`Time.lean`
has the operations). The value of `time.Now()` is not known: the spec of
`Std.timeNow` says nothing of it, so a proof cannot tell two calls apart, nor
relate them. -/
structure Time where
  ns : Int := zeroTimeNs
  deriving DecidableEq, Repr, Inhabited

/-- A `sync.Mutex`. It has no state (see above). -/
structure Mutex where
  deriving DecidableEq, Repr, Inhabited

/-- A `sync.RWMutex`. It has no state (see above). -/
structure RWMutex where
  deriving DecidableEq, Repr, Inhabited

instance : GoShow Mutex := ⟨fun _ => "{}"⟩
instance : GoShow RWMutex := ⟨fun _ => "{}"⟩

/-- An opaque input. The model does not know it. -/
opaque envText : GoString → GoString := fun _ => placeholder "envText" fun _ => default

/-- The value of the flag `name` after `flag.Parse()`. The model does not know it. -/
opaque flagText : GoString → GoString := fun _ => placeholder "flagText" fun _ => default

/-- The value of the integer flag `name`. The model does not know it. -/
opaque flagNumber : GoString → Int64 := fun _ => placeholder "flagNumber" fun _ => 0

/-- The value of the boolean flag `name`. The model does not know it. -/
opaque flagSwitch : GoString → Bool := fun _ => placeholder "flagSwitch" fun _ => false

/-- The value of `time.Now()` at the tick of the call (`World`). The model does not know it. -/
opaque nowTime : Nat → Time := fun _ => placeholder "nowTime" fun _ => {}

namespace Std

/-- Go `os.Exit(code)`. It does not return. -/
def osExit (code : Int64) : GoM Unit := throw (.exit code.toInt)

@[spec] theorem osExit_spec (code : Int64) :
    ⦃ True ⦄ osExit code ⦃ fun _ => False; fun e => e = .exit code.toInt ⦄ := by
  vcgen [osExit]

/-- Go `fmt.Print(args...)`: writes to the standard output. -/
def fmtPrint (_args : List FmtArg) : GoM Unit := pure ()

@[spec] theorem fmtPrint_spec (args : List FmtArg) : ⦃ True ⦄ fmtPrint args ⦃ fun _ => True ⦄ := by
  vcgen [fmtPrint]

/-- Go `fmt.Println(args...)`. -/
def fmtPrintln (_args : List FmtArg) : GoM Unit := pure ()

@[spec] theorem fmtPrintln_spec (args : List FmtArg) : ⦃ True ⦄ fmtPrintln args ⦃ fun _ => True ⦄ := by
  vcgen [fmtPrintln]

/-- Go `fmt.Printf(format, args...)`. -/
def fmtPrintf (_format : GoString) (_args : List FmtArg) : GoM Unit := pure ()

@[spec] theorem fmtPrintf_spec (format : GoString) (args : List FmtArg) :
    ⦃ True ⦄ fmtPrintf format args ⦃ fun _ => True ⦄ := by
  vcgen [fmtPrintf]

/-- Go `fmt.Fprint(w, args...)`. -/
def fmtFprint (_w : Writer) (_args : List FmtArg) : GoM Unit := pure ()

@[spec] theorem fmtFprint_spec (w : Writer) (args : List FmtArg) :
    ⦃ True ⦄ fmtFprint w args ⦃ fun _ => True ⦄ := by
  vcgen [fmtFprint]

/-- Go `fmt.Fprintln(w, args...)`. -/
def fmtFprintln (_w : Writer) (_args : List FmtArg) : GoM Unit := pure ()

@[spec] theorem fmtFprintln_spec (w : Writer) (args : List FmtArg) :
    ⦃ True ⦄ fmtFprintln w args ⦃ fun _ => True ⦄ := by
  vcgen [fmtFprintln]

/-- Go `fmt.Fprintf(w, format, args...)`. -/
def fmtFprintf (_w : Writer) (_format : GoString) (_args : List FmtArg) : GoM Unit := pure ()

@[spec] theorem fmtFprintf_spec (w : Writer) (format : GoString) (args : List FmtArg) :
    ⦃ True ⦄ fmtFprintf w format args ⦃ fun _ => True ⦄ := by
  vcgen [fmtFprintf]

/-- Go `log.Print(args...)`: writes to the standard error. -/
def logPrint (_args : List FmtArg) : GoM Unit := pure ()

@[spec] theorem logPrint_spec (args : List FmtArg) : ⦃ True ⦄ logPrint args ⦃ fun _ => True ⦄ := by
  vcgen [logPrint]

/-- Go `log.Println(args...)`. -/
def logPrintln (_args : List FmtArg) : GoM Unit := pure ()

@[spec] theorem logPrintln_spec (args : List FmtArg) : ⦃ True ⦄ logPrintln args ⦃ fun _ => True ⦄ := by
  vcgen [logPrintln]

/-- Go `log.Printf(format, args...)`. -/
def logPrintf (_format : GoString) (_args : List FmtArg) : GoM Unit := pure ()

@[spec] theorem logPrintf_spec (format : GoString) (args : List FmtArg) :
    ⦃ True ⦄ logPrintf format args ⦃ fun _ => True ⦄ := by
  vcgen [logPrintf]

/-- Go `log.Fatal(args...)`: writes, then `os.Exit(1)`. -/
def logFatal (_args : List FmtArg) : GoM Unit := osExit 1

@[spec] theorem logFatal_spec (args : List FmtArg) :
    ⦃ True ⦄ logFatal args ⦃ fun _ => False; fun e => e = .exit 1 ⦄ := by
  vcgen [logFatal, osExit]
  all_goals first | rfl | decide

/-- Go `log.Fatalln(args...)`. -/
def logFatalln (_args : List FmtArg) : GoM Unit := osExit 1

@[spec] theorem logFatalln_spec (args : List FmtArg) :
    ⦃ True ⦄ logFatalln args ⦃ fun _ => False; fun e => e = .exit 1 ⦄ := by
  vcgen [logFatalln, osExit]
  all_goals first | rfl | decide

/-- Go `log.Fatalf(format, args...)`. -/
def logFatalf (_format : GoString) (_args : List FmtArg) : GoM Unit := osExit 1

@[spec] theorem logFatalf_spec (format : GoString) (args : List FmtArg) :
    ⦃ True ⦄ logFatalf format args ⦃ fun _ => False; fun e => e = .exit 1 ⦄ := by
  vcgen [logFatalf, osExit]
  all_goals first | rfl | decide

/-- Go `os.Getenv(key)`. The model does not know the value. -/
def osGetenv (key : GoString) : GoM GoString := pure (envText key)

@[spec] theorem osGetenv_spec (key : GoString) :
    ⦃ True ⦄ osGetenv key ⦃ fun r => r = envText key ⦄ := by
  vcgen [osGetenv]

/-- Go `w.Write(p)`. The count and the error are not available. -/
def writerWrite (_w : Writer) (_p : Slice UInt8) : GoM Unit := pure ()

@[spec] theorem writerWrite_spec (w : Writer) (p : Slice UInt8) :
    ⦃ True ⦄ writerWrite w p ⦃ fun _ => True ⦄ := by
  vcgen [writerWrite]

/-- Go `io.Copy(w, r)`. The count and the error are not available. -/
def ioCopy (_w : Writer) (_r : Reader) : GoM Unit := pure ()

@[spec] theorem ioCopy_spec (w : Writer) (r : Reader) :
    ⦃ True ⦄ ioCopy w r ⦃ fun _ => True ⦄ := by
  vcgen [ioCopy]

/-- Go `flag.Parse()`. -/
def flagParse : GoM Unit := pure ()

@[spec] theorem flagParse_spec : ⦃ True ⦄ flagParse ⦃ fun _ => True ⦄ := by
  vcgen [flagParse]

/-- Go `flag.String(name, value, usage)`: a pointer to the value of the flag. -/
def flagString (name : GoString) (_value _usage : GoString) : GoM (Option GoString) :=
  pure (some (flagText name))

@[spec] theorem flagString_spec (name value usage : GoString) :
    ⦃ True ⦄ flagString name value usage ⦃ fun r => r = some (flagText name) ⦄ := by
  vcgen [flagString]

/-- Go `flag.Int(name, value, usage)`. -/
def flagInt (name : GoString) (_value : Int64) (_usage : GoString) : GoM (Option Int64) :=
  pure (some (flagNumber name))

@[spec] theorem flagInt_spec (name : GoString) (value : Int64) (usage : GoString) :
    ⦃ True ⦄ flagInt name value usage ⦃ fun r => r = some (flagNumber name) ⦄ := by
  vcgen [flagInt]

/-- Go `flag.Bool(name, value, usage)`. -/
def flagBool (name : GoString) (_value : Bool) (_usage : GoString) : GoM (Option Bool) :=
  pure (some (flagSwitch name))

@[spec] theorem flagBool_spec (name : GoString) (value : Bool) (usage : GoString) :
    ⦃ True ⦄ flagBool name value usage ⦃ fun r => r = some (flagSwitch name) ⦄ := by
  vcgen [flagBool]

/-- Go `time.Now()`. The value is `opaque`, so a proof cannot learn it (a definition that a
proof could open, such as the zero time, would let it prove `time.Now().Year() == 1`), and it
is a value of a new tick, so a proof cannot equate two calls (issue #138). -/
def timeNow : GoIO Time := do return nowTime (← World.fresh)

@[spec] theorem timeNow_spec : ⦃ fun _ => True ⦄ timeNow ⦃ fun _ _ => True ⦄ := by
  vcgen [timeNow, World.fresh]

/-- Go `m.Lock()` on a `sync.Mutex`. -/
def mutexLock (_m : Mutex) : GoM Unit := pure ()

@[spec] theorem mutexLock_spec (m : Mutex) : ⦃ True ⦄ mutexLock m ⦃ fun _ => True ⦄ := by
  vcgen [mutexLock]

/-- Go `m.Unlock()` on a `sync.Mutex`. -/
def mutexUnlock (_m : Mutex) : GoM Unit := pure ()

@[spec] theorem mutexUnlock_spec (m : Mutex) : ⦃ True ⦄ mutexUnlock m ⦃ fun _ => True ⦄ := by
  vcgen [mutexUnlock]

/-- Go `m.Lock()` on a `sync.RWMutex`. -/
def rwLock (_m : RWMutex) : GoM Unit := pure ()

@[spec] theorem rwLock_spec (m : RWMutex) : ⦃ True ⦄ rwLock m ⦃ fun _ => True ⦄ := by
  vcgen [rwLock]

/-- Go `m.Unlock()` on a `sync.RWMutex`. -/
def rwUnlock (_m : RWMutex) : GoM Unit := pure ()

@[spec] theorem rwUnlock_spec (m : RWMutex) : ⦃ True ⦄ rwUnlock m ⦃ fun _ => True ⦄ := by
  vcgen [rwUnlock]

/-- Go `m.RLock()` on a `sync.RWMutex`. -/
def rwRLock (_m : RWMutex) : GoM Unit := pure ()

@[spec] theorem rwRLock_spec (m : RWMutex) : ⦃ True ⦄ rwRLock m ⦃ fun _ => True ⦄ := by
  vcgen [rwRLock]

/-- Go `m.RUnlock()` on a `sync.RWMutex`. -/
def rwRUnlock (_m : RWMutex) : GoM Unit := pure ()

@[spec] theorem rwRUnlock_spec (m : RWMutex) : ⦃ True ⦄ rwRUnlock m ⦃ fun _ => True ⦄ := by
  vcgen [rwRUnlock]

end Std

end Go2Lean
