package probe

import (
	"fmt"
	"math/rand"
	"net/url"
	"strings"
	"testing"
)

// decimal is the contract function decimal(s): the value of s as a decimal
// numeral, or -1. A value too large for an int64 gives 1<<62, which is more
// than each limit in the contracts.
func decimal(s string) int64 {
	if s == "" {
		return -1
	}
	var n int64
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return -1
		}
		if n < 1<<58 {
			n = n*10 + int64(s[i]-'0')
		} else {
			n = 1 << 62
		}
	}
	return n
}

// violations gives the //lean:ensures lines of parsePort that its result
// on s does not satisfy.
func violations(s string) []string {
	r := parsePort(s)
	d := decimal(s)
	var bad []string
	if 0 <= d && d <= 65535 && int64(r) != d {
		bad = append(bad, fmt.Sprintf("result = %d, want %d", r, d))
	}
	if d > 65535 && r != 65535 {
		bad = append(bad, fmt.Sprintf("result = %d, want 65535", r))
	}
	if d < 0 && r != 0 && r != 65535 {
		bad = append(bad, fmt.Sprintf("result = %d, want 0 or 65535", r))
	}
	if s == "" && r != 0 {
		bad = append(bad, fmt.Sprintf("result = %d, want 0", r))
	}
	return bad
}

var edgeInputs = []string{"", "0", "80", "65535", "65536", "99999", "70000x", "x", "-1", "+80", " 80", "080",
	"18446744073709551616", "１"}

// TestParsePort checks the contract of parsePort with the real strconv
// package. It tests what the contract says about Go; the proof covers each
// input.
func TestParsePort(t *testing.T) {
	in := append([]string{}, edgeInputs...)
	rng := rand.New(rand.NewSource(1))
	alphabet := []string{"0", "1", "5", "6", "9", "x", "-", "+", "65535", "65536"}
	for i := 0; i < 10000; i++ {
		var b strings.Builder
		for n := rng.Intn(6); n > 0; n-- {
			b.WriteString(alphabet[rng.Intn(len(alphabet))])
		}
		in = append(in, b.String())
	}
	for _, s := range in {
		for _, v := range violations(s) {
			t.Errorf("parsePort(%q): %s", s, v)
		}
	}
	// "70000x" stops at the range error before the x: 65535, not 0.
	if got := parsePort("70000x"); got != 65535 {
		t.Errorf("parsePort(\"70000x\") = %d, want 65535", got)
	}
}

// TestThresholds checks the contracts of GetFailureThreshold and
// GetSuccessThreshold.
func TestThresholds(t *testing.T) {
	for _, v := range []int32{0, 1, -1, 3, 1<<31 - 1, -1 << 31} {
		p := Probe{FailureThreshold: v, SuccessThreshold: v}
		wantF, wantS := int(v), int(v)
		if v == 0 {
			wantF, wantS = 20, 1
		}
		if got := p.GetFailureThreshold(); got != wantF {
			t.Errorf("GetFailureThreshold() = %d for %d, want %d", got, v, wantF)
		}
		if got := p.GetSuccessThreshold(); got != wantS {
			t.Errorf("GetSuccessThreshold() = %d for %d, want %d", got, v, wantS)
		}
	}
}

// TestPortOutOfRange shows what the contract of parsePort means for Kit:
// url.Parse accepts the port "99999" (it checks only that the port is
// digits), and parsePort gives 65535 with no error, so a probe of
// "http://localhost:99999/healthz" probes port 65535. Kit does not report
// the port that is out of range.
func TestPortOutOfRange(t *testing.T) {
	u, err := url.Parse("http://localhost:99999/healthz")
	if err != nil {
		t.Fatal(err)
	}
	if got := parsePort(u.Port()); got != 65535 {
		t.Errorf("parsePort(%q) = %d, want 65535", u.Port(), got)
	}
}
