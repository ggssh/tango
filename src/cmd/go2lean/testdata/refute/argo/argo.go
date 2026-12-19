// Package argo has a copy of ParseStringToDuration from argo-workflows
// v3.7.18 (pkg/apis/workflow/v1alpha1/utils.go), unchanged. A number with
// no unit is seconds, and time.Duration(val) * time.Second wraps for
// val > 9223372036.
package argo

import (
	"fmt"
	"strconv"
	"time"
)

// ParseStringToDuration parses a duration. A maintainer expects a decimal
// numeral n to give n seconds.
//
//lean:requires len(durationString) < 1000000
//lean:requires 0 <= decimal(durationString)
//lean:ensures result1 == nil ==> int(result0) == decimal(durationString) * 1000000000
func ParseStringToDuration(durationString string) (time.Duration, error) {
	var duration time.Duration
	// If no units are attached, treat as seconds
	if val, err := strconv.Atoi(durationString); err == nil {
		duration = time.Duration(val) * time.Second
	} else if parsed, err := time.ParseDuration(durationString); err == nil {
		duration = parsed
	} else {
		return 0, fmt.Errorf("unable to parse %s as a duration: %w", durationString, err)
	}
	return duration, nil
}
