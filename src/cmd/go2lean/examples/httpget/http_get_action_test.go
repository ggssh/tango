package httpget

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
)

// violations gives the //lean:ensures lines of GetProto and GetPort that
// their results on a do not satisfy.
func violations(a HTTPGetAction) []string {
	var bad []string
	proto := a.GetProto()
	if a.Scheme == "" && proto != "http" {
		bad = append(bad, fmt.Sprintf("GetProto() = %q, want \"http\"", proto))
	}
	if a.Scheme != "" && proto != strings.ToLower(a.Scheme) {
		bad = append(bad, fmt.Sprintf("GetProto() = %q, want %q", proto, strings.ToLower(a.Scheme)))
	}
	if a.Scheme == "HTTPS" && proto != "https" {
		bad = append(bad, fmt.Sprintf("GetProto() = %q, want \"https\"", proto))
	}
	port := a.GetPort()
	if port == 0 {
		bad = append(bad, "GetPort() = 0")
	}
	if a.Port > 0 && port != a.Port {
		bad = append(bad, fmt.Sprintf("GetPort() = %d, want %d", port, a.Port))
	}
	if a.Port == 0 && strings.ToLower(a.Scheme) == "https" && port != 443 {
		bad = append(bad, fmt.Sprintf("GetPort() = %d, want 443", port))
	}
	if a.Port == 0 && strings.ToLower(a.Scheme) != "https" && port != 80 {
		bad = append(bad, fmt.Sprintf("GetPort() = %d, want 80", port))
	}
	return bad
}

// TestContracts checks the contracts of GetProto and GetPort with the real
// strings package, on schemes in upper and lower case, schemes that are not
// ASCII, and bytes that are not valid UTF-8.
func TestContracts(t *testing.T) {
	schemes := []string{"", "http", "https", "HTTP", "HTTPS", "Https", "tcp", "ftp", "é", "HTTPSé", "\xff", "ſ", "K"}
	for _, scheme := range schemes {
		for _, port := range []uint16{0, 1, 80, 443, 8080, 65535} {
			a := HTTPGetAction{Scheme: scheme, Port: port, Path: "/healthz"}
			for _, v := range violations(a) {
				t.Errorf("%+v: %s", a, v)
			}
			_ = a.GetURL()
		}
	}
	if got := (HTTPGetAction{Scheme: "HTTPS"}).GetURL(); got != "https://localhost:443" {
		t.Errorf("GetURL() = %q", got)
	}
}

// TestGetURLPathWithoutSlash shows a bug in Kit: GetURL puts the path
// directly after the port, so a path with no '/' at the start, such as
// "healthz" (from the JSON form of a probe), gives
// "http://localhost:80healthz", which is not a valid URL. The probe in Kit
// (internal/probe.go) calls http.Get(GetURL()), so this probe always fails.
// URL (which go2lean cannot translate) adds the '/', because url.URL does:
// it gives "http://localhost:0/healthz".
func TestGetURLPathWithoutSlash(t *testing.T) {
	a := HTTPGetAction{Path: "healthz"}
	got := a.GetURL()
	if got != "http://localhost:80healthz" {
		t.Fatalf("GetURL() = %q", got)
	}
	if _, err := url.Parse(got); err == nil {
		t.Errorf("url.Parse(%q) has no error; the bug is fixed, so update this test", got)
	}
	u := url.URL{Scheme: a.GetProto(), Host: fmt.Sprintf("localhost:%v", a.Port), Path: a.Path}
	if u.String() == got {
		t.Errorf("URL() and GetURL() agree: %q", got)
	}
}
