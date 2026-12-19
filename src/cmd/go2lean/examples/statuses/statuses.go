// Package statuses has string types of argo-cd and kit, for go2lean issues
// #113 and #114: contracts that convert a HealthStatusCode to a string
// (#113), and that go_verify proves because two different string literals
// are different (#114).
package statuses

// HealthStatusCode and its constants are from argo-cd v3.6.6
// (gitops-engine/pkg/health/health.go).
type HealthStatusCode string

const (
	HealthStatusUnknown     HealthStatusCode = "Unknown"
	HealthStatusProgressing HealthStatusCode = "Progressing"
	HealthStatusHealthy     HealthStatusCode = "Healthy"
	HealthStatusSuspended   HealthStatusCode = "Suspended"
	HealthStatusDegraded    HealthStatusCode = "Degraded"
	HealthStatusMissing     HealthStatusCode = "Missing"
)

// IsHealthy tells if a code is "Healthy".
//
//lean:ensures result == (string(c) == "Healthy")
//lean:ensures c == HealthStatusDegraded ==> !result
//lean:ensures c == HealthStatusCode("Missing") ==> !result
func IsHealthy(c HealthStatusCode) bool {
	return c == HealthStatusHealthy
}

// Code gives the code of a name, and "Unknown" for a name that is not a code.
//
//lean:ensures s == "Healthy" ==> result == HealthStatusHealthy
//lean:ensures s == "Degraded" ==> string(result) == "Degraded"
//lean:ensures result != HealthStatusMissing
func Code(s string) HealthStatusCode {
	switch HealthStatusCode(s) {
	case HealthStatusHealthy, HealthStatusSuspended, HealthStatusProgressing, HealthStatusDegraded:
		return HealthStatusCode(s)
	}
	return HealthStatusUnknown
}

// Blocked is from kit v1.5.0 (internal/types/phase.go): it reports whether a
// task in the given phase blocks the tasks that depend on it. A running or
// stalled task blocks only if it is a job (a service is "up" while running).
// Finished phases never block; every other phase (pending, waiting,
// starting, failed, ...) does.
//
//lean:ensures phase == "succeeded" ==> !result
//lean:ensures phase == "skipped" ==> !result
//lean:ensures (phase == "running" || phase == "stalled") ==> (result == isJob)
//lean:ensures (phase == "pending" || phase == "failed" || phase == "cancelled") ==> result
func Blocked(phase string, isJob bool) bool {
	switch phase {
	case "running", "stalled":
		return isJob
	case "succeeded", "skipped":
		return false
	default:
		return true
	}
}
