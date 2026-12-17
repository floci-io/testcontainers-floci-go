package core

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	dockercontainer "github.com/moby/moby/api/types/container"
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

type fakeBaseURLContainer struct {
	testcontainers.Container
	endpoint string
	copied   []copiedFile
}

type copiedFile struct {
	path  string
	mode  int64
	bytes []byte
}

func (f *fakeBaseURLContainer) PortEndpoint(_ context.Context, _ string, proto string) (string, error) {
	if proto != "" && f.endpoint != "" {
		return proto + "://" + f.endpoint, nil
	}
	return f.endpoint, nil
}

func (f *fakeBaseURLContainer) CopyToContainer(_ context.Context, content []byte, path string, mode int64) error {
	f.copied = append(f.copied, copiedFile{path: path, mode: mode, bytes: append([]byte(nil), content...)})
	return nil
}

type noopLogger struct{}

func (noopLogger) Printf(string, ...any) {}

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

	// Without opt-out, explicit entrypoint/cmd are wrapped in ConfigModifier without inspecting Docker.
	prevInspector := inspectImageCommandFn
	t.Cleanup(func() { inspectImageCommandFn = prevInspector })
	inspectImageCommandFn = func(context.Context, string) ([]string, []string, error) {
		return nil, nil, errors.New("unexpected image inspect when entrypoint is explicit")
	}

	opts, _ := Request{Descriptor: desc, Ports: []int{4500}, DockerSocket: &off}.Options(
		nil,
		[]testcontainers.ContainerCustomizer{testcontainers.WithEntrypoint("/bin/floci"), testcontainers.WithCmd("--port", "4500")},
	)
	req := &testcontainers.GenericContainerRequest{ContainerRequest: testcontainers.ContainerRequest{Hostname: "floci-host"}}
	for _, opt := range opts {
		if err := opt.Customize(req); err != nil {
			t.Fatalf("customize: %v", err)
		}
	}
	if req.ConfigModifier == nil {
		t.Fatal("expected ConfigModifier for base URL wrapper")
	}
	cfg := &dockercontainer.Config{Entrypoint: req.Entrypoint, Cmd: req.Cmd}
	req.ConfigModifier(cfg)
	if cfg.Hostname != "floci-host" {
		t.Fatalf("expected default Hostname preserved, got %q", cfg.Hostname)
	}
	if len(cfg.Entrypoint) != 1 || cfg.Entrypoint[0] != "sh" {
		t.Fatalf("expected wrapped sh entrypoint, got %v", cfg.Entrypoint)
	}
	if len(req.LifecycleHooks) != 1 || len(req.LifecycleHooks[0].PostStarts) != 1 {
		t.Fatalf("expected PostStarts hook for start script, got %+v", req.LifecycleHooks)
	}
	fakeCtr := &fakeBaseURLContainer{endpoint: "localhost:32768"}
	if err := req.LifecycleHooks[0].PostStarts[0](context.Background(), fakeCtr); err != nil {
		t.Fatalf("PostStarts: %v", err)
	}
	if len(fakeCtr.copied) != 2 || fakeCtr.copied[0].path != startScriptPath || fakeCtr.copied[1].path != startScriptReady {
		t.Fatalf("unexpected PostStarts copies: %+v", fakeCtr.copied)
	}
	wantScript := StartScript(desc.BaseURLEnv, "http://localhost:32768", []string{"/bin/floci", "--port", "4500"})
	if string(fakeCtr.copied[0].bytes) != wantScript {
		t.Fatalf("copied script = %q, want %q", string(fakeCtr.copied[0].bytes), wantScript)
	}

	// Inspects the substituted image name from ConfigModifier (not the raw req.Image) and prepends ahead of caller hooks.
	callerHook := testcontainers.ContainerLifecycleHooks{
		PostStarts: []testcontainers.ContainerHook{
			func(context.Context, testcontainers.Container) error { return nil },
		},
	}
	var inspectedImage string
	inspectImageCommandFn = func(_ context.Context, image string) ([]string, []string, error) {
		inspectedImage = image
		return []string{"/opt/floci"}, []string{"--serve"}, nil
	}
	opts2, _ := Request{Descriptor: desc, Image: "floci/floci-test:latest", Ports: []int{4500}, DockerSocket: &off}.Options(
		nil,
		[]testcontainers.ContainerCustomizer{testcontainers.WithLifecycleHooks(callerHook)},
	)
	req2 := &testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{Image: "floci/floci-test:latest"},
	}
	for _, opt := range opts2 {
		if err := opt.Customize(req2); err != nil {
			t.Fatalf("customize image inspect: %v", err)
		}
	}
	cfg2 := &dockercontainer.Config{Image: "mirror.local/floci/floci-test:latest"}
	req2.ConfigModifier(cfg2)
	if inspectedImage != "mirror.local/floci/floci-test:latest" {
		t.Fatalf("inspected image = %q, want substituted mirror image", inspectedImage)
	}
	if len(req2.LifecycleHooks) != 2 {
		t.Fatalf("expected 2 lifecycle hooks (base URL prepended before caller), got %d", len(req2.LifecycleHooks))
	}
	fakeCtr2 := &fakeBaseURLContainer{endpoint: "localhost:41000"}
	if err := req2.LifecycleHooks[0].PostStarts[0](context.Background(), fakeCtr2); err != nil {
		t.Fatalf("PostStarts 2: %v", err)
	}
	if want2 := StartScript(desc.BaseURLEnv, "http://localhost:41000", []string{"/opt/floci", "--serve"}); string(fakeCtr2.copied[0].bytes) != want2 {
		t.Fatalf("copied script 2 = %q, want %q", string(fakeCtr2.copied[0].bytes), want2)
	}

	// On inspection error, logs and leaves the container unwrapped so startup still proceeds.
	inspectImageCommandFn = func(context.Context, string) ([]string, []string, error) {
		return nil, nil, fmt.Errorf("inspect unavailable")
	}
	opts3, _ := Request{Descriptor: desc, Image: "floci/floci-test:latest", Ports: []int{4500}, DockerSocket: &off}.Options(nil, nil)
	req3 := &testcontainers.GenericContainerRequest{
		ContainerRequest: testcontainers.ContainerRequest{Image: "floci/floci-test:latest"},
		Logger:           noopLogger{},
	}
	for _, opt := range opts3 {
		if err := opt.Customize(req3); err != nil {
			t.Fatalf("customize inspect failure: %v", err)
		}
	}
	cfg3 := &dockercontainer.Config{Image: "mirror.local/floci/floci-test:latest"}
	req3.ConfigModifier(cfg3)
	if len(cfg3.Entrypoint) != 0 || len(cfg3.Cmd) != 0 {
		t.Fatalf("expected unwrapped entrypoint/cmd on inspect failure, got entrypoint=%v cmd=%v", cfg3.Entrypoint, cfg3.Cmd)
	}
	fakeCtr3 := &fakeBaseURLContainer{endpoint: "localhost:42000"}
	if err := req3.LifecycleHooks[0].PostStarts[0](context.Background(), fakeCtr3); err != nil {
		t.Fatalf("PostStarts noop: %v", err)
	}
	if len(fakeCtr3.copied) != 0 {
		t.Fatalf("expected no copied scripts when inspect failed, got %d", len(fakeCtr3.copied))
	}
}

