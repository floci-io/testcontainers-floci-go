package core

import (
	"encoding/json"
	dockercontainer "github.com/moby/moby/api/types/container"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/testcontainers/testcontainers-go"
)

func TestEnvironmentAliasContract(t *testing.T) {
	raw, err := os.ReadFile("../../contract/configuration-aliases.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Aliases map[string]string `json:"aliases"`
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(fixture.Aliases, environmentAliases) {
		t.Fatalf("alias inventory drift: %v", environmentAliases)
	}
	for canonical, legacy := range fixture.Aliases {
		t.Run(canonical, func(t *testing.T) {
			for _, generatedKey := range []string{canonical, legacy} {
				generated := map[string]string{generatedKey: "generated"}
				for _, explicitKey := range []string{canonical, legacy} {
					opts, _ := (Request{Descriptor: testDescriptor, Env: generated}).Options(nil,
						[]testcontainers.ContainerCustomizer{testcontainers.WithEnv(map[string]string{explicitKey: "caller"})})
					req := &testcontainers.GenericContainerRequest{}
					for _, opt := range opts {
						if err := opt.Customize(req); err != nil {
							t.Fatal(err)
						}
					}
					if req.Env[canonical] != "caller" || req.Env[legacy] != "caller" {
						t.Fatalf("caller override lost: %v", req.Env)
					}
				}
			}
			actual := CompatibleEnvironment(map[string]string{canonical: "canonical", legacy: "legacy"})
			if actual[canonical] != "canonical" || actual[legacy] != "canonical" {
				t.Fatal(actual)
			}
		})
	}
	unrelated := map[string]string{"FLOCI_GCP_SERVICES_GKE_DOCKER_NETWORK": "gke", "FLOCI_WRONG_DOCKER_NETWORK": "other"}
	if got := CompatibleEnvironment(unrelated); !reflect.DeepEqual(got, unrelated) {
		t.Fatal(got)
	}
}

func TestExplicitCanonicalEqualToDefaultWinsAnExplicitLegacyConflict(t *testing.T) {
	canonical, legacy := "FLOCI_DOCKER_NETWORK", "FLOCI_SERVICES_DOCKER_NETWORK"
	opts, _ := (Request{Descriptor: testDescriptor, Env: map[string]string{canonical: "default"}}).Options(nil,
		[]testcontainers.ContainerCustomizer{testcontainers.WithEnv(map[string]string{canonical: "default", legacy: "conflict"})})
	req := &testcontainers.GenericContainerRequest{}
	for _, opt := range opts {
		if err := opt.Customize(req); err != nil {
			t.Fatal(err)
		}
	}
	if req.Env[canonical] != "default" || req.Env[legacy] != "default" {
		t.Fatalf("canonical explicit value lost: %v", req.Env)
	}
}

func TestLateConfigModifierAliases(t *testing.T) {
	for _, baseURL := range []string{"", "FLOCI_BASE_URL"} {
		for _, key := range []string{"FLOCI_DOCKER_NETWORK", "FLOCI_SERVICES_DOCKER_NETWORK"} {
			t.Run(baseURL+key, func(t *testing.T) {
				d := testDescriptor
				d.BaseURLEnv = baseURL
				opts, final := (Request{Descriptor: d, Env: map[string]string{"FLOCI_DOCKER_NETWORK": "generated"}}).Options(nil, []testcontainers.ContainerCustomizer{testcontainers.CustomizeRequestOption(func(r *testcontainers.GenericContainerRequest) error {
					r.Hostname = "host"
					r.User = "user"
					r.WorkingDir = "/work"
					r.ConfigModifier = func(c *dockercontainer.Config) {
						c.Env = append(c.Env, "OTHER=one", "OTHER=two", key+"=first", key+"=caller")
						c.Cmd = []string{"echo", "ok"}
					}
					return nil
				})})
				req := &testcontainers.GenericContainerRequest{}
				for _, o := range opts {
					if err := o.Customize(req); err != nil {
						t.Fatal(err)
					}
				}
				cfg := &dockercontainer.Config{}
				for k, v := range req.Env {
					cfg.Env = append(cfg.Env, k+"="+v)
				}
				req.ConfigModifier(cfg)
				values := map[string]string{}
				for _, entry := range cfg.Env {
					k, v, _ := strings.Cut(entry, "=")
					values[k] = v
				}
				if values["FLOCI_DOCKER_NETWORK"] != "caller" || values["FLOCI_SERVICES_DOCKER_NETWORK"] != "caller" {
					t.Fatalf("late override lost: %v", cfg.Env)
				}
				if (*final)["FLOCI_DOCKER_NETWORK"] != "caller" || (*final)["OTHER"] != "two" {
					t.Fatalf("final env stale: %v", *final)
				}
			})
		}
	}
}

func TestConfigModifierCanClearAliasSettings(t *testing.T) {
	opts, final := (Request{Descriptor: testDescriptor, Env: map[string]string{"FLOCI_DOCKER_NETWORK": "default"}}).Options(nil, []testcontainers.ContainerCustomizer{testcontainers.CustomizeRequestOption(func(r *testcontainers.GenericContainerRequest) error {
		r.ConfigModifier = func(c *dockercontainer.Config) { c.Env = []string{"OTHER=keep"} }
		return nil
	})})
	req := &testcontainers.GenericContainerRequest{}
	for _, o := range opts {
		if err := o.Customize(req); err != nil {
			t.Fatal(err)
		}
	}
	cfg := &dockercontainer.Config{Env: []string{"FLOCI_DOCKER_NETWORK=default", "FLOCI_SERVICES_DOCKER_NETWORK=default"}}
	req.ConfigModifier(cfg)
	if !reflect.DeepEqual(cfg.Env, []string{"OTHER=keep"}) || !reflect.DeepEqual(*final, map[string]string{"OTHER": "keep"}) {
		t.Fatalf("removed alias restored: %v %v", cfg.Env, *final)
	}
}

func TestAliasFinalizationRetainsDefaultDockerConfigFields(t *testing.T) {
	opts, _ := (Request{Descriptor: testDescriptor}).Options(nil, nil)
	req := &testcontainers.GenericContainerRequest{}
	for _, o := range opts {
		if err := o.Customize(req); err != nil {
			t.Fatal(err)
		}
	}
	req.Hostname = "host"
	req.User = "user"
	req.WorkingDir = "/work"
	cfg := &dockercontainer.Config{Env: []string{"FLOCI_TLS_AWS_HTTPS_PORT=1", "FLOCI_TLS_AWS_HTTPS_PORT=2"}, Cmd: []string{"echo", "ok"}}
	req.ConfigModifier(cfg)
	if cfg.Hostname != "host" || cfg.User != "user" || cfg.WorkingDir != "/work" || !reflect.DeepEqual(cfg.Cmd, []string{"echo", "ok"}) {
		t.Fatalf("Docker defaults lost: %+v", cfg)
	}
	if dockerEnvironment(cfg.Env)["FLOCI_TLS_HTTPS_PORT"] != "2" {
		t.Fatal(cfg.Env)
	}
}
