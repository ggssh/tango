package unnamedmethod

// Usage calls a method of an interface type that has no name. go2lean must
// report it as unsupported, not stop.
func Usage(x any) string {
	if u, ok := x.(interface{ Usage() string }); ok {
		return u.Usage()
	}
	return ""
}
