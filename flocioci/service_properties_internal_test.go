package flocioci

import "testing"

func TestPsqlRangeAndSocketSettings(t *testing.T) {
	cfg := DefaultPsqlConfig()
	*cfg.BasePort = 25432
	*cfg.PortsCount = 3
	*cfg.ReadyTimeoutSeconds = 17
	c := build(append(disableSocketServices(), WithPsqlConfig(cfg))...)
	for key, want := range map[string]string{"BASE_PORT": "25432", "MAX_PORT": "25434", "READY_TIMEOUT_SECONDS": "17", "IMAGE": "postgres:{major}-alpine"} {
		if got := c.envVars["FLOCI_OCI_SERVICES_PSQL_"+key]; got != want {
			t.Errorf("%s=%q want%q", key, got, want)
		}
	}
	if !c.needsDockerSocket(c.envVars) {
		t.Fatal("real PostgreSQL requires Docker socket")
	}
	cfg.Mock = true
	WithPsqlConfig(cfg)(c)
	if c.needsDockerSocket(c.envVars) {
		t.Fatal("mocked PostgreSQL must not mount socket")
	}
	WithPsqlConfig(PsqlConfig{})(c)
	if _, ok := c.envVars["FLOCI_OCI_SERVICES_PSQL_IMAGE"]; ok {
		t.Fatal("disabled configuration retains image")
	}
}

func TestExistingOkeLiteralOmitsNewSettings(t *testing.T) {
	c := build(WithOkeConfig(OkeConfig{Enabled: true, Mock: true}))
	for _, suffix := range []string{"API_SERVER_BASE_PORT", "API_SERVER_MAX_PORT", "READY_TIMEOUT_SECONDS"} {
		if _, ok := c.envVars["FLOCI_OCI_SERVICES_OKE_"+suffix]; ok {
			t.Errorf("partial literal emits %s", suffix)
		}
	}
	cfg := DefaultOkeConfig()
	cfg.ReadyTimeoutSeconds = value(0)
	WithOkeConfig(cfg)(c)
	if c.envVars["FLOCI_OCI_SERVICES_OKE_READY_TIMEOUT_SECONDS"] != "0" {
		t.Fatal("explicit zero should be preserved")
	}
}
