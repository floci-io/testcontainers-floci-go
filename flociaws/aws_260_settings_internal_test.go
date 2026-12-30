package flociaws

import (
	"strings"
	"testing"
)

// The settings Java PR #600 added for Floci AWS 2.6.0, and the EMR on EKS service. Java emits
// each of them with its default while the service is enabled, so the Default*Config
// constructors carry the same defaults; partial literals leave them unset, like the other
// additive Go settings.

// aws260Keys are the settings added for Floci AWS 2.6.0, per service token.
var aws260Keys = map[string][]string{
	"CLOUDWATCHMETRICS": {"MAX_STORED_DATAPOINTS"},
	"DSQL":              {"BACKEND", "EXTERNAL_HOST", "EXTERNAL_PORT", "EXTERNAL_DATABASE", "EXTERNAL_USERNAME", "EXTERNAL_PASSWORD"},
	"DYNAMODB":          {"STREAM_SHARD_COUNT", "STREAM_SHARD_ROLLOVER_SECONDS", "STREAM_ITERATOR_EXPIRY_ENABLED", "STREAM_RETENTION_ENABLED", "STREAM_MAX_RECORDS", "TRANSACTION_CONFLICTS_ENABLED", "RANDOMIZE_ATTRIBUTE_ORDER"},
	"ECR":               {"LIFECYCLE_SWEEP_ENABLED", "LIFECYCLE_SWEEP_INTERVAL_SECONDS"},
	"ECS":               {"SHARED_TASK_NETWORK"},
	"EKS":               {"BLOCK_STORAGE_PROVISIONER_IMAGE", "BLOCK_STORAGE_HELPER_IMAGE", "VPC_POD_NETWORK", "VPC_POD_PREFIXES"},
	"ELASTICACHE":       {"SHELL_LESS_BACKEND", "SHELL_LESS_BACKEND_DBFILENAME"},
	"ELBV2":             {"ALB_ZONE_RULE"},
	"EMR":               {"PIG_ENABLED", "PIG_URLS", "PIG_SHA256", "TRINO_ENABLED", "TRINO_IMAGE", "TRINO_MEMORY_MB"},
	"EMRCONTAINERS":     {"JOB_RUN_DURATION_SECONDS", "RUNNER_MODE", "DOCKER_NETWORK", "IMAGE_TEMPLATE", "GATEWAY_IMAGE_TEMPLATE", "RECONCILE_CONTAINERS_ON_STARTUP"},
	"FIS":               {"INJECT_API_ANY_SERVICE"},
	"GLUE":              {"RUNNER_MODE", "IMAGE", "DOCKER_NETWORK"},
	"IAM":               {"SEED_DEPLOYER_ACCESS_KEY_ID", "PARTNER_PERMISSION_BOUNDARIES_PATH"},
	"RDS":               {"ADVERTISE_REQUESTED_PORT", "ENDPOINTS_IN_VPC"},
	"S3":                {"REGION_REDIRECT"},
}

// aws260Options configures every touched service through its public option, either with
// the Default*Config (on) or with the zero value (off, disabled).
func aws260Options(on bool) []Option {
	if !on {
		return []Option{
			WithCloudWatchMetricsConfig(CloudWatchMetricsConfig{}), WithDsqlConfig(DsqlConfig{}),
			WithDynamoDbConfig(DynamoDbConfig{}), WithEcrConfig(EcrConfig{}), WithEcsConfig(EcsConfig{}),
			WithEksConfig(EksConfig{}), WithElastiCacheConfig(ElastiCacheConfig{}), WithElbV2Config(ElbV2Config{}),
			WithEmrConfig(EmrConfig{}), WithEmrContainersConfig(EmrContainersConfig{}), WithFisConfig(FisConfig{}),
			WithGlueConfig(GlueConfig{}), WithIamConfig(IamConfig{}), WithRdsConfig(RdsConfig{}), WithS3Config(S3Config{}),
		}
	}
	return []Option{
		WithCloudWatchMetricsConfig(DefaultCloudWatchMetricsConfig()), WithDsqlConfig(DefaultDsqlConfig()),
		WithDynamoDbConfig(DefaultDynamoDbConfig()), WithEcrConfig(DefaultEcrConfig()), WithEcsConfig(DefaultEcsConfig()),
		WithEksConfig(DefaultEksConfig()), WithElastiCacheConfig(DefaultElastiCacheConfig()), WithElbV2Config(DefaultElbV2Config()),
		WithEmrConfig(DefaultEmrConfig()), WithEmrContainersConfig(DefaultEmrContainersConfig()), WithFisConfig(DefaultFisConfig()),
		WithGlueConfig(DefaultGlueConfig()), WithIamConfig(DefaultIamConfig()), WithRdsConfig(DefaultRdsConfig()), WithS3Config(DefaultS3Config()),
	}
}

