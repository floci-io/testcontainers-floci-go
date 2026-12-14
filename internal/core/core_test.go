package core

import (
	"context"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

var testDescriptor = Descriptor{
	Name:           "test",
	DefaultImage:   "floci/floci-test:latest",
	Port:           4500,
	EnvPrefix:      "FLOCI_TEST_",
	LegacyPaths:    ControlPaths{Health: "/_floci-test/health"},
	StartupTimeout: time.Minute,
}

// waits applies the request's options to an empty container request, as Run does, and returns
// the wait strategies it ends up with, flattened in order.
func waits(t *testing.T, env map[string]string, customizers ...testcontainers.ContainerCustomizer) []wait.Strategy {
	t.Helper()
	off := false
	opts, _ := Request{Descriptor: testDescriptor, Env: env, Ports: []int{4500}, DockerSocket: &off}.Options(nil, customizers)
	req := &testcontainers.GenericContainerRequest{}
	for _, opt := range opts {
		if err := opt.Customize(req); err != nil {
			t.Fatalf("customize: %v", err)
		}
	}
	var flatten func(s wait.Strategy) []wait.Strategy
	flatten = func(s wait.Strategy) []wait.Strategy {
		switch s := s.(type) {
		case *wait.MultiStrategy:
			var out []wait.Strategy
			for _, inner := range s.Strategies {
				out = append(out, flatten(inner)...)
			}
			return out
		case nil:
			return nil
		default:
			return []wait.Strategy{s}
		}
	}
	return flatten(req.WaitingFor)
}

// healthWaits is waits, requiring every strategy to be the module's health wait.
func healthWaits(t *testing.T, env map[string]string, customizers ...testcontainers.ContainerCustomizer) []*HealthStrategy {
	t.Helper()
	var out []*HealthStrategy
	for _, s := range waits(t, env, customizers...) {
		h, ok := s.(*HealthStrategy)
		if !ok {
			t.Fatalf("unexpected wait strategy %T", s)
		}
		out = append(out, h)
	}
	return out
}

func TestDescriptor_TLSEnabled(t *testing.T) {
	if got := testDescriptor.TLSEnabledEnv(); got != "FLOCI_TEST_TLS_ENABLED" {
		t.Errorf("TLS switch = %q", got)
	}
	if got := (Descriptor{EnvPrefix: "FLOCI_"}).TLSEnabledEnv(); got != "FLOCI_TLS_ENABLED" {
		t.Errorf("AWS TLS switch = %q", got)
	}
	for value, want := range map[string]bool{"true": true, "TRUE": true, "false": false, "": false, "1": false} {
		if got := testDescriptor.TLSEnabled(map[string]string{"FLOCI_TEST_TLS_ENABLED": value}); got != want {
			t.Errorf("TLSEnabled(%q) = %v, want %v", value, got, want)
		}
	}
	if testDescriptor.TLSEnabled(nil) || testDescriptor.TLSEnabled(map[string]string{"FLOCI_OTHER_TLS_ENABLED": "true"}) {
		t.Error("TLS is off unless this emulator's switch is on")
	}
}

// Readiness is the plain-HTTP health probe, plus an HTTPS one exactly when the final environment
// turns TLS on, whether the module or a generic testcontainers.WithEnv set it.
func TestOptions_WaitSelection(t *testing.T) {
	tlsOn := map[string]string{"FLOCI_TEST_TLS_ENABLED": "true"}
	tests := []struct {
		name        string
		env         map[string]string
		customizers []testcontainers.ContainerCustomizer
		wantTLS     []bool // UseTLS of each health probe, in order
	}{
		{"default", map[string]string{}, nil, []bool{false}},
		{"TLS off explicitly", map[string]string{"FLOCI_TEST_TLS_ENABLED": "false"}, nil, []bool{false}},
		{"TLS on in the module env", tlsOn, nil, []bool{false, true}},
		{"TLS on through a generic WithEnv", map[string]string{},
			[]testcontainers.ContainerCustomizer{testcontainers.WithEnv(tlsOn)}, []bool{false, true}},
		{"TLS turned off again by a generic WithEnv", tlsOn,
			[]testcontainers.ContainerCustomizer{testcontainers.WithEnv(map[string]string{"FLOCI_TEST_TLS_ENABLED": "false"})}, []bool{false}},
		{"another emulator's switch", map[string]string{"FLOCI_OTHER_TLS_ENABLED": "true"}, nil, []bool{false}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			probes := healthWaits(t, tt.env, tt.customizers...)
			if len(probes) != len(tt.wantTLS) {
				t.Fatalf("%d health probes, want %d", len(probes), len(tt.wantTLS))
			}
			for i, probe := range probes {
				if probe.UseTLS() != tt.wantTLS[i] {
					t.Errorf("probe %d: UseTLS = %v, want %v", i, probe.UseTLS(), tt.wantTLS[i])
				}
				if probe.Port() != "4500/tcp" || *probe.Timeout() != time.Minute {
					t.Errorf("probe %d: port %q timeout %v", i, probe.Port(), *probe.Timeout())
				}
				if probe.control != probes[0].control || probe.control == nil {
					t.Errorf("probe %d: every wait of one container shares its control plane", i)
				}
			}
		})
	}
}

