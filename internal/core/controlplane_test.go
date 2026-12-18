package core

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// The descriptors' legacy path sets as the cloud modules declare them (their own tests pin them).
var (
	awsLike = Descriptor{Name: "aws", Port: 4566, EnvPrefix: "FLOCI_", TLSCertNeedsTLS: true, LegacyPaths: ControlPaths{
		Health: "/_floci/health", Init: "/_floci/init", Reset: "/_floci/state/reset", TLSCert: "/_floci/ca.pem"}}
	azLike = Descriptor{Name: "az", Port: 4577, LegacyPaths: ControlPaths{
		Health: "/_floci/health", Reset: "/_admin/reset", TLSCert: "/_floci/tls-cert"}}
	gcpLike = Descriptor{Name: "gcp", Port: 4588, LegacyPaths: ControlPaths{
		Health: "/_floci-gcp/health", Init: "/_floci-gcp/init", Reset: "/_floci-gcp/state/reset", TLSCert: "/_floci-gcp/tls-cert"}}
	ociLike = Descriptor{Name: "oci", Port: 4599, LegacyPaths: ControlPaths{
		Health: "/_floci-oci/health", Init: "/_floci-oci/init", Reset: "/_floci-oci/state/reset"}}
)

// stub is an emulator stand-in: routes maps "METHOD /path" to a handler, anything else is 404.
// It records every request it gets.
type stub struct {
	*httptest.Server
	mu       sync.Mutex
	requests []string
}

func newStub(t *testing.T, routes map[string]http.HandlerFunc) *stub {
	t.Helper()
	if routes == nil {
		routes = map[string]http.HandlerFunc{}
	}
	for _, path := range []string{"/_floci/init", "/_floci-gcp/init", "/_floci-oci/init"} {
		key := "GET " + path
		if _, exists := routes[key]; !exists {
			routes[key] = answer(200, `{"completed":{"ready":true}}`)
		}
	}
	s := &stub{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key := r.Method + " " + r.URL.Path
		s.mu.Lock()
		s.requests = append(s.requests, key)
		s.mu.Unlock()
		if h, ok := routes[key]; ok {
			h(w, r)
			return
		}
		// Like an older gcp image's GCS handler: a 404 with a body the client must not parse.
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":{"code":404,"message":"The specified bucket does not exist."}}`))
	}))
	t.Cleanup(s.Close)
	return s
}

func (s *stub) count(key string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for _, r := range s.requests {
		if r == key {
			n++
		}
	}
	return n
}

func (s *stub) all() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.requests...)
}

func answer(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		if body != "" {
			w.Header().Set("Content-Type", "application/json")
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}
}

// sequence answers each request with the next handler, repeating the last one.
func sequence(handlers ...http.HandlerFunc) http.HandlerFunc {
	var mu sync.Mutex
	i := 0
	return func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		h := handlers[min(i, len(handlers)-1)]
		i++
		mu.Unlock()
		h(w, r)
	}
}

const pem = "-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----\n"

func waitFor(t *testing.T, cp *ControlPlane, url string, timeout time.Duration) error {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return cp.waitHealthy(ctx, http.DefaultClient, url, 5*time.Millisecond, nil)
}

func container(d Descriptor, cp *ControlPlane, url string) *Container {
	return &Container{descriptor: d, control: cp, endpoint: url, tlsEnabled: true}
}

