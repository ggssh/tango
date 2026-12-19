// Package probe is a copy of parsePort, Probe.GetFailureThreshold and
// Probe.GetSuccessThreshold from Kit (github.com/kitproj/kit,
// internal/types/probe.go), with //lean: contracts and no change to the
// code. The other functions are not here: UnmarshalJSON and MarshalJSON use
// encoding/json, String, Unstring and URL use net/url, and GetInitialDelay
// and GetPeriod use time.Duration, which go2lean cannot translate.
package probe

import (
	"strconv"
)

// TCPSocketAction describes an action based on opening a socket
type TCPSocketAction struct {
	// Port number of the port to probe.
	Port uint16 `json:"port"`
}

// HTTPGetAction describes an action based on HTTP Locks requests.
type HTTPGetAction struct {
	// Scheme to use for connecting to the host. Defaults to HTTP.
	Scheme string `json:"scheme,omitempty"`
	// Number of the port
	Port uint16 `json:"port,omitempty"`
	// Path to access on the HTTP server.
	Path string `json:"path,omitempty"`
}

// A probe to check if the task is alive, it will be restarted if not.
type Probe struct {
	// The action to perform.
	TCPSocket *TCPSocketAction `json:"tcpSocket,omitempty"`
	// The action to perform.
	HTTPGet *HTTPGetAction `json:"httpGet,omitempty"`
	// Number of seconds after the process has started before the probe is initiated.
	InitialDelaySeconds int32 `json:"initialDelaySeconds,omitempty"`
	// How often (in seconds) to perform the probe.
	PeriodSeconds int32 `json:"periodSeconds,omitempty"`
	// Minimum consecutive successes for the probe to be considered successful after having failed.
	SuccessThreshold int32 `json:"successThreshold,omitempty"`
	// Minimum consecutive failures for the probe to be considered failed after having succeeded.
	FailureThreshold int32 `json:"failureThreshold,omitempty"`
}

// parsePort reads the port of a probe URL. It ignores the error of
// strconv.ParseUint: a decimal number from 0 to 65535 gives its value, a
// larger decimal number gives 65535, and another string gives 0 or 65535.
//
//lean:ensures 0 <= decimal(s) && decimal(s) <= 65535 ==> int(result) == decimal(s)
//lean:ensures decimal(s) > 65535 ==> result == 65535
//lean:ensures decimal(s) < 0 ==> result == 0 || result == 65535
//lean:ensures s == "" ==> result == 0
func parsePort(s string) uint16 {
	port, _ := strconv.ParseUint(s, 10, 16)
	return uint16(port)
}

//lean:ensures p.FailureThreshold == 0 ==> result == 20
//lean:ensures p.FailureThreshold != 0 ==> result == int(p.FailureThreshold)
func (p Probe) GetFailureThreshold() int {
	if p.FailureThreshold == 0 {
		return 20 // 1m
	}
	return int(p.FailureThreshold)
}

//lean:ensures p.SuccessThreshold == 0 ==> result == 1
//lean:ensures p.SuccessThreshold != 0 ==> result == int(p.SuccessThreshold)
func (p Probe) GetSuccessThreshold() int {
	if p.SuccessThreshold == 0 {
		return 1 // 3s
	}
	return int(p.SuccessThreshold)
}
