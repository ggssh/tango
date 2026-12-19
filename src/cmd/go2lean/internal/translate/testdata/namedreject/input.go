package namedreject

type List[T any] []T

type P *int

type Ch chan int

type Handlers map[string]func()

type Op func(int) int

// A pointer receiver on a named type of a function.
func (o *Op) Set(f func(int) int) { *o = f }

// A named type of a function in an any.
func OpAny(o Op) any { return o }

func (l List[T]) Len() int { return len(l) }

type Shape interface{ Area() int }

type Sq struct{ S int }

func (s Sq) Area() int { return s.S }

// An interface of the package in a struct or in a named type.
type Holder struct{ S Shape }

type Shapes []Shape

type Cm int

func (c Cm) Area() int { return int(c) }

// A named type that is not a struct as an interface of the package.
func AsShape(c Cm) Shape { return c }
