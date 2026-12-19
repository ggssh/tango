// Package floatconv converts floats to each integer type, for the
// differential test of issue #145. A value that fits is exact in the model;
// for a value out of range, or NaN, Go gives a value that depends on the
// machine, and the compiled stand-in of the model gives what amd64 gives.
package floatconv

// From64ToInt is int(f).
//
//lean:ensures true
func From64ToInt(f float64) int { return int(f) }

// From32ToInt is int(f).
//
//lean:ensures true
func From32ToInt(f float32) int { return int(f) }

// From64ToInt64 is int64(f).
//
//lean:ensures true
func From64ToInt64(f float64) int64 { return int64(f) }

// From32ToInt64 is int64(f).
//
//lean:ensures true
func From32ToInt64(f float32) int64 { return int64(f) }

// From64ToInt32 is int32(f).
//
//lean:ensures true
func From64ToInt32(f float64) int32 { return int32(f) }

// From32ToInt32 is int32(f).
//
//lean:ensures true
func From32ToInt32(f float32) int32 { return int32(f) }

// From64ToInt16 is int16(f).
//
//lean:ensures true
func From64ToInt16(f float64) int16 { return int16(f) }

// From32ToInt16 is int16(f).
//
//lean:ensures true
func From32ToInt16(f float32) int16 { return int16(f) }

// From64ToInt8 is int8(f).
//
//lean:ensures true
func From64ToInt8(f float64) int8 { return int8(f) }

// From32ToInt8 is int8(f).
//
//lean:ensures true
func From32ToInt8(f float32) int8 { return int8(f) }

// From64ToUint is uint(f).
//
//lean:ensures true
func From64ToUint(f float64) uint { return uint(f) }

// From32ToUint is uint(f).
//
//lean:ensures true
func From32ToUint(f float32) uint { return uint(f) }

// From64ToUint64 is uint64(f).
//
//lean:ensures true
func From64ToUint64(f float64) uint64 { return uint64(f) }

// From32ToUint64 is uint64(f).
//
//lean:ensures true
func From32ToUint64(f float32) uint64 { return uint64(f) }

// From64ToUint32 is uint32(f).
//
//lean:ensures true
func From64ToUint32(f float64) uint32 { return uint32(f) }

// From32ToUint32 is uint32(f).
//
//lean:ensures true
func From32ToUint32(f float32) uint32 { return uint32(f) }

// From64ToUint16 is uint16(f).
//
//lean:ensures true
func From64ToUint16(f float64) uint16 { return uint16(f) }

// From32ToUint16 is uint16(f).
//
//lean:ensures true
func From32ToUint16(f float32) uint16 { return uint16(f) }

// From64ToUint8 is uint8(f).
//
//lean:ensures true
func From64ToUint8(f float64) uint8 { return uint8(f) }

// From32ToUint8 is uint8(f).
//
//lean:ensures true
func From32ToUint8(f float32) uint8 { return uint8(f) }

// All converts f to each type, as the issue found it in Kit: int32(d.Seconds()).
//
//lean:ensures true
func All(f float64) (int8, int16, int32, int64, uint8, uint16, uint32, uint64) {
	return int8(f), int16(f), int32(f), int64(f), uint8(f), uint16(f), uint32(f), uint64(f)
}