func TestBaseURLPreservesFinalDockerEnvironment(t *testing.T) {
	for _, name := range []string{"FLOCI_BASE_URL", "FLOCI_HOSTNAME"} {
		t.Run(name, func(t *testing.T) {
			desc := testDescriptor
			desc.BaseURLEnv = "FLOCI_BASE_URL"
			desc.HostnameEnv = "FLOCI_HOSTNAME"
			req := &testcontainers.GenericContainerRequest{ContainerRequest: testcontainers.ContainerRequest{
				ConfigModifier: func(cfg *dockercontainer.Config) { cfg.Env = append(cfg.Env, name+"=caller-value") },
			}}
			if err := (Request{Descriptor: desc}).configureBaseURL(req); err != nil {
				t.Fatal(err)
			}
			cfg := &dockercontainer.Config{Entrypoint: []string{"/bin/floci"}, Cmd: []string{"--serve"}}
			req.ConfigModifier(cfg)
			if len(cfg.Entrypoint) != 1 || cfg.Entrypoint[0] != "/bin/floci" {
				t.Fatalf("caller override was wrapped: %v", cfg.Entrypoint)
			}
			c := &fakeBaseURLContainer{endpoint: "localhost:32000"}
			if err := req.LifecycleHooks[0].PostStarts[0](context.Background(), c); err != nil {
				t.Fatal(err)
			}
			if len(c.copied) != 0 {
				t.Fatal("wrote startup files despite caller override")
			}
		})
	}
}

