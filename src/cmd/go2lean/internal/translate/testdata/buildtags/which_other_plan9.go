package buildtags

// The file name has the GOOS plan9, so go build skips it elsewhere.
func Which() int { return 3 }
