package flociaws

import "testing"

func TestServiceKeysUseEmulatorConfigurationNames(t *testing.T) {
	c := NewFlociContainer()
	c.WithCloudWatchLogsConfig(CloudWatchLogsConfig{Enabled: false, MaxEventsPerQuery: 17})
	c.WithCloudWatchMetricsConfig(CloudWatchMetricsConfig{Enabled: false})
	c.WithSecretsManagerConfig(SecretsManagerConfig{Enabled: false, DefaultRecoveryWindowDays: 3})
	c.WithResourceGroupsTaggingConfig(ResourceGroupsTaggingConfig{Enabled: false})
	for _, key := range []string{"CLOUDWATCHLOGS", "CLOUDWATCHMETRICS", "SECRETSMANAGER", "TAGGING"} {
		if got := c.envVars["FLOCI_SERVICES_"+key+"_ENABLED"]; got != "false" {
			t.Errorf("%s enabled=%q", key, got)
		}
	}
	for _, bad := range []string{"CLOUDWATCH_LOGS", "CLOUDWATCH_METRICS", "SECRETS_MANAGER", "RESOURCEGROUPSTAGGING", "SES_V2"} {
		if _, ok := c.envVars["FLOCI_SERVICES_"+bad+"_ENABLED"]; ok {
			t.Errorf("unknown emulator key %s", bad)
		}
	}
	if got := c.envVars["FLOCI_SERVICES_CLOUDWATCHLOGS_MAX_EVENTS_PER_QUERY"]; got != "17" {
		t.Errorf("query limit=%q", got)
	}
	if got := c.envVars["FLOCI_SERVICES_SECRETSMANAGER_DEFAULT_RECOVERY_WINDOW_DAYS"]; got != "3" {
		t.Errorf("recovery window=%q", got)
	}
}

func TestSESVersionConfigsShareOneEmulatorSwitch(t *testing.T) {
	c := NewFlociContainer()
	c.WithSesConfig(SesConfig{Enabled: true})
	c.WithSesV2Config(SesV2Config{Enabled: false})
	if c.envVars["FLOCI_SERVICES_SES_ENABLED"] != "false" {
		t.Fatal("SES V2 should control the shared SES switch")
	}
	c.WithSesConfig(SesConfig{Enabled: true})
	if c.envVars["FLOCI_SERVICES_SES_ENABLED"] != "true" {
		t.Fatal("the last shared SES config should win")
	}
}

func TestAthenaImageUsesSharedDuckConfigurationOnlyWhenExplicit(t *testing.T) {
	c := newBuilder()
	if _, set := c.envVars["FLOCI_SERVICES_DUCK_DEFAULT_IMAGE"]; set {
		t.Fatal("default Athena should leave the emulator's Duck image unchanged")
	}
	cfg := DefaultAthenaConfig()
	cfg.DefaultImage = "example.test/duck:custom"
	c.WithAthenaConfig(cfg)
	if c.envVars["FLOCI_SERVICES_DUCK_DEFAULT_IMAGE"] != cfg.DefaultImage {
		t.Fatal("explicit image does not reach Duck backend")
	}
	c.WithAthenaConfig(DefaultAthenaConfig())
	if _, set := c.envVars["FLOCI_SERVICES_DUCK_DEFAULT_IMAGE"]; set {
		t.Fatal("old generated image retained")
	}
}