// A pre-contract image answers 404 on /_floci/*: the container switches to its legacy paths for
// health, reset and the TLS certificate, and never asks the contract path again.
func TestControlPlane_404SwitchesToLegacyAndStays(t *testing.T) {
	for _, d := range []Descriptor{gcpLike, ociLike} {
		t.Run(d.Name, func(t *testing.T) {
			routes := map[string]http.HandlerFunc{
				"GET " + d.LegacyPaths.Health: answer(200, `{"status":"UP"}`),
				"POST " + d.LegacyPaths.Reset: answer(200, `{"status":"OK"}`),
			}
			if d.LegacyPaths.TLSCert != "" {
				routes["GET "+d.LegacyPaths.TLSCert] = answer(200, pem)
			}
			s := newStub(t, routes)
			cp := NewControlPlane(d)
			if err := waitFor(t, cp, s.URL, 5*time.Second); err != nil {
				t.Fatalf("wait: %v", err)
			}
			if !cp.Legacy() || cp.Paths() != d.LegacyPaths {
				t.Fatalf("legacy = %v, paths = %+v", cp.Legacy(), cp.Paths())
			}
			c := container(d, cp, s.URL)
			for range 2 {
				if err := c.Reset(context.Background()); err != nil {
					t.Fatalf("reset: %v", err)
				}
			}
			got, err := c.TLSCertificate(context.Background())
			if d.LegacyPaths.TLSCert == "" {
				if err == nil || !strings.Contains(err.Error(), "not available") {
					t.Fatalf("TLS certificate on a pre-contract %s image: %q, %v; want not available", d.Name, got, err)
				}
			} else if err != nil || got != pem {
				t.Fatalf("TLS certificate = %q, %v", got, err)
			}
			if n := s.count("GET /_floci/health"); n != 1 {
				t.Errorf("contract health asked %d times, want once", n)
			}
			for _, r := range s.all() {
				if r != "GET /_floci/health" && strings.Contains(r, " /_floci/") {
					t.Errorf("contract path %s called after the switch", r)
				}
			}
			if s.count("POST "+d.LegacyPaths.Reset) != 2 {
				t.Errorf("requests = %v", s.all())
			}
		})
	}
}

// A 404 from the legacy health path is a slow start, not a reason to give up or switch back.
func TestControlPlane_Legacy404KeepsWaiting(t *testing.T) {
	s := newStub(t, map[string]http.HandlerFunc{
		"GET /_floci-gcp/health": sequence(answer(404, ""), answer(404, ""), answer(200, `{"status":"UP"}`)),
	})
	cp := NewControlPlane(gcpLike)
	if err := waitFor(t, cp, s.URL, 5*time.Second); err != nil {
		t.Fatalf("wait: %v", err)
	}
	if !cp.Legacy() || s.count("GET /_floci/health") != 1 || s.count("GET /_floci-gcp/health") != 3 {
		t.Fatalf("legacy = %v, requests = %v", cp.Legacy(), s.all())
	}
}

// An image that speaks the contract gets no legacy request, on any cloud.
func TestControlPlane_ContractServerGetsNoLegacyRequest(t *testing.T) {
	for _, d := range []Descriptor{awsLike, azLike, gcpLike, ociLike} {
		t.Run(d.Name, func(t *testing.T) {
			s := newStub(t, map[string]http.HandlerFunc{
				"GET /_floci/health":       answer(200, `{"status":"UP","cloud":"`+d.Name+`"}`),
				"POST /_floci/state/reset": answer(200, `{"status":"OK"}`),
				"GET /_floci/tls-cert":     answer(200, pem),
			})
			cp := NewControlPlane(d)
			if err := waitFor(t, cp, s.URL, 5*time.Second); err != nil {
				t.Fatalf("wait: %v", err)
			}
			c := container(d, cp, s.URL)
			if err := c.Reset(context.Background()); err != nil {
				t.Fatalf("reset: %v", err)
			}
			if got, err := c.TLSCertificate(context.Background()); err != nil || got != pem {
				t.Fatalf("TLS certificate = %q, %v", got, err)
			}
			if cp.Legacy() {
				t.Error("switched to legacy on a contract image")
			}
			want := []string{"GET /_floci/health", "GET /_floci/init", "POST /_floci/state/reset", "GET /_floci/tls-cert"}
			if got := s.all(); strings.Join(got, ",") != strings.Join(want, ",") {
				t.Errorf("requests = %v, want %v", got, want)
			}
		})
	}
}