func TestBaseURLResetsGateBeforeEveryStart(t *testing.T) {
	desc := testDescriptor
	desc.BaseURLEnv = "FLOCI_BASE_URL"
	req := &testcontainers.GenericContainerRequest{}
	if err := (Request{Descriptor: desc}).configureBaseURL(req); err != nil {
		t.Fatal(err)
	}
	cfg := &dockercontainer.Config{Entrypoint: []string{"/bin/floci"}}
	req.ConfigModifier(cfg)
	c := &fakeBaseURLContainer{endpoint: "localhost:32000"}
	for i := 0; i < 2; i++ {
		if err := req.LifecycleHooks[0].PreStarts[0](context.Background(), c); err != nil {
			t.Fatal(err)
		}
		if err := req.LifecycleHooks[0].PostStarts[0](context.Background(), c); err != nil {
			t.Fatal(err)
		}
		files := c.copied[i*3:]
		if files[0].path != startScriptReady || len(files[0].bytes) != 0 {
			t.Fatal("gate was not reset before start")
		}
		if files[2].path != startScriptReady || len(files[2].bytes) == 0 {
			t.Fatal("gate was not released after script copy")
		}
	}
}

func TestBaseURLPreservesDockerEntrypointInheritance(t *testing.T) {
	previous := inspectImageCommandFn
	t.Cleanup(func() { inspectImageCommandFn = previous })
	for _, test := range []struct {
		name                  string
		entrypoint, cmd, want []string
		inspect               bool
	}{
		{"default", nil, nil, []string{"/image-entrypoint", "image-command"}, true},
		{"cleared", []string{}, []string{"/replacement"}, []string{"/replacement"}, false},
		{"empty sentinel", []string{""}, []string{"/replacement"}, []string{"/replacement"}, false},
		{"cleared inherits cmd", []string{}, nil, []string{"image-command"}, true},
		{"explicit entrypoint clears cmd", []string{"/replacement"}, nil, []string{"/replacement"}, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			inspected := false
			inspectImageCommandFn = func(context.Context, string) ([]string, []string, error) {
				inspected = true
				return []string{"/image-entrypoint"}, []string{"image-command"}, nil
			}
			d := testDescriptor
			d.BaseURLEnv = "FLOCI_BASE_URL"
			req := &testcontainers.GenericContainerRequest{}
			if err := (Request{Descriptor: d}).configureBaseURL(req); err != nil {
				t.Fatal(err)
			}
			cfg := &dockercontainer.Config{Image: "floci/floci-test:latest", Entrypoint: test.entrypoint, Cmd: test.cmd}
			req.ConfigModifier(cfg)
			if inspected != test.inspect {
				t.Fatalf("inspected=%v, want %v", inspected, test.inspect)
			}
			c := &fakeBaseURLContainer{endpoint: "localhost:32000"}
			if err := req.LifecycleHooks[0].PostStarts[0](context.Background(), c); err != nil {
				t.Fatal(err)
			}
			if string(c.copied[0].bytes) != StartScript(d.BaseURLEnv, "http://localhost:32000", test.want) {
				t.Fatalf("script=%q", c.copied[0].bytes)
			}
		})
	}
}
