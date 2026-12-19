package buildtags

// Both is declared in all the files of the package that go build uses.
func Both() int { return Which() }