// A wait strategy the caller sets replaces the module's; the HTTPS probe is still added after it.
func TestOptions_HTTPSWaitFollowsACallersStrategy(t *testing.T) {
	custom := wait.ForHTTP("/custom").WithPort("4500/tcp")
	got := waits(t, map[string]string{"FLOCI_TEST_TLS_ENABLED": "true"}, testcontainers.WithWaitStrategy(custom))
	if len(got) != 2 || got[0] != custom {
		t.Fatalf("waits = %+v", got)
	}
	if h, ok := got[1].(*HealthStrategy); !ok || !h.UseTLS() {
		t.Fatalf("second wait = %+v, want the HTTPS health wait", got[1])
	}
}

func TestStartScript_QuotingAndFormat(t *testing.T) {
	got := StartScript("FLOCI_BASE_URL", "http://localhost:32768", []string{"/opt/floci", "--flag=a b", "it's"})
	want := "#!/bin/sh\nexport FLOCI_BASE_URL='http://localhost:32768'\nexec '/opt/floci' '--flag=a b' 'it'\"'\"'s'\n"
	if got != want {
		t.Fatalf("StartScript() =\n%q\nwant:\n%q", got, want)
	}
}

func TestOptions_BaseURLOptOut(t *testing.T) {
	desc := testDescriptor
	desc.BaseURLEnv = "FLOCI_TEST_BASE_URL"
	desc.HostnameEnv = "FLOCI_TEST_HOSTNAME"
	off := false

	for _, env := range []map[string]string{
		{"FLOCI_TEST_BASE_URL": "http://custom:4500"},
		{"FLOCI_TEST_HOSTNAME": "custom.local"},
	} {
		opts, _ := Request{Descriptor: desc, Image: "floci/floci-test:latest", Env: env, Ports: []int{4500}, DockerSocket: &off}.Options(
			nil,
			[]testcontainers.ContainerCustomizer{testcontainers.WithEntrypoint("/bin/floci"), testcontainers.WithCmd("--port", "4500")},
		)
		req := &testcontainers.GenericContainerRequest{ContainerRequest: testcontainers.ContainerRequest{Image: "floci/floci-test:latest"}}
		for _, opt := range opts {
			if err := opt.Customize(req); err != nil {
				t.Fatalf("customize: %v", err)
			}
		}
		if len(req.Entrypoint) != 1 || req.Entrypoint[0] != "/bin/floci" {
			t.Fatalf("expected original entrypoint preserved when %v set, got %v", env, req.Entrypoint)
		}
		if len(req.LifecycleHooks) != 0 {
			t.Fatalf("expected no base URL hook when %v set, got %d hooks", env, len(req.LifecycleHooks))
		}
	}

	// Without opt-out, a caller-provided entrypoint/cmd is wrapped cleanly without inspecting Docker.
	opts, _ := Request{Descriptor: desc, Ports: []int{4500}, DockerSocket: &off}.Options(
		nil,
		[]testcontainers.ContainerCustomizer{testcontainers.WithEntrypoint("/bin/floci"), testcontainers.WithCmd("--port", "4500")},
	)
	req := &testcontainers.GenericContainerRequest{}
	for _, opt := range opts {
		if err := opt.Customize(req); err != nil {
			t.Fatalf("customize: %v", err)
		}
	}
	if len(req.Entrypoint) != 1 || req.Entrypoint[0] != "sh" {
		t.Fatalf("expected wrapped sh entrypoint, got %v", req.Entrypoint)
	}
	if len(req.LifecycleHooks) != 1 || len(req.LifecycleHooks[0].PostStarts) != 1 {
		t.Fatalf("expected PostStarts hook for start script, got %+v", req.LifecycleHooks)
	}

	// An explicit Entrypoint without Cmd does not inherit image Cmd or inspect Docker,
	// and the base URL PostStarts hook runs ahead of caller PostStarts hooks.
	callerHook := testcontainers.ContainerLifecycleHooks{
		PostStarts: []testcontainers.ContainerHook{
			func(context.Context, testcontainers.Container) error { return nil },
		},
	}
	opts2, _ := Request{Descriptor: desc, Image: "floci/nonexistent:latest", Ports: []int{4500}, DockerSocket: &off}.Options(
		nil,
		[]testcontainers.ContainerCustomizer{
			testcontainers.WithEntrypoint("/bin/custom-floci"),
			testcontainers.WithLifecycleHooks(callerHook),
		},
	)
	req2 := &testcontainers.GenericContainerRequest{ContainerRequest: testcontainers.ContainerRequest{Image: "floci/nonexistent:latest"}}
	for _, opt := range opts2 {
		if err := opt.Customize(req2); err != nil {
			t.Fatalf("customize explicit entrypoint: %v", err)
		}
	}
	if len(req2.Entrypoint) != 1 || req2.Entrypoint[0] != "sh" {
		t.Fatalf("expected wrapped sh entrypoint, got %v", req2.Entrypoint)
	}
	if len(req2.LifecycleHooks) != 2 {
		t.Fatalf("expected 2 lifecycle hooks (base URL prepended before caller), got %d", len(req2.LifecycleHooks))
	}
	if got := StartScript(desc.BaseURLEnv, "http://localhost:4500", []string{"/bin/custom-floci"}); got == "" {
		t.Fatal("expected non-empty start script")
	}
}
