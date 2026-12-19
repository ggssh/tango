package pkgvarassign

import "os"

func Clear() {
	os.Args = nil
}