// On az, health cannot tell a pre-contract image apart (same path); a 404 on the contract reset
// falls back to /_admin/reset, whose 204 is success, and the fallback is kept.
func TestControlPlane_AzLegacyReset204(t *testing.T) {
	s := newStub(t, map[string]http.HandlerFunc{
		"GET /_floci/health":   answer(200, `{"status":"UP"}`),
		"POST /_admin/reset":   answer(204, ""),
		"GET /_floci/tls-cert": answer(200, pem),
	})
	cp := NewControlPlane(azLike)
	if err := waitFor(t, cp, s.URL, 5*time.Second); err != nil {
		t.Fatalf("wait: %v", err)
	}
	c := container(azLike, cp, s.URL)
	for range 3 {
		if err := c.Reset(context.Background()); err != nil {
			t.Fatalf("reset: %v", err)
		}
	}
	if n := s.count("POST /_floci/state/reset"); n != 1 {
		t.Errorf("contract reset asked %d times, want once", n)
	}
	if n := s.count("POST /_admin/reset"); n != 3 {
		t.Errorf("legacy reset asked %d times, want 3", n)
	}
	if got, err := c.TLSCertificate(context.Background()); err != nil || got != pem {
		t.Fatalf("TLS certificate = %q, %v", got, err)
	}
}

// An az contract image answers reset with 200 and never sees /_admin/reset.
func TestControlPlane_AzContractReset(t *testing.T) {
	s := newStub(t, map[string]http.HandlerFunc{
		"GET /_floci/health":       answer(200, `{"status":"UP","cloud":"az"}`),
		"POST /_floci/state/reset": answer(200, `{"status":"OK"}`),
		"POST /_admin/reset":       answer(204, ""),
	})
	c := container(azLike, NewControlPlane(azLike), s.URL)
	if err := c.Reset(context.Background()); err != nil {
		t.Fatalf("reset: %v", err)
	}
	if s.count("POST /_admin/reset") != 0 {
		t.Errorf("requests = %v", s.all())
	}
}

// On aws with TLS on, a 404 on /_floci/tls-cert means a pre-contract image, which serves the
// certificate as ca.pem only.
func TestControlPlane_AwsLegacyCertificate(t *testing.T) {
	s := newStub(t, map[string]http.HandlerFunc{
		"GET /_floci/health": answer(200, `{"status":"UP"}`),
		"GET /_floci/ca.pem": answer(200, pem),
	})
	c := container(awsLike, NewControlPlane(awsLike), s.URL)
	for range 2 {
		if got, err := c.TLSCertificate(context.Background()); err != nil || got != pem {
			t.Fatalf("TLS certificate = %q, %v", got, err)
		}
	}
	if s.count("GET /_floci/tls-cert") != 1 || s.count("GET /_floci/ca.pem") != 2 {
		t.Errorf("requests = %v", s.all())
	}
}

// With TLS off, neither path serves a certificate: the error says so, and nothing is kept.
func TestControlPlane_CertificateUnavailable(t *testing.T) {
	s := newStub(t, map[string]http.HandlerFunc{"GET /_floci/health": answer(200, `{"status":"UP","cloud":"aws"}`)})
	c := container(awsLike, NewControlPlane(awsLike), s.URL)
	if _, err := c.TLSCertificate(context.Background()); err == nil || !strings.Contains(err.Error(), "not available (HTTP 404)") {
		t.Fatalf("err = %v", err)
	}
}

