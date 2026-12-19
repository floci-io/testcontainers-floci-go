package core

import (
	"encoding/json"
	"os"
	"reflect"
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
