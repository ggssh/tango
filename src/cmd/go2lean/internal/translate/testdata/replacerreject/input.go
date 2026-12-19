package replacerreject

import (
	"os"
	"strings"
)

// A package-level variable whose arguments have a call is not a definition.
var lower = strings.NewReplacer(strings.ToLower("A"), "a")

// An odd number of arguments panics when the package starts.
var odd = strings.NewReplacer("a")

func Value(s string) string {
	var r strings.Replacer
	return r.Replace(s)
}

func Write(s string) {
	r := strings.NewReplacer("a", "b")
	r.WriteString(os.Stdout, s)
}

func Use(s string) string {
	return lower.Replace(s) + odd.Replace(s)
}