// A 503 DOWN is an answer: the image speaks the contract, and it is not ready until it says 200.
func TestControlPlane_DownIsNotReady(t *testing.T) {
	down := answer(503, `{"status":"DOWN","cloud":"az","problems":["blob not started"]}`)
	s := newStub(t, map[string]http.HandlerFunc{
		"GET /_floci/health": sequence(down, down, answer(200, `{"status":"UP","cloud":"az"}`)),
	})
	cp := NewControlPlane(azLike)
	if err := waitFor(t, cp, s.URL, 5*time.Second); err != nil {
		t.Fatalf("wait: %v", err)
	}
	if cp.Legacy() || s.count("GET /_floci/health") != 3 {
		t.Fatalf("legacy = %v, requests = %v", cp.Legacy(), s.all())
	}

	// A 503 decides the contract even on gcp: no legacy health request follows.
	s = newStub(t, map[string]http.HandlerFunc{"GET /_floci/health": answer(503, `{"status":"DOWN"}`)})
	cp = NewControlPlane(gcpLike)
	err := waitFor(t, cp, s.URL, 200*time.Millisecond)
	if err == nil || !strings.Contains(err.Error(), "HTTP 503 (status DOWN)") {
		t.Fatalf("err = %v, want a timeout naming the DOWN answer", err)
	}
	if cp.Legacy() || s.count("GET /_floci-gcp/health") != 0 {
		t.Fatalf("legacy = %v, requests = %v", cp.Legacy(), s.all())
	}
}

// A health answer naming another cloud fails at once, with the port and both products.
func TestControlPlane_MismatchedCloud(t *testing.T) {
	for _, status := range []int{200, 503} {
		s := newStub(t, map[string]http.HandlerFunc{"GET /_floci/health": answer(status, `{"status":"UP","cloud":"az"}`)})
		start := time.Now()
		err := waitFor(t, NewControlPlane(awsLike), s.URL, 5*time.Second)
		if err == nil || err.Error() != "port 4566 answered as floci-az, expected floci (aws)" {
			t.Fatalf("HTTP %d: err = %v", status, err)
		}
		if time.Since(start) > 2*time.Second {
			t.Errorf("HTTP %d: the mismatch must fail fast", status)
		}
	}
	s := newStub(t, map[string]http.HandlerFunc{"GET /_floci/health": answer(200, `{"status":"UP","cloud":"aws"}`)})
	err := container(gcpLike, NewControlPlane(gcpLike), s.URL).Reset(context.Background())
	if err == nil || err.Error() != "port 4588 answered as floci, expected floci-gcp (gcp)" {
		t.Fatalf("reset err = %v", err)
	}
}

// 401 (oci signature enforcement) decides the contract too.
func TestControlPlane_UnauthorizedMeansContract(t *testing.T) {
	s := newStub(t, map[string]http.HandlerFunc{"GET /_floci/health": answer(401, "")})
	cp := NewControlPlane(ociLike)
	_ = waitFor(t, cp, s.URL, 50*time.Millisecond)
	if cp.Legacy() || s.count("GET /_floci-oci/health") != 0 {
		t.Fatalf("legacy = %v, requests = %v", cp.Legacy(), s.all())
	}
}

// A connection error while the container starts decides nothing: the wait keeps polling the
// contract path.
func TestControlPlane_ConnectionErrorDecidesNothing(t *testing.T) {
	s := newStub(t, nil)
	url := s.URL
	s.Close()
	cp := NewControlPlane(gcpLike)
	ready, _, err := cp.probe(context.Background(), http.DefaultClient, url)
	if ready || err != nil || cp.Legacy() || cp.Paths() != ContractPaths {
		t.Fatalf("ready = %v, err = %v, paths = %+v", ready, err, cp.Paths())
	}
}

// When the caller replaced the module's wait, the first control call detects the image itself.
func TestControlPlane_DetectsWithoutTheWait(t *testing.T) {
	s := newStub(t, map[string]http.HandlerFunc{
		"GET /_floci-gcp/health":       answer(200, `{"status":"UP"}`),
		"POST /_floci-gcp/state/reset": answer(200, `{"status":"OK"}`),
	})
	c := container(gcpLike, NewControlPlane(gcpLike), s.URL)
	for range 2 {
		if err := c.Reset(context.Background()); err != nil {
			t.Fatalf("reset: %v", err)
		}
	}
	if s.count("GET /_floci/health") != 1 || s.count("POST /_floci-gcp/state/reset") != 2 || s.count("POST /_floci/state/reset") != 0 {
		t.Fatalf("requests = %v", s.all())
	}
}