// aws260JavaDefaults are the values Java emits by default; the other new keys (EXTERNAL_HOST,
// EXTERNAL_PASSWORD, the EMR on EKS and Glue Docker networks and image templates, the IAM
// partner boundaries path) Java leaves unset.
var aws260JavaDefaults = map[string]string{
	"FLOCI_SERVICES_CLOUDWATCHMETRICS_MAX_STORED_DATAPOINTS":       "100000",
	"FLOCI_SERVICES_DSQL_BACKEND":                                  "docker",
	"FLOCI_SERVICES_DSQL_EXTERNAL_PORT":                            "5432",
	"FLOCI_SERVICES_DSQL_EXTERNAL_DATABASE":                        "postgres",
	"FLOCI_SERVICES_DSQL_EXTERNAL_USERNAME":                        "postgres",
	"FLOCI_SERVICES_DYNAMODB_STREAM_SHARD_COUNT":                   "1",
	"FLOCI_SERVICES_DYNAMODB_STREAM_SHARD_ROLLOVER_SECONDS":        "0",
	"FLOCI_SERVICES_DYNAMODB_STREAM_ITERATOR_EXPIRY_ENABLED":       "false",
	"FLOCI_SERVICES_DYNAMODB_STREAM_RETENTION_ENABLED":             "false",
	"FLOCI_SERVICES_DYNAMODB_STREAM_MAX_RECORDS":                   "1000",
	"FLOCI_SERVICES_DYNAMODB_TRANSACTION_CONFLICTS_ENABLED":        "false",
	"FLOCI_SERVICES_DYNAMODB_RANDOMIZE_ATTRIBUTE_ORDER":            "true",
	"FLOCI_SERVICES_ECR_LIFECYCLE_SWEEP_ENABLED":                   "true",
	"FLOCI_SERVICES_ECR_LIFECYCLE_SWEEP_INTERVAL_SECONDS":          "60",
	"FLOCI_SERVICES_ECS_SHARED_TASK_NETWORK":                       "false",
	"FLOCI_SERVICES_EKS_BLOCK_STORAGE_PROVISIONER_IMAGE":           "rancher/local-path-provisioner:v0.0.35",
	"FLOCI_SERVICES_EKS_BLOCK_STORAGE_HELPER_IMAGE":                "rancher/mirrored-library-busybox:1.37.0",
	"FLOCI_SERVICES_EKS_VPC_POD_NETWORK":                           "false",
	"FLOCI_SERVICES_EKS_VPC_POD_PREFIXES":                          "2",
	"FLOCI_SERVICES_ELASTICACHE_SHELL_LESS_BACKEND":                "false",
	"FLOCI_SERVICES_ELASTICACHE_SHELL_LESS_BACKEND_DBFILENAME":     "dump.rdb",
	"FLOCI_SERVICES_ELBV2_ALB_ZONE_RULE":                           "aws",
	"FLOCI_SERVICES_EMR_PIG_ENABLED":                               "false",
	"FLOCI_SERVICES_EMR_PIG_URLS":                                  "https://dlcdn.apache.org/pig/pig-0.18.0/pig-0.18.0.tar.gz,https://archive.apache.org/dist/pig/pig-0.18.0/pig-0.18.0.tar.gz",
	"FLOCI_SERVICES_EMR_PIG_SHA256":                                "6845adb936a3c3bcc71451765953cae4103e410ba2f6c5a47cc9becade0a434a",
	"FLOCI_SERVICES_EMR_TRINO_ENABLED":                             "false",
	"FLOCI_SERVICES_EMR_TRINO_IMAGE":                               "trinodb/trino:%s",
	"FLOCI_SERVICES_EMR_TRINO_MEMORY_MB":                           "2048",
	"FLOCI_SERVICES_EMRCONTAINERS_ENABLED":                         "true",
	"FLOCI_SERVICES_EMRCONTAINERS_JOB_RUN_DURATION_SECONDS":        "0",
	"FLOCI_SERVICES_EMRCONTAINERS_RUNNER_MODE":                     "immediate",
	"FLOCI_SERVICES_EMRCONTAINERS_RECONCILE_CONTAINERS_ON_STARTUP": "true",
	"FLOCI_SERVICES_FIS_INJECT_API_ANY_SERVICE":                    "false",
	"FLOCI_SERVICES_GLUE_RUNNER_MODE":                              "immediate",
	"FLOCI_SERVICES_GLUE_IMAGE":                                    "public.ecr.aws/glue/aws-glue-libs:5",
	"FLOCI_SERVICES_IAM_SEED_DEPLOYER_ACCESS_KEY_ID":               "floci",
	"FLOCI_SERVICES_RDS_ADVERTISE_REQUESTED_PORT":                  "false",
	"FLOCI_SERVICES_RDS_ENDPOINTS_IN_VPC":                          "false",
	"FLOCI_SERVICES_S3_REGION_REDIRECT":                            "true",
}

