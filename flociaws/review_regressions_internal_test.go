package flociaws

import (
	"slices"
	"testing"

	"github.com/testcontainers/testcontainers-go"
)

func TestLambdaHotReloadNestedAndLegacyPrecedence(t *testing.T) {
	cases := []struct {
		name   string
		config LambdaConfig
		want   string
	}{
		{"nested true", LambdaConfig{Enabled: true, HotReload: &LambdaHotReloadConfig{Enabled: true}}, "true"},
		{"nested false wins", LambdaConfig{Enabled: true, HotReloadEnabled: true, HotReload: &LambdaHotReloadConfig{Enabled: false}}, "false"},
		{"legacy true", LambdaConfig{Enabled: true, HotReloadEnabled: true}, "true"},
	}
	legacyDefault := DefaultLambdaConfig()
	legacyDefault.HotReloadEnabled = true
	cases = append(cases, struct {
		name   string
		config LambdaConfig
		want   string
	}{"legacy on default config", legacyDefault, "true"})
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			c := newBuilder().WithLambdaConfig(tt.config)
			if got := c.envVars["FLOCI_SERVICES_LAMBDA_HOT_RELOAD_ENABLED"]; got != tt.want {
				t.Fatalf("hot reload=%q want%q", got, tt.want)
			}
		})
	}
}

func TestIoTMQTTPortsFollowFinalCustomizerEnvironment(t *testing.T) {
	c := newBuilder()
	req, _ := buildRequest(t, c, testcontainers.WithEnv(map[string]string{"FLOCI_TLS_ENABLED": "true", "FLOCI_SERVICES_IOT_MQTT_PORT": "28183", "FLOCI_SERVICES_IOT_MQTT_TLS_PORT": "28883"}))
	for _, port := range []string{"28183/tcp", "28883/tcp"} {
		if !slices.Contains(req.ExposedPorts, port) {
			t.Errorf("final port%s missing from%v", port, req.ExposedPorts)
		}
	}
	if slices.Contains(req.ExposedPorts, "1883/tcp") {
		t.Fatal("old generated MQTT port retained")
	}
}

func TestIoTFinalCustomizerCanDisableGeneratedPorts(t *testing.T) {
	for _, env := range []map[string]string{
		{"FLOCI_TLS_ENABLED": "false"},
		{"FLOCI_SERVICES_IOT_MQTT_ENABLED": "false"},
	} {
		c := newBuilder()
		c.withEnv("FLOCI_TLS_ENABLED", "true")
		req, _ := buildRequest(t, c, testcontainers.WithEnv(env))
		if slices.Contains(req.ExposedPorts, "8883/tcp") {
			t.Fatalf("stale TLS port: %v", req.ExposedPorts)
		}
		if env["FLOCI_SERVICES_IOT_MQTT_ENABLED"] == "false" && slices.Contains(req.ExposedPorts, "1883/tcp") {
			t.Fatal("disabled MQTT port retained")
		}
	}
	c := newBuilder()
	req, _ := buildRequest(t, c, testcontainers.WithExposedPorts("1883/tcp"), testcontainers.WithEnv(map[string]string{"FLOCI_SERVICES_IOT_ENABLED": "false"}))
	if !slices.Contains(req.ExposedPorts, "1883/tcp") {
		t.Fatal("explicit caller port removed")
	}
}

func TestIoTInvalidFinalPortRejected(t *testing.T) {
	for _, raw := range []string{"oops", "0", "65536"} {
		_, err := iotPortsFromEnvironment(map[string]string{"FLOCI_SERVICES_IOT_MQTT_PORT": raw})
		if err == nil {
			t.Errorf("accepted invalid MQTT port %q", raw)
		}
	}
}

func TestEc2DefaultsPreserveEmulatorCapacity(t *testing.T) {
	cfg := DefaultEc2Config()
	if cfg.AppPortsCount != nil || cfg.MaxPublishedPortsPerInstance != nil {
		t.Fatal("capacity defaults must be omitted")
	}
	c := newBuilder().WithEc2Config(cfg)
	for _, key := range []string{"FLOCI_SERVICES_EC2_APP_PORT_RANGE_END", "FLOCI_SERVICES_EC2_MAX_PUBLISHED_PORTS_PER_INSTANCE"} {
		if _, ok := c.envVars[key]; ok {
			t.Fatalf("default must leave %s to emulator", key)
		}
	}
}

func TestIoTTLSZeroDisablesListener(t *testing.T) {
	ports, err := iotPortsFromEnvironment(map[string]string{"FLOCI_TLS_ENABLED": "true", "FLOCI_SERVICES_IOT_MQTT_TLS_PORT": "0"})
	if err != nil {
		t.Fatal(err)
	}
	if len(ports) != 1 || ports[0] != 1883 {
		t.Fatalf("disabled TLS listener exposed: %v", ports)
	}
}