// Reset accepts any 2xx and reports anything else.
func TestControlPlane_ResetStatus(t *testing.T) {
	for status, ok := range map[int]bool{200: true, 202: true, 204: true, 500: false, 409: false} {
		s := newStub(t, map[string]http.HandlerFunc{
			"GET /_floci/health":       answer(200, `{"status":"UP","cloud":"oci"}`),
			"POST /_floci/state/reset": answer(status, ""),
		})
		err := container(ociLike, nil, s.URL).Reset(context.Background())
		if (err == nil) != ok {
			t.Errorf("HTTP %d: err = %v", status, err)
		}
	}
}

// On aws, TLS on or off is read from the container's final environment. With it off, the contract
// certificate path is still asked (TLS may be on through another setting), but its 404 does not
// fall back to ca.pem: the error says TLS is not enabled.
func TestControlPlane_AwsCertificateWithoutTLS(t *testing.T) {
	s := newStub(t, map[string]http.HandlerFunc{
		"GET /_floci/health":   answer(200, `{"status":"UP","cloud":"aws"}`),
		"GET /_floci/tls-cert": answer(200, pem),
	})
	c := container(awsLike, NewControlPlane(awsLike), s.URL)
	c.tlsEnabled = false
	if got, err := c.TLSCertificate(context.Background()); err != nil || got != pem {
		t.Fatalf("TLS certificate = %q, %v", got, err)
	}

	s = newStub(t, map[string]http.HandlerFunc{
		"GET /_floci/health": answer(200, `{"status":"UP"}`),
		"GET /_floci/ca.pem": answer(200, pem),
	})
	c = container(awsLike, NewControlPlane(awsLike), s.URL)
	c.tlsEnabled = false
	if got, err := c.TLSCertificate(context.Background()); err == nil || !strings.Contains(err.Error(), "TLS is not enabled") {
		t.Fatalf("TLS certificate = %q, %v; want TLS is not enabled", got, err)
	}
	if s.count("GET /_floci/ca.pem") != 0 {
		t.Fatalf("requests = %v, want no ca.pem request", s.all())
	}
}

// A cloud mismatch found by the first control call is kept: a retry rejects it again, on clouds
// whose health detects the image and on those whose health cannot.
func TestControlPlane_MismatchIsKept(t *testing.T) {
	for _, d := range []Descriptor{gcpLike, awsLike} {
		s := newStub(t, map[string]http.HandlerFunc{
			"GET /_floci/health":       answer(200, `{"status":"UP","cloud":"oci"}`),
			"POST /_floci/state/reset": answer(200, `{"status":"OK"}`),
		})
		c := container(d, NewControlPlane(d), s.URL)
		for i := range 2 {
			if err := c.Reset(context.Background()); err == nil || !strings.Contains(err.Error(), "answered as floci-oci") {
				t.Fatalf("%s call %d: err = %v", d.Name, i, err)
			}
		}
		if s.count("POST /_floci/state/reset") != 0 {
			t.Fatalf("%s: the wrong emulator was reset: %v", d.Name, s.all())
		}
	}
}

// Concurrent first calls on an old az image all reach the legacy reset, whichever saves it first.
func TestControlPlane_ConcurrentFallback(t *testing.T) {
	for range 20 {
		s := newStub(t, map[string]http.HandlerFunc{
			"GET /_floci/health": answer(200, `{"status":"UP"}`),
			"POST /_admin/reset": answer(204, ""),
		})
		c := container(azLike, NewControlPlane(azLike), s.URL)
		var wg sync.WaitGroup
		errs := make(chan error, 8)
		for range 8 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				errs <- c.Reset(context.Background())
			}()
		}
		wg.Wait()
		close(errs)
		for err := range errs {
			if err != nil {
				t.Fatalf("reset: %v", err)
			}
		}
	}
}

