package flocigcp

import (
	"io"
	"testing"
	"time"
)

func TestOptionalSettingsKeepExplicitZeroAndFalse(t *testing.T) {
	c := build(WithComputeConfig(ComputeConfig{Enabled: true}))
	if _, ok := c.envVars["FLOCI_GCP_SERVICES_COMPUTE_MOCK"]; ok {
		t.Fatal("partial config should leave emulator mock default")
	}
	cfg := DefaultComputeConfig()
	cfg.Mock = value(false)
	cfg.OperationDelayMs = value[int64](0)
	cfg.MetadataServerEnabled = value(false)
	c = build(WithComputeConfig(cfg))
	for key, want := range map[string]string{"MOCK": "false", "OPERATION_DELAY_MS": "0", "METADATA_SERVER_ENABLED": "false"} {
		if got := c.envVars["FLOCI_GCP_SERVICES_COMPUTE_"+key]; got != want {
			t.Errorf("%s=%q want %q", key, got, want)
		}
	}
	if !c.needsDockerSocket(c.envVars) {
		t.Fatal("unmocked Compute needs Docker socket")
	}
	cfg.Mock = value(true)
	WithComputeConfig(cfg)(c)
	for _, token := range []string{"BIGQUERY", "CLOUDRUN", "CLOUDSQL", "GKE", "KAFKA"} {
		c.envVars["FLOCI_GCP_SERVICES_"+token+"_ENABLED"] = "false"
	}
	if c.needsDockerSocket(c.envVars) {
		t.Fatal("mocked Compute must not require socket")
	}
}

func TestCloudRunDurationAndListSettings(t *testing.T) {
	cfg := DefaultCloudRunConfig()
	cfg.StartupTimeout = value(1500 * time.Millisecond)
	cfg.SecurityOpts = []string{"no-new-privileges:true", "label:disable"}
	c := build(WithCloudRunConfig(cfg))
	if got := c.envVars["FLOCI_GCP_SERVICES_CLOUDRUN_EXECUTION_STARTUP_TIMEOUT"]; got != "1500ms" {
		t.Fatal(got)
	}
	if got := c.envVars["FLOCI_GCP_SERVICES_CLOUDRUN_EXECUTION_SECURITY_OPTS"]; got != "no-new-privileges:true,label:disable" {
		t.Fatal(got)
	}
	WithCloudRunConfig(CloudRunConfig{})(c)
	if _, ok := c.envVars["FLOCI_GCP_SERVICES_CLOUDRUN_EXECUTION_STARTUP_TIMEOUT"]; ok {
		t.Fatal("disabled config retains duration")
	}
}

func TestComputeCatalogIsFreshPerRequestAndRemovedOnReplacement(t *testing.T) {
	cfg := DefaultComputeConfig()
	cfg.ImageCatalogPath = "/tmp/catalog.json"
	cfg.ImageCatalog = `{"images":[]}`
	c := build(WithComputeConfig(cfg))
	for range 2 {
		fs := c.request().Files
		if len(fs) != 1 {
			t.Fatal(fs)
		}
		b, err := io.ReadAll(fs[0].Reader)
		if err != nil || string(b) != cfg.ImageCatalog {
			t.Fatalf("%q %v", b, err)
		}
	}
	WithComputeConfig(DefaultComputeConfig())(c)
	if len(c.request().Files) != 0 {
		t.Fatal("old catalog retained")
	}
}

func TestServiceUsageEmptyListIsAnExplicitValue(t *testing.T) {
	c := build(WithServiceUsageConfig(ServiceUsageConfig{Enabled: true, DefaultEnabled: []string{}}))
	if value, ok := c.envVars["FLOCI_GCP_SERVICES_SERVICEUSAGE_DEFAULT_ENABLED"]; !ok || value != "" {
		t.Fatalf("empty list must be distinct from an omitted list: %v", c.envVars)
	}
	WithServiceUsageConfig(ServiceUsageConfig{Enabled: true})(c)
	if _, ok := c.envVars["FLOCI_GCP_SERVICES_SERVICEUSAGE_DEFAULT_ENABLED"]; ok {
		t.Fatal("nil replacement must remove earlier list")
	}
}
