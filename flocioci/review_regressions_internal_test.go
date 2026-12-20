package flocioci

import "testing"

func TestPartialPsqlLiteralLeavesAbsentScalarDefaults(t *testing.T) {
	c := build(WithPsqlConfig(PsqlConfig{Enabled: true, Mock: true}))
	for _, suffix := range []string{"BASE_PORT", "MAX_PORT", "READY_TIMEOUT_SECONDS"} {
		if got, present := c.envVars["FLOCI_OCI_SERVICES_PSQL_"+suffix]; present {
			t.Errorf("omitted setting%s emitted as%q", suffix, got)
		}
	}
}

func TestPsqlExplicitZeroAndDefaultPointerOptions(t *testing.T) {
	cfg := DefaultPsqlConfig()
	*cfg.BasePort = 18432
	*cfg.PortsCount = 3
	*cfg.ReadyTimeoutSeconds = 90
	c := build(WithPsqlConfig(cfg))
	if c.envVars["FLOCI_OCI_SERVICES_PSQL_MAX_PORT"] != "18434" {
		t.Fatal("default pointer customization lost")
	}
	zero := 0
	cfg = PsqlConfig{Enabled: true, Mock: true, BasePort: &zero, ReadyTimeoutSeconds: &zero}
	c = build(WithPsqlConfig(cfg))
	for _, key := range []string{"BASE_PORT", "READY_TIMEOUT_SECONDS"} {
		if c.envVars["FLOCI_OCI_SERVICES_PSQL_"+key] != "0" {
			t.Errorf("explicit zero %s lost", key)
		}
	}
	if _, ok := c.envVars["FLOCI_OCI_SERVICES_PSQL_MAX_PORT"]; ok {
		t.Fatal("missing count synthesized range")
	}
}