// A legacy request that fails after a contract 404 reports its own error, not the 404.
func TestControlPlane_FailedFallbackReportsItsError(t *testing.T) {
	s := newStub(t, map[string]http.HandlerFunc{
		"GET /_floci/health": answer(200, `{"status":"UP"}`),
		"POST /_admin/reset": func(w http.ResponseWriter, _ *http.Request) {
			// Drop the connection without an answer.
			conn, _, _ := w.(http.Hijacker).Hijack()
			_ = conn.Close()
		},
	})
	err := container(azLike, NewControlPlane(azLike), s.URL).Reset(context.Background())
	if err == nil || !strings.Contains(err.Error(), "/_admin/reset failed") {
		t.Fatalf("err = %v", err)
	}
}

// A 200 health answer whose body breaks off is no answer: the container is not ready on it.
func TestControlPlane_TruncatedHealthIsNotReady(t *testing.T) {
	s := newStub(t, map[string]http.HandlerFunc{
		"GET /_floci/health": func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Length", "100")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"status":"UP","cl`))
		},
	})
	ready, last, err := NewControlPlane(awsLike).probe(context.Background(), http.DefaultClient, s.URL)
	if ready || err != nil || !strings.Contains(last, "GET /_floci/health:") {
		t.Fatalf("ready = %v, last = %q, err = %v", ready, last, err)
	}
}

// An old gcp image with GCS disabled answers /_floci/health with a 503 Google error body. That is
// no Floci DOWN, so it settles nothing: the legacy health path answers, and the container becomes
// ready on the legacy paths.
func TestControlPlane_NonFloci503ChecksLegacyHealth(t *testing.T) {
	s := newStub(t, map[string]http.HandlerFunc{
		"GET /_floci/health":           answer(503, `{"error":{"code":503,"message":"Service storage is not enabled"}}`),
		"GET /_floci-gcp/health":       answer(200, `{"status":"UP"}`),
		"POST /_floci-gcp/state/reset": answer(200, `{"status":"OK"}`),
	})
	cp := NewControlPlane(gcpLike)
	if err := waitFor(t, cp, s.URL, 5*time.Second); err != nil {
		t.Fatalf("wait: %v", err)
	}
	if !cp.Legacy() {
		t.Fatalf("not on the legacy paths; requests = %v", s.all())
	}
	if err := container(gcpLike, cp, s.URL).Reset(context.Background()); err != nil {
		t.Fatalf("reset: %v", err)
	}
	if s.count("GET /_floci/health") != 1 || s.count("POST /_floci/state/reset") != 0 {
		t.Fatalf("requests = %v", s.all())
	}
}

// On aws and az the legacy health path is the contract one, so a non-Floci 503 just keeps the
// wait going, deciding nothing.
func TestControlPlane_NonFloci503OnAzKeepsWaiting(t *testing.T) {
	s := newStub(t, map[string]http.HandlerFunc{
		"GET /_floci/health": sequence(answer(503, "Service Unavailable"), answer(200, `{"status":"UP","cloud":"az"}`)),
	})
	cp := NewControlPlane(azLike)
	if err := waitFor(t, cp, s.URL, 5*time.Second); err != nil {
		t.Fatalf("wait: %v", err)
	}
	if cp.Legacy() || s.count("GET /_floci/health") != 2 {
		t.Fatalf("legacy = %v, requests = %v", cp.Legacy(), s.all())
	}
}

// A non-Floci 503 whose legacy health path also 404s keeps the wait on the contract path.
func TestControlPlane_NonFloci503WithoutLegacyKeepsContract(t *testing.T) {
	s := newStub(t, map[string]http.HandlerFunc{
		"GET /_floci/health": sequence(answer(503, "<html>busy</html>"), answer(200, `{"status":"UP","cloud":"oci"}`)),
	})
	cp := NewControlPlane(ociLike)
	if err := waitFor(t, cp, s.URL, 5*time.Second); err != nil {
		t.Fatalf("wait: %v", err)
	}
	if cp.Legacy() || s.count("GET /_floci-oci/health") != 1 {
		t.Fatalf("legacy = %v, requests = %v", cp.Legacy(), s.all())
	}
}
