package core

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestReadinessWaitsForHooks(t *testing.T) {
	for _, d := range []Descriptor{awsLike, azLike, gcpLike, ociLike} {
		t.Run(d.Name, func(t *testing.T) {
			s := newStub(t, map[string]http.HandlerFunc{
				"GET /_floci/health": answer(200, `{"status":"UP"}`),
				"GET /_floci/init":   sequence(answer(200, `{"completed":{"ready":false}}`), answer(200, `{"completed":{"ready":true}}`)),
			})
			if err := waitFor(t, NewControlPlane(d), s.URL, time.Second); err != nil {
				t.Fatal(err)
			}
			if s.count("GET /_floci/init") != 2 {
				t.Fatal(s.all())
			}
		})
	}
}

func TestReadinessRejectsInvalidInit(t *testing.T) {
	for _, body := range []string{`{`, `{}`, `{"ready":true}`, `{"completed":{"ready":"true"}}`, `{"completed":{"ready":1}}`, `{"scripts":{"ready":true}}`} {
		t.Run(body, func(t *testing.T) {
			s := newStub(t, map[string]http.HandlerFunc{
				"GET /_floci/health": answer(200, `{"status":"UP"}`), "GET /_floci/init": answer(200, body),
			})
			err := waitFor(t, NewControlPlane(gcpLike), s.URL, 30*time.Millisecond)
			if err == nil || !strings.Contains(err.Error(), "/_floci/init") {
				t.Fatalf("err=%v", err)
			}
			if s.count("GET /_floci-gcp/init") != 0 {
				t.Fatal(s.all())
			}
		})
	}
}

func TestReadinessDoesNotDowngradeInitErrors(t *testing.T) {
	for _, status := range []int{401, 404, 500} {
		s := newStub(t, map[string]http.HandlerFunc{
			"GET /_floci/health": answer(200, `{"status":"UP"}`), "GET /_floci/init": answer(status, `{"completed":{"ready":true}}`),
		})
		ready, _, err := NewControlPlane(ociLike).probeReady(context.Background(), http.DefaultClient, s.URL)
		if err != nil || ready || s.count("GET /_floci-oci/init") != 0 {
			t.Fatalf("status=%d ready=%v err=%v", status, ready, err)
		}
	}
}

func TestReadinessOldAzureWithoutInit(t *testing.T) {
	s := newStub(t, map[string]http.HandlerFunc{
		"GET /_floci/health": answer(200, `{"status":"UP"}`), "GET /_floci/init": answer(404, ""),
	})
	cp := NewControlPlane(azLike)
	for range 2 {
		ready, _, err := cp.probeReady(context.Background(), http.DefaultClient, s.URL)
		if !ready || err != nil {
			t.Fatalf("ready=%v err=%v", ready, err)
		}
	}
	if s.count("GET /_floci/init") != 1 {
		t.Fatal(s.all())
	}
}
