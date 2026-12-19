package bad

import "reflect"

// TypeKind is intentionally outside the go2lean subset.
//
//lean:ensures result >= 0
func TypeKind(x any) int {
	return int(reflect.TypeOf(x).Kind())
}
