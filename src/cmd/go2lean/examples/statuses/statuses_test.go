package statuses

import "testing"

func TestStatuses(t *testing.T) {
	if !IsHealthy("Healthy") || IsHealthy(HealthStatusDegraded) {
		t.Error("IsHealthy")
	}
	if Code("Degraded") != HealthStatusDegraded || Code("x") != HealthStatusUnknown {
		t.Error("Code")
	}
	if Blocked("succeeded", true) || !Blocked("running", true) || Blocked("running", false) || !Blocked("failed", false) {
		t.Error("Blocked")
	}
}
