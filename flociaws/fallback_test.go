package flociaws_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/testcontainers/testcontainers-go"

	floci "github.com/floci-io/testcontainers-floci-go/flociaws"
)

// On an image older than the /_floci control plane (the pre-contract pin), the module falls back
// to the cloud's legacy paths: it starts and waits ready, resets, and
// reads the TLS certificate.
func TestFallback_PreContractImage(t *testing.T) {
	integration(t)
	ctx := context.Background()
	container, err := floci.Run(ctx, preContractImage, testcontainers.WithEnv(map[string]string{"FLOCI_TLS_ENABLED": "true"}))
	testcontainers.CleanupContainer(t, container)
	if err != nil {
		t.Fatalf("starting %s: %v", preContractImage, err)
	}
	// The image predates the contract certificate path; the module reads ca.pem instead.
	if got := status(t, http.MethodGet, container.GetEndpoint()+"/_floci/tls-cert"); got != http.StatusNotFound {
		t.Logf("GET /_floci/tls-cert answered HTTP %d on %s", got, preContractImage)
	}
	if err := container.Reset(ctx); err != nil {
		t.Fatalf("reset: %v", err)
	}
	cert, err := container.GetTLSCertificate(ctx)
	if err != nil || !strings.Contains(cert, "BEGIN CERTIFICATE") {
		t.Fatalf("tls certificate = %q, %v", cert, err)
	}
}

// status sends one request and returns its HTTP status.
func status(t *testing.T, method, url string) int {
	t.Helper()
	req, err := http.NewRequestWithContext(context.Background(), method, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	resp.Body.Close()
	return resp.StatusCode
}
