package floatmodels

import (
	"fmt"
	"math"
	"strconv"
)

type Temp float32

type Vec struct {
	X, Y float64
	Name string
}

func Convert(i int, u uint8, f float64, g float32) (float64, float32, int, int8, uint16, float64) {
	return float64(i) + float64(u), float32(f) * g, int(f), int8(g), uint16(f), float64(g)
}

// Conversions of floats to each integer type (issue #145): exact if the value fits, else a
// value that the model does not know.
//
//lean:ensures true
func ToInts(f float64, g float32) (int32, int16, uint64, uint32, uint8, uint, int64) {
	return int32(f), int16(g), uint64(f), uint32(g), uint8(f), uint(f), int64(g)
}

func Compare(a, b float64) (bool, bool, bool, bool, bool) {
	return a < b, a <= b, a == b, a != b, a >= b
}

func Limits() (float64, float32, float64) {
	return math.MaxFloat64, 1.5, -0.25
}

func Checks(x float64) bool {
	return math.IsNaN(x) || math.IsInf(x, 0) || math.Abs(x) > 1e9 || math.Floor(x) == math.Ceil(x)
}

func Text(x float64, v Vec) string {
	s := strconv.FormatFloat(x, 'g', -1, 64)
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return fmt.Sprintf("%v %v", v.X, x)
	}
	return fmt.Sprint(f, v.Y)
}

func Zero() Vec {
	var v Vec
	v.X += 1
	v.Y = -v.X / 3
	return v
}
