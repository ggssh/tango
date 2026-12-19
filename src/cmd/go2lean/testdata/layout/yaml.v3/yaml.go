// Package yaml is in a directory with a dot, as gopkg.in/yaml.v3 is, and
// calls a package in go-toml.
package yaml

import "example.com/layout/go-toml/x"

// Percent limits p to the range 0 to 100.
//
//lean:ensures 0 <= result && result <= 100
func Percent(p int) int {
	return x.Clamp(p, 0, 100)
}
