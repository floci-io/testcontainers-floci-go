package flociaz

import (
	"io"
	"testing"
)

func TestOptionalSettingsPreservePartialConfigurations(t *testing.T) {
	c := build(WithRedisConfig(RedisConfig{Enabled: true, Mocked: true}))
	for _, key := range []string{"BASE_PORT", "MAX_PORT", "TLS_ENABLED", "MAX_MEMORY"} {
		if _, ok := c.envVars["FLOCI_AZ_SERVICES_REDIS_"+key]; ok {
			t.Errorf("partial literal unexpectedly emits %s", key)
		}
	}
	cfg := DefaultRedisConfig()
	cfg.TlsEnabled = value(false)
	cfg.BasePort = value(0)
	cfg.PortsCount = value(2)
	c = build(WithRedisConfig(cfg))
	for key, want := range map[string]string{"BASE_PORT": "0", "MAX_PORT": "1", "TLS_ENABLED": "false"} {
		if got := c.envVars["FLOCI_AZ_SERVICES_REDIS_"+key]; got != want {
			t.Errorf("%s=%q want %q", key, got, want)
		}
	}
	WithRedisConfig(RedisConfig{})(c)
	for _, key := range []string{"BASE_PORT", "MAX_PORT", "TLS_ENABLED", "MAX_MEMORY", "DEFAULT_IMAGE", "MOCKED"} {
		if _, ok := c.envVars["FLOCI_AZ_SERVICES_REDIS_"+key]; ok {
			t.Errorf("disabled config retains %s", key)
		}
	}
}

func TestServiceFilesReplaceAndRestartWithoutConsumedReaders(t *testing.T) {
	c := build(WithEntraConfig(EntraConfig{Enabled: true, SeedFile: "/tmp/seed.json", Seed: `{"users":[]}`}), WithServiceBusConfig(ServiceBusConfig{Enabled: true, TopologyFile: "/tmp/topology.json", Topology: `{"queues":[]}`}))
	for range 2 {
		files := c.request().Files
		if len(files) != 2 {
			t.Fatalf("files=%v", files)
		}
		for _, file := range files {
			b, err := io.ReadAll(file.Reader)
			if err != nil || len(b) == 0 {
				t.Fatalf("fresh reader: %q %v", b, err)
			}
		}
	}
	WithEntraConfig(EntraConfig{})(c)
	files := c.request().Files
	if len(files) != 1 || files[0].ContainerFilePath != "/tmp/topology.json" {
		t.Fatalf("service replacement deleted another service or retained old file: %v", files)
	}
	WithServiceBusConfig(ServiceBusConfig{Enabled: true})(c)
	if len(c.request().Files) != 0 {
		t.Fatal("replacing inline configuration must remove earlier file")
	}
}

func TestCosmosOptionalEngineSettingsAreReplaced(t *testing.T) {
	cfg := DefaultCosmosConfig()
	cfg.Mongodb = CosmosApiConfig{Enabled: true, Image: "mongo:8", Port: value(27018)}
	c := build(WithCosmosConfig(cfg))
	if c.envVars["FLOCI_AZ_SERVICES_COSMOS_ENGINES_MONGODB_IMAGE"] != "mongo:8" || c.envVars["FLOCI_AZ_SERVICES_COSMOS_ENGINES_MONGODB_PORT"] != "27018" {
		t.Fatal(c.envVars)
	}
	WithCosmosConfig(DefaultCosmosConfig())(c)
	if _, ok := c.envVars["FLOCI_AZ_SERVICES_COSMOS_ENGINES_MONGODB_IMAGE"]; ok {
		t.Fatal("old image retained")
	}
}

func TestFunctionsDockerHostParticipatesInCompatibilityAliases(t *testing.T) {
	c := build(WithFunctionsConfig(FunctionsConfig{Enabled: true, Mocked: true, DockerHostOverride: "tcp://docker:2375"}))
	_, env := buildRequest(t, c)
	for _, key := range []string{"FLOCI_AZ_DOCKER_HOST_OVERRIDE", "FLOCI_AZ_SERVICES_FUNCTIONS_DOCKER_HOST_OVERRIDE"} {
		if env[key] != "tcp://docker:2375" {
			t.Errorf("%s=%q", key, env[key])
		}
	}
	WithFunctionsConfig(FunctionsConfig{})(c)
	_, env = buildRequest(t, c)
	if _, ok := env["FLOCI_AZ_DOCKER_HOST_OVERRIDE"]; ok {
		t.Fatal("generated override not removed")
	}
}