func TestAWS260DefaultsMatchJava(t *testing.T) {
	for _, c := range []*FlociContainer{newBuilder(), aws260Builder(aws260Options(true)...)} {
		for token, settings := range aws260Keys {
			for _, setting := range settings {
				key := "FLOCI_SERVICES_" + token + "_" + setting
				want, emitted := aws260JavaDefaults[key]
				got, set := c.envVars[key]
				if set != emitted || got != want {
					t.Errorf("%s=%q (set %v), want %q (set %v)", key, got, set, want, emitted)
				}
			}
		}
		if got := c.envVars["FLOCI_SERVICES_EMRCONTAINERS_ENABLED"]; got != "true" {
			t.Errorf("EMR on EKS enabled=%q", got)
		}
	}
}

func TestAWS260SettingsReachTheirKeys(t *testing.T) {
	cw := DefaultCloudWatchMetricsConfig()
	cw.MaxStoredDatapoints = value(0)
	dsql := DefaultDsqlConfig()
	dsql.Backend = DsqlBackendExternal
	dsql.ExternalHost = "pg.example"
	dsql.ExternalPort = value(6543)
	dsql.ExternalDatabase = "maint"
	dsql.ExternalUsername = "admin"
	dsql.ExternalPassword = "s3cret"
	ddb := DefaultDynamoDbConfig()
	ddb.StreamShardCount = value(4)
	ddb.StreamShardRolloverSeconds = value[int64](3600)
	ddb.StreamIteratorExpiryEnabled = value(true)
	ddb.StreamRetentionEnabled = value(true)
	ddb.StreamMaxRecords = value(5000)
	ddb.TransactionConflictsEnabled = value(true)
	ddb.RandomizeAttributeOrder = value(false)
	ecr := DefaultEcrConfig()
	ecr.LifecycleSweepEnabled = value(false)
	ecr.LifecycleSweepIntervalSeconds = value[int64](5)
	ecs := DefaultEcsConfig()
	ecs.SharedTaskNetwork = value(true)
	eks := DefaultEksConfig()
	eks.BlockStorageProvisionerImage = "example.test/provisioner:1"
	eks.BlockStorageHelperImage = "example.test/busybox:1"
	eks.VpcPodNetwork = value(true)
	eks.VpcPodPrefixes = value(16)
	cache := DefaultElastiCacheConfig()
	cache.ShellLessBackend = value(true)
	cache.ShellLessBackendDbfilename = "valkey.rdb"
	elb := DefaultElbV2Config()
	elb.AlbZoneRule = ElbV2AlbZoneRuleAllowSingleZone
	emr := DefaultEmrConfig()
	emr.PigEnabled = value(true)
	emr.PigUrls = []string{"https://mirror.example/pig.tar.gz"}
	emr.PigSha256 = "abc123"
	emr.TrinoEnabled = value(true)
	emr.TrinoImage = "example.test/trino:470"
	emr.TrinoMemoryMb = value(4096)
	emrc := EmrContainersConfig{Enabled: true,
		JobRunDurationSeconds:        value(5),
		RunnerMode:                   "docker",
		DockerNetwork:                "jobs",
		ImageTemplate:                "registry.internal/emr-on-eks/spark/%s",
		GatewayImageTemplate:         "registry.internal/emr-on-eks/notebook-spark/%s",
		ReconcileContainersOnStartup: value(false),
	}
	fis := DefaultFisConfig()
	fis.InjectApiAnyService = value(true)
	glue := DefaultGlueConfig()
	glue.RunnerMode = "docker"
	glue.Image = "example.test/glue:5"
	glue.DockerNetwork = "glue-net"
	iam := DefaultIamConfig()
	iam.SeedDeployerAccessKeyId = "AKIAFLOCIDEPLOYER01"
	iam.PartnerPermissionBoundariesPath = "/opt/floci/boundaries.json"
	rds := DefaultRdsConfig()
	rds.AdvertiseRequestedPort = value(true)
	rds.EndpointsInVpc = value(true)
	s3 := DefaultS3Config()
	s3.RegionRedirect = value(false)

	c := aws260Builder(
		WithCloudWatchMetricsConfig(cw), WithDsqlConfig(dsql), WithDynamoDbConfig(ddb), WithEcrConfig(ecr),
		WithEcsConfig(ecs), WithEksConfig(eks), WithElastiCacheConfig(cache), WithElbV2Config(elb), WithEmrConfig(emr),
		WithEmrContainersConfig(emrc), WithFisConfig(fis), WithGlueConfig(glue), WithIamConfig(iam), WithRdsConfig(rds),
		WithS3Config(s3),
	)
	want := map[string]string{
		"FLOCI_SERVICES_CLOUDWATCHMETRICS_MAX_STORED_DATAPOINTS":       "0",
		"FLOCI_SERVICES_DSQL_BACKEND":                                  "external",
		"FLOCI_SERVICES_DSQL_EXTERNAL_HOST":                            "pg.example",
		"FLOCI_SERVICES_DSQL_EXTERNAL_PORT":                            "6543",
		"FLOCI_SERVICES_DSQL_EXTERNAL_DATABASE":                        "maint",
		"FLOCI_SERVICES_DSQL_EXTERNAL_USERNAME":                        "admin",
		"FLOCI_SERVICES_DSQL_EXTERNAL_PASSWORD":                        "s3cret",
		"FLOCI_SERVICES_DYNAMODB_STREAM_SHARD_COUNT":                   "4",
		"FLOCI_SERVICES_DYNAMODB_STREAM_SHARD_ROLLOVER_SECONDS":        "3600",
		"FLOCI_SERVICES_DYNAMODB_STREAM_ITERATOR_EXPIRY_ENABLED":       "true",
		"FLOCI_SERVICES_DYNAMODB_STREAM_RETENTION_ENABLED":             "true",
		"FLOCI_SERVICES_DYNAMODB_STREAM_MAX_RECORDS":                   "5000",
		"FLOCI_SERVICES_DYNAMODB_TRANSACTION_CONFLICTS_ENABLED":        "true",
		"FLOCI_SERVICES_DYNAMODB_RANDOMIZE_ATTRIBUTE_ORDER":            "false",
		"FLOCI_SERVICES_ECR_LIFECYCLE_SWEEP_ENABLED":                   "false",
		"FLOCI_SERVICES_ECR_LIFECYCLE_SWEEP_INTERVAL_SECONDS":          "5",
		"FLOCI_SERVICES_ECS_SHARED_TASK_NETWORK":                       "true",
		"FLOCI_SERVICES_EKS_BLOCK_STORAGE_PROVISIONER_IMAGE":           "example.test/provisioner:1",
		"FLOCI_SERVICES_EKS_BLOCK_STORAGE_HELPER_IMAGE":                "example.test/busybox:1",
		"FLOCI_SERVICES_EKS_VPC_POD_NETWORK":                           "true",
		"FLOCI_SERVICES_EKS_VPC_POD_PREFIXES":                          "16",
		"FLOCI_SERVICES_ELASTICACHE_SHELL_LESS_BACKEND":                "true",
		"FLOCI_SERVICES_ELASTICACHE_SHELL_LESS_BACKEND_DBFILENAME":     "valkey.rdb",
		"FLOCI_SERVICES_ELBV2_ALB_ZONE_RULE":                           "allow-single-zone",
		"FLOCI_SERVICES_EMR_PIG_ENABLED":                               "true",
		"FLOCI_SERVICES_EMR_PIG_URLS":                                  "https://mirror.example/pig.tar.gz",
		"FLOCI_SERVICES_EMR_PIG_SHA256":                                "abc123",
		"FLOCI_SERVICES_EMR_TRINO_ENABLED":                             "true",
		"FLOCI_SERVICES_EMR_TRINO_IMAGE":                               "example.test/trino:470",
		"FLOCI_SERVICES_EMR_TRINO_MEMORY_MB":                           "4096",
		"FLOCI_SERVICES_EMRCONTAINERS_ENABLED":                         "true",
		"FLOCI_SERVICES_EMRCONTAINERS_JOB_RUN_DURATION_SECONDS":        "5",
		"FLOCI_SERVICES_EMRCONTAINERS_RUNNER_MODE":                     "docker",
		"FLOCI_SERVICES_EMRCONTAINERS_DOCKER_NETWORK":                  "jobs",
		"FLOCI_SERVICES_EMRCONTAINERS_IMAGE_TEMPLATE":                  "registry.internal/emr-on-eks/spark/%s",
		"FLOCI_SERVICES_EMRCONTAINERS_GATEWAY_IMAGE_TEMPLATE":          "registry.internal/emr-on-eks/notebook-spark/%s",
		"FLOCI_SERVICES_EMRCONTAINERS_RECONCILE_CONTAINERS_ON_STARTUP": "false",
		"FLOCI_SERVICES_FIS_INJECT_API_ANY_SERVICE":                    "true",
		"FLOCI_SERVICES_GLUE_RUNNER_MODE":                              "docker",
		"FLOCI_SERVICES_GLUE_IMAGE":                                    "example.test/glue:5",
		"FLOCI_SERVICES_GLUE_DOCKER_NETWORK":                           "glue-net",
		"FLOCI_SERVICES_IAM_SEED_DEPLOYER_ACCESS_KEY_ID":               "AKIAFLOCIDEPLOYER01",
		"FLOCI_SERVICES_IAM_PARTNER_PERMISSION_BOUNDARIES_PATH":        "/opt/floci/boundaries.json",
		"FLOCI_SERVICES_RDS_ADVERTISE_REQUESTED_PORT":                  "true",
		"FLOCI_SERVICES_RDS_ENDPOINTS_IN_VPC":                          "true",
		"FLOCI_SERVICES_S3_REGION_REDIRECT":                            "false",
	}
	for key, value := range want {
		if got := c.envVars[key]; got != value {
			t.Errorf("%s=%q want %q", key, got, value)
		}
	}
}

