package flocioci_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/testcontainers/testcontainers-go"

	flocioci "github.com/floci-io/testcontainers-floci-go/flocioci"
)

// On an image older than the /_floci control plane (the pre-contract pin), the module falls back
// to the cloud's legacy paths: it starts and waits ready, resets, and
// reads the TLS certificate.
func TestFallback_PreContractImage(t *testing.T) {
	integration(t)
	ctx := context.Background()
	container, err := flocioci.Run(ctx, preContractImage, testcontainers.WithEnv(map[string]string{"FLOCI_OCI_TLS_ENABLED": "true"}))
	testcontainers.CleanupContainer(t, container)
	if err != nil {
		t.Fatalf("starting %s: %v", preContractImage, err)
	}
	// The image predates the contract: its health path is /_floci-oci/health.
	if got := status(t, http.MethodGet, container.GetEndpoint()+"/_floci/health"); got != http.StatusNotFound {
		t.Fatalf("GET /_floci/health answered HTTP %d on %s, want 404", got, preContractImage)
	}
	if err := container.Reset(ctx); err != nil {
		t.Fatalf("reset: %v", err)
	}
	// It has no certificate endpoint, so the module says the certificate is not available.
	if cert, err := container.GetTLSCertificate(ctx); err == nil || !strings.Contains(err.Error(), "not available") {
		t.Fatalf("tls certificate = %q, %v; want not available", cert, err)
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
