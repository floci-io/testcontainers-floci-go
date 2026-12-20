package flociaws_test

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	floci "github.com/floci-io/testcontainers-floci-go/flociaws"
	"github.com/testcontainers/testcontainers-go"
)

// With TLS on, the emulator answers plain HTTP a moment before its HTTPS listener is up. Run waits
// for both, so the very first HTTPS request works: one attempt, no retry. The module then hands
// out the certificate to trust.
func TestRun_TLSReadyOnStart(t *testing.T) {
	integration(t)
	container, err := floci.Run(context.Background(), testImage,
		testcontainers.WithEnv(map[string]string{"FLOCI_TLS_ENABLED": "true"}))
	testcontainers.CleanupContainer(t, container)
	if err != nil {
		t.Fatalf("starting container: %v", err)
	}

	client := &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
	defer client.CloseIdleConnections()
	resp, err := client.Get("https://" + strings.TrimPrefix(container.GetEndpoint(), "http://") + "/_floci/health")
	if err != nil {
		t.Fatalf("first HTTPS request after Run: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("health over HTTPS returned HTTP %d", resp.StatusCode)
	}
	cert, err := container.GetTLSCertificate(context.Background())
	if err != nil || !strings.Contains(cert, "BEGIN CERTIFICATE") {
		t.Fatalf("tls certificate = %q, %v", cert, err)
	}
}

// Generic WithEnv is applied after typed defaults, including MQTT port selection.
func TestRun_IotMQTTFinalEnvironmentPorts(t *testing.T) {
	integration(t)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	c, err := floci.Run(ctx, testImage, testcontainers.WithEnv(map[string]string{"FLOCI_TLS_ENABLED": "true", "FLOCI_SERVICES_IOT_MQTT_AUTO_START": "true", "FLOCI_SERVICES_IOT_MQTT_PORT": "28183", "FLOCI_SERVICES_IOT_MQTT_TLS_PORT": "28883"}))
	testcontainers.CleanupContainer(t, c)
	if err != nil {
		t.Fatal(err)
	}
	host, err := c.Host(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, port := range []int{28183, 28883} {
		mapped, err := c.GetMappedPort(ctx, port)
		if err != nil {
			t.Fatal(err)
		}
		endpoint := net.JoinHostPort(host, fmt.Sprint(mapped))
		var last error
		for deadline := time.Now().Add(15 * time.Second); time.Now().Before(deadline); {
			var conn net.Conn
			if port == 28883 {
				conn, last = tls.DialWithDialer(&net.Dialer{Timeout: time.Second}, "tcp", endpoint, &tls.Config{InsecureSkipVerify: true})
			} else {
				conn, last = net.DialTimeout("tcp", endpoint, time.Second)
			}
			if last == nil {
				conn.Close()
				break
			}
			time.Sleep(100 * time.Millisecond)
		}
		if last != nil {
			t.Fatalf("MQTT listener %d unreachable: %v", port, last)
		}
	}
}