func TestAWS260DisabledServicesEmitOnlyTheirSwitch(t *testing.T) {
	c := aws260Builder(aws260Options(true)...)
	for _, opt := range aws260Options(false) {
		opt(c)
	}
	c.applyAllConfigs()
	for token, settings := range aws260Keys {
		if got := c.envVars["FLOCI_SERVICES_"+token+"_ENABLED"]; got != "false" {
			t.Errorf("%s enabled=%q", token, got)
		}
		for _, setting := range settings {
			if key := "FLOCI_SERVICES_" + token + "_" + setting; c.envVars[key] != "" {
				t.Errorf("disabled %s retains %s=%q", token, key, c.envVars[key])
			}
		}
	}
	// Setting the zero value of a new service clears what an earlier call set.
	for key := range c.envVars {
		if strings.HasPrefix(key, "FLOCI_SERVICES_EMRCONTAINERS_") && key != "FLOCI_SERVICES_EMRCONTAINERS_ENABLED" {
			t.Errorf("disabled EMR on EKS retains %s", key)
		}
	}
}

func TestAWS260PartialLiteralsKeepEmulatorDefaults(t *testing.T) {
	c := aws260Builder(
		WithCloudWatchMetricsConfig(CloudWatchMetricsConfig{Enabled: true}), WithDsqlConfig(DsqlConfig{Enabled: true}),
		WithDynamoDbConfig(DynamoDbConfig{Enabled: true}), WithEcrConfig(EcrConfig{Enabled: true}),
		WithEcsConfig(EcsConfig{Enabled: true}), WithEksConfig(EksConfig{Enabled: true}),
		WithElastiCacheConfig(ElastiCacheConfig{Enabled: true}), WithElbV2Config(ElbV2Config{Enabled: true}),
		WithEmrConfig(EmrConfig{Enabled: true}), WithEmrContainersConfig(EmrContainersConfig{Enabled: true}),
		WithFisConfig(FisConfig{Enabled: true}), WithGlueConfig(GlueConfig{Enabled: true}),
		WithIamConfig(IamConfig{Enabled: true}), WithRdsConfig(RdsConfig{Enabled: true}), WithS3Config(S3Config{Enabled: true}),
	)
	for token, settings := range aws260Keys {
		for _, setting := range settings {
			if key := "FLOCI_SERVICES_" + token + "_" + setting; c.envVars[key] != "" {
				t.Errorf("unset %s emitted %q", key, c.envVars[key])
			}
		}
	}
	// Explicit zero values are still sent.
	cfg := EmrContainersConfig{Enabled: true, JobRunDurationSeconds: value(0), ReconcileContainersOnStartup: value(false)}
	c.WithEmrContainersConfig(cfg)
	if c.envVars["FLOCI_SERVICES_EMRCONTAINERS_JOB_RUN_DURATION_SECONDS"] != "0" ||
		c.envVars["FLOCI_SERVICES_EMRCONTAINERS_RECONCILE_CONTAINERS_ON_STARTUP"] != "false" {
		t.Fatal("explicit zero values lost")
	}
}

func TestAWS260SocketPolicies(t *testing.T) {
	tests := []struct {
		name  string
		apply func(*FlociContainer)
		want  bool
	}{
		{"emr on eks immediate", func(c *FlociContainer) { c.WithEmrContainersConfig(DefaultEmrContainersConfig()) }, false},
		{"emr on eks docker", func(c *FlociContainer) {
			c.WithEmrContainersConfig(EmrContainersConfig{Enabled: true, RunnerMode: "docker"})
		}, true},
		{"emr on eks uppercase docker", func(c *FlociContainer) {
			c.WithEmrContainersConfig(EmrContainersConfig{Enabled: true, RunnerMode: "DOCKER"})
		}, true},
		{"emr on eks docker but disabled", func(c *FlociContainer) {
			c.WithEmrContainersConfig(EmrContainersConfig{RunnerMode: "docker"})
		}, false},
		{"glue immediate", func(c *FlociContainer) { c.WithGlueConfig(DefaultGlueConfig()) }, false},
		{"glue docker", func(c *FlociContainer) { c.WithGlueConfig(GlueConfig{Enabled: true, RunnerMode: "docker"}) }, true},
		{"glue docker but disabled", func(c *FlociContainer) { c.WithGlueConfig(GlueConfig{RunnerMode: "docker"}) }, false},
		{"dsql docker backend", func(c *FlociContainer) { c.WithDsqlConfig(DefaultDsqlConfig()) }, true},
		{"dsql unset backend", func(c *FlociContainer) { c.WithDsqlConfig(DsqlConfig{Enabled: true}) }, true},
		{"dsql external backend", func(c *FlociContainer) {
			cfg := DefaultDsqlConfig()
			cfg.Backend = DsqlBackendExternal
			cfg.ExternalHost = "pg.example"
			c.WithDsqlConfig(cfg)
		}, false},
		{"dsql docker backend mocked", func(c *FlociContainer) {
			cfg := DefaultDsqlConfig()
			cfg.Mock = true
			c.WithDsqlConfig(cfg)
		}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newBuilder()
			disableSocketServices(c)
			tt.apply(c)
			if got := c.needsDockerSocket(c.envVars); got != tt.want {
				t.Fatalf("socket=%v want %v", got, tt.want)
			}
		})
	}
}

func aws260Builder(opts ...Option) *FlociContainer {
	c := newBuilder()
	for _, opt := range opts {
		opt(c)
	}
	return c
}
