package flociaws

import (
	"strconv"
	"strings"
)

// BatchConfig configures BATCH. Use DefaultBatchConfig for reference defaults.
type BatchConfig struct {
	Enabled       bool
	RunnerMode    string
	DockerNetwork string
}

func DefaultBatchConfig() BatchConfig { return BatchConfig{Enabled: true, RunnerMode: "immediate"} }

func (c BatchConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_BATCH_ENABLED", boolStr(c.Enabled))
	delete(t.envVars, "FLOCI_SERVICES_BATCH_RUNNER_MODE")
	if c.Enabled && c.RunnerMode != "" {
		t.withEnv("FLOCI_SERVICES_BATCH_RUNNER_MODE", c.RunnerMode)
	}
	delete(t.envVars, "FLOCI_SERVICES_BATCH_DOCKER_NETWORK")
	if c.Enabled && c.DockerNetwork != "" {
		t.withEnv("FLOCI_SERVICES_BATCH_DOCKER_NETWORK", c.DockerNetwork)
	}

}

// WithBatchConfig applies BATCH configuration.
func (c *FlociContainer) WithBatchConfig(cfg BatchConfig) *FlociContainer {
	c.batchConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// CloudFrontConfig configures CLOUDFRONT. Use DefaultCloudFrontConfig for reference defaults.
type CloudFrontConfig struct {
	Enabled                   bool
	DomainSuffix              string
	AllowedPrivateOriginHosts []string
}

func DefaultCloudFrontConfig() CloudFrontConfig { return CloudFrontConfig{Enabled: true} }

func (c CloudFrontConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_CLOUDFRONT_ENABLED", boolStr(c.Enabled))
	delete(t.envVars, "FLOCI_SERVICES_CLOUDFRONT_DOMAIN_SUFFIX")
	if c.Enabled && c.DomainSuffix != "" {
		t.withEnv("FLOCI_SERVICES_CLOUDFRONT_DOMAIN_SUFFIX", c.DomainSuffix)
	}
	delete(t.envVars, "FLOCI_SERVICES_CLOUDFRONT_ALLOWED_PRIVATE_ORIGIN_HOSTS")
	if c.Enabled && strings.Join(c.AllowedPrivateOriginHosts, ",") != "" {
		t.withEnv("FLOCI_SERVICES_CLOUDFRONT_ALLOWED_PRIVATE_ORIGIN_HOSTS", strings.Join(c.AllowedPrivateOriginHosts, ","))
	}
	if c.Enabled && c.AllowedPrivateOriginHosts != nil {
		t.withEnv("FLOCI_SERVICES_CLOUDFRONT_ALLOWED_PRIVATE_ORIGIN_HOSTS", strings.Join(c.AllowedPrivateOriginHosts, ","))
	}
}

// WithCloudFrontConfig applies CLOUDFRONT configuration.
func (c *FlociContainer) WithCloudFrontConfig(cfg CloudFrontConfig) *FlociContainer {
	c.cloudFrontConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// AmazonMqConfig configures AMAZONMQ. Use DefaultAmazonMqConfig for reference defaults.
type AmazonMqConfig struct {
	Enabled               bool
	Mock                  bool
	DefaultImage          string
	AmqpHostPortBase      int
	AmqpHostPortsCount    int
	ConsoleHostPortBase   int
	ConsoleHostPortsCount int
}

func DefaultAmazonMqConfig() AmazonMqConfig {
	return AmazonMqConfig{Enabled: true, DefaultImage: "rabbitmq:3-management", AmqpHostPortBase: 5672, AmqpHostPortsCount: 10, ConsoleHostPortBase: 15672, ConsoleHostPortsCount: 10}
}

func (c AmazonMqConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_AMAZONMQ_ENABLED", boolStr(c.Enabled))
	delete(t.envVars, "FLOCI_SERVICES_AMAZONMQ_MOCK")
	if c.Enabled && boolStr(c.Mock) != "" {
		t.withEnv("FLOCI_SERVICES_AMAZONMQ_MOCK", boolStr(c.Mock))
	}
	delete(t.envVars, "FLOCI_SERVICES_AMAZONMQ_DEFAULT_IMAGE")
	if c.Enabled && c.DefaultImage != "" {
		t.withEnv("FLOCI_SERVICES_AMAZONMQ_DEFAULT_IMAGE", c.DefaultImage)
	}
	delete(t.envVars, "FLOCI_SERVICES_AMAZONMQ_AMQP_HOST_PORT_BASE")
	if c.Enabled && strconv.Itoa(c.AmqpHostPortBase) != "" {
		t.withEnv("FLOCI_SERVICES_AMAZONMQ_AMQP_HOST_PORT_BASE", strconv.Itoa(c.AmqpHostPortBase))
	}
	delete(t.envVars, "FLOCI_SERVICES_AMAZONMQ_AMQP_HOST_PORT_MAX")
	if c.Enabled && strconv.Itoa(c.AmqpHostPortBase+c.AmqpHostPortsCount-1) != "" {
		t.withEnv("FLOCI_SERVICES_AMAZONMQ_AMQP_HOST_PORT_MAX", strconv.Itoa(c.AmqpHostPortBase+c.AmqpHostPortsCount-1))
	}
	delete(t.envVars, "FLOCI_SERVICES_AMAZONMQ_CONSOLE_HOST_PORT_BASE")
	if c.Enabled && strconv.Itoa(c.ConsoleHostPortBase) != "" {
		t.withEnv("FLOCI_SERVICES_AMAZONMQ_CONSOLE_HOST_PORT_BASE", strconv.Itoa(c.ConsoleHostPortBase))
	}
	delete(t.envVars, "FLOCI_SERVICES_AMAZONMQ_CONSOLE_HOST_PORT_MAX")
	if c.Enabled && strconv.Itoa(c.ConsoleHostPortBase+c.ConsoleHostPortsCount-1) != "" {
		t.withEnv("FLOCI_SERVICES_AMAZONMQ_CONSOLE_HOST_PORT_MAX", strconv.Itoa(c.ConsoleHostPortBase+c.ConsoleHostPortsCount-1))
	}

}

// WithAmazonMqConfig applies AMAZONMQ configuration.
func (c *FlociContainer) WithAmazonMqConfig(cfg AmazonMqConfig) *FlociContainer {
	c.amazonMqConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// KinesisAnalyticsConfig configures KINESIS_ANALYTICS. Use DefaultKinesisAnalyticsConfig for reference defaults.
type KinesisAnalyticsConfig struct {
	Enabled      bool
	Mock         bool
	DefaultImage string
}

func DefaultKinesisAnalyticsConfig() KinesisAnalyticsConfig {
	return KinesisAnalyticsConfig{Enabled: true}
}

func (c KinesisAnalyticsConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_KINESIS_ANALYTICS_ENABLED", boolStr(c.Enabled))
	delete(t.envVars, "FLOCI_SERVICES_KINESIS_ANALYTICS_MOCK")
	if c.Enabled && boolStr(c.Mock) != "" {
		t.withEnv("FLOCI_SERVICES_KINESIS_ANALYTICS_MOCK", boolStr(c.Mock))
	}
	delete(t.envVars, "FLOCI_SERVICES_KINESIS_ANALYTICS_DEFAULT_IMAGE")
	if c.Enabled && c.DefaultImage != "" {
		t.withEnv("FLOCI_SERVICES_KINESIS_ANALYTICS_DEFAULT_IMAGE", c.DefaultImage)
	}

}

// WithKinesisAnalyticsConfig applies KINESIS_ANALYTICS configuration.
func (c *FlociContainer) WithKinesisAnalyticsConfig(cfg KinesisAnalyticsConfig) *FlociContainer {
	c.kinesisAnalyticsConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// RedshiftServerlessConfig configures REDSHIFT_SERVERLESS. Use DefaultRedshiftServerlessConfig for reference defaults.
type RedshiftServerlessConfig struct {
	Enabled                                bool
	SnapshotExpirationEnabled              bool
	SnapshotExpirationSweepIntervalSeconds int
	SnapshotCopyEnabled                    bool
	SnapshotCopySweepIntervalSeconds       int
	ScheduledActionsEnabled                bool
	ScheduledActionSweepIntervalSeconds    int
}

func DefaultRedshiftServerlessConfig() RedshiftServerlessConfig {
	return RedshiftServerlessConfig{Enabled: true, SnapshotExpirationEnabled: true, SnapshotExpirationSweepIntervalSeconds: 60, SnapshotCopyEnabled: true, SnapshotCopySweepIntervalSeconds: 60, ScheduledActionsEnabled: true, ScheduledActionSweepIntervalSeconds: 60}
}

func (c RedshiftServerlessConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_REDSHIFT_SERVERLESS_ENABLED", boolStr(c.Enabled))
	delete(t.envVars, "FLOCI_SERVICES_REDSHIFT_SERVERLESS_SNAPSHOT_EXPIRATION_ENABLED")
	if c.Enabled && boolStr(c.SnapshotExpirationEnabled) != "" {
		t.withEnv("FLOCI_SERVICES_REDSHIFT_SERVERLESS_SNAPSHOT_EXPIRATION_ENABLED", boolStr(c.SnapshotExpirationEnabled))
	}
	delete(t.envVars, "FLOCI_SERVICES_REDSHIFT_SERVERLESS_SNAPSHOT_EXPIRATION_SWEEP_INTERVAL_SECONDS")
	if c.Enabled && strconv.Itoa(c.SnapshotExpirationSweepIntervalSeconds) != "" {
		t.withEnv("FLOCI_SERVICES_REDSHIFT_SERVERLESS_SNAPSHOT_EXPIRATION_SWEEP_INTERVAL_SECONDS", strconv.Itoa(c.SnapshotExpirationSweepIntervalSeconds))
	}
	delete(t.envVars, "FLOCI_SERVICES_REDSHIFT_SERVERLESS_SNAPSHOT_COPY_ENABLED")
	if c.Enabled && boolStr(c.SnapshotCopyEnabled) != "" {
		t.withEnv("FLOCI_SERVICES_REDSHIFT_SERVERLESS_SNAPSHOT_COPY_ENABLED", boolStr(c.SnapshotCopyEnabled))
	}
	delete(t.envVars, "FLOCI_SERVICES_REDSHIFT_SERVERLESS_SNAPSHOT_COPY_SWEEP_INTERVAL_SECONDS")
	if c.Enabled && strconv.Itoa(c.SnapshotCopySweepIntervalSeconds) != "" {
		t.withEnv("FLOCI_SERVICES_REDSHIFT_SERVERLESS_SNAPSHOT_COPY_SWEEP_INTERVAL_SECONDS", strconv.Itoa(c.SnapshotCopySweepIntervalSeconds))
	}
	delete(t.envVars, "FLOCI_SERVICES_REDSHIFT_SERVERLESS_SCHEDULED_ACTIONS_ENABLED")
	if c.Enabled && boolStr(c.ScheduledActionsEnabled) != "" {
		t.withEnv("FLOCI_SERVICES_REDSHIFT_SERVERLESS_SCHEDULED_ACTIONS_ENABLED", boolStr(c.ScheduledActionsEnabled))
	}
	delete(t.envVars, "FLOCI_SERVICES_REDSHIFT_SERVERLESS_SCHEDULED_ACTION_SWEEP_INTERVAL_SECONDS")
	if c.Enabled && strconv.Itoa(c.ScheduledActionSweepIntervalSeconds) != "" {
		t.withEnv("FLOCI_SERVICES_REDSHIFT_SERVERLESS_SCHEDULED_ACTION_SWEEP_INTERVAL_SECONDS", strconv.Itoa(c.ScheduledActionSweepIntervalSeconds))
	}

}

// WithRedshiftServerlessConfig applies REDSHIFT_SERVERLESS configuration.
func (c *FlociContainer) WithRedshiftServerlessConfig(cfg RedshiftServerlessConfig) *FlociContainer {
	c.redshiftServerlessConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// ServiceQuotasConfig configures SERVICEQUOTAS. Use DefaultServiceQuotasConfig for reference defaults.
type ServiceQuotasConfig struct {
	Enabled               bool
	StandardOnDemandVcpus int
}

func DefaultServiceQuotasConfig() ServiceQuotasConfig {
	return ServiceQuotasConfig{Enabled: true, StandardOnDemandVcpus: 5}
}

func (c ServiceQuotasConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_SERVICEQUOTAS_ENABLED", boolStr(c.Enabled))
	delete(t.envVars, "FLOCI_SERVICES_SERVICEQUOTAS_STANDARD_ON_DEMAND_VCPUS")
	if c.Enabled && strconv.Itoa(c.StandardOnDemandVcpus) != "" {
		t.withEnv("FLOCI_SERVICES_SERVICEQUOTAS_STANDARD_ON_DEMAND_VCPUS", strconv.Itoa(c.StandardOnDemandVcpus))
	}

}

// WithServiceQuotasConfig applies SERVICEQUOTAS configuration.
func (c *FlociContainer) WithServiceQuotasConfig(cfg ServiceQuotasConfig) *FlociContainer {
	c.serviceQuotasConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// MwaaConfig configures MWAA. Use DefaultMwaaConfig for reference defaults.
type MwaaConfig struct {
	Enabled                bool
	Mock                   bool
	DefaultPostgresImage   string
	SupportedVersions      []string
	DefaultVersion         string
	ProxyBasePort          int
	ProxyPortsCount        int
	DataPath               string
	DockerNetwork          string
	DagSyncIntervalSeconds int
	InstallRequirements    bool
}

func DefaultMwaaConfig() MwaaConfig {
	return MwaaConfig{Enabled: true, DefaultPostgresImage: "postgres:16-alpine", DefaultVersion: "2.10.5", ProxyBasePort: 8700, ProxyPortsCount: 10, DataPath: "./data/mwaa", DagSyncIntervalSeconds: 30, InstallRequirements: true}
}

func (c MwaaConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_MWAA_ENABLED", boolStr(c.Enabled))
	delete(t.envVars, "FLOCI_SERVICES_MWAA_MOCK")
	if c.Enabled && boolStr(c.Mock) != "" {
		t.withEnv("FLOCI_SERVICES_MWAA_MOCK", boolStr(c.Mock))
	}
	delete(t.envVars, "FLOCI_SERVICES_MWAA_DEFAULT_POSTGRES_IMAGE")
	if c.Enabled && c.DefaultPostgresImage != "" {
		t.withEnv("FLOCI_SERVICES_MWAA_DEFAULT_POSTGRES_IMAGE", c.DefaultPostgresImage)
	}
	delete(t.envVars, "FLOCI_SERVICES_MWAA_DEFAULT_VERSION")
	if c.Enabled && c.DefaultVersion != "" {
		t.withEnv("FLOCI_SERVICES_MWAA_DEFAULT_VERSION", c.DefaultVersion)
	}
	delete(t.envVars, "FLOCI_SERVICES_MWAA_PROXY_BASE_PORT")
	if c.Enabled && strconv.Itoa(c.ProxyBasePort) != "" {
		t.withEnv("FLOCI_SERVICES_MWAA_PROXY_BASE_PORT", strconv.Itoa(c.ProxyBasePort))
	}
	delete(t.envVars, "FLOCI_SERVICES_MWAA_PROXY_MAX_PORT")
	if c.Enabled && strconv.Itoa(c.ProxyBasePort+c.ProxyPortsCount-1) != "" {
		t.withEnv("FLOCI_SERVICES_MWAA_PROXY_MAX_PORT", strconv.Itoa(c.ProxyBasePort+c.ProxyPortsCount-1))
	}
	delete(t.envVars, "FLOCI_SERVICES_MWAA_DATA_PATH")
	if c.Enabled && c.DataPath != "" {
		t.withEnv("FLOCI_SERVICES_MWAA_DATA_PATH", c.DataPath)
	}
	delete(t.envVars, "FLOCI_SERVICES_MWAA_DAG_SYNC_INTERVAL_SECONDS")
	if c.Enabled && strconv.Itoa(c.DagSyncIntervalSeconds) != "" {
		t.withEnv("FLOCI_SERVICES_MWAA_DAG_SYNC_INTERVAL_SECONDS", strconv.Itoa(c.DagSyncIntervalSeconds))
	}
	delete(t.envVars, "FLOCI_SERVICES_MWAA_INSTALL_REQUIREMENTS")
	if c.Enabled && boolStr(c.InstallRequirements) != "" {
		t.withEnv("FLOCI_SERVICES_MWAA_INSTALL_REQUIREMENTS", boolStr(c.InstallRequirements))
	}
	delete(t.envVars, "FLOCI_SERVICES_MWAA_SUPPORTED_VERSIONS")
	if c.Enabled && strings.Join(c.SupportedVersions, ",") != "" {
		t.withEnv("FLOCI_SERVICES_MWAA_SUPPORTED_VERSIONS", strings.Join(c.SupportedVersions, ","))
	}
	delete(t.envVars, "FLOCI_SERVICES_MWAA_DOCKER_NETWORK")
	if c.Enabled && c.DockerNetwork != "" {
		t.withEnv("FLOCI_SERVICES_MWAA_DOCKER_NETWORK", c.DockerNetwork)
	}
	if c.Enabled && c.SupportedVersions != nil {
		t.withEnv("FLOCI_SERVICES_MWAA_SUPPORTED_VERSIONS", strings.Join(c.SupportedVersions, ","))
	}
}

// WithMwaaConfig applies MWAA configuration.
func (c *FlociContainer) WithMwaaConfig(cfg MwaaConfig) *FlociContainer {
	c.mwaaConfig = cfg
	cfg.applyEnvVars(c)
	c.refreshExposedPorts()
	return c
}

func (c MwaaConfig) applyExposedPorts(t *FlociContainer) {
	if c.Enabled {
		for port := c.ProxyBasePort; port < c.ProxyBasePort+c.ProxyPortsCount; port++ {
			t.withPort(port)
		}
	}
}

// RedshiftConfig configures REDSHIFT. Use DefaultRedshiftConfig for reference defaults.
type RedshiftConfig struct {
	Enabled                             bool
	DefaultPort                         int
	ImageVersion                        string
	DockerNetwork                       string
	PollIntervalMs                      int64
	DefaultCredentialDurationSeconds    int
	ProxyHandshakeTimeoutMillis         int
	ProxyBackendConnectTimeoutMillis    int
	ProxyMaxConnections                 int
	SpectrumMaxRows                     int64
	AutomatedSnapshotsEnabled           bool
	CloudwatchMetricsEnabled            bool
	SnapshotSweepIntervalSeconds        int64
	SnapshotCopyEnabled                 bool
	SnapshotCopySweepIntervalSeconds    int64
	ScheduledActionsEnabled             bool
	ScheduledActionSweepIntervalSeconds int64
	SpectrumLakeFormationEnforcement    bool
}

func DefaultRedshiftConfig() RedshiftConfig {
	return RedshiftConfig{Enabled: true, DefaultPort: 5439, ImageVersion: "postgres:15-alpine", PollIntervalMs: 1000, DefaultCredentialDurationSeconds: 900, ProxyHandshakeTimeoutMillis: 10000, ProxyBackendConnectTimeoutMillis: 5000, ProxyMaxConnections: 2000, SpectrumMaxRows: 1000000, AutomatedSnapshotsEnabled: true, CloudwatchMetricsEnabled: true, SnapshotSweepIntervalSeconds: 60, SnapshotCopyEnabled: true, SnapshotCopySweepIntervalSeconds: 60, ScheduledActionsEnabled: true, ScheduledActionSweepIntervalSeconds: 60}
}

func (c RedshiftConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_REDSHIFT_ENABLED", boolStr(c.Enabled))
	delete(t.envVars, "FLOCI_SERVICES_REDSHIFT_DEFAULT_PORT")
	if c.Enabled && strconv.Itoa(c.DefaultPort) != "" {
		t.withEnv("FLOCI_SERVICES_REDSHIFT_DEFAULT_PORT", strconv.Itoa(c.DefaultPort))
	}
	delete(t.envVars, "FLOCI_SERVICES_REDSHIFT_IMAGE_VERSION")
	if c.Enabled && c.ImageVersion != "" {
		t.withEnv("FLOCI_SERVICES_REDSHIFT_IMAGE_VERSION", c.ImageVersion)
	}
	delete(t.envVars, "FLOCI_SERVICES_REDSHIFT_DOCKER_NETWORK")
	if c.Enabled && c.DockerNetwork != "" {
		t.withEnv("FLOCI_SERVICES_REDSHIFT_DOCKER_NETWORK", c.DockerNetwork)
	}
	delete(t.envVars, "FLOCI_SERVICES_REDSHIFT_POLL_INTERVAL_MS")
	if c.Enabled && strconv.FormatInt(c.PollIntervalMs, 10) != "" {
		t.withEnv("FLOCI_SERVICES_REDSHIFT_POLL_INTERVAL_MS", strconv.FormatInt(c.PollIntervalMs, 10))
	}
	delete(t.envVars, "FLOCI_SERVICES_REDSHIFT_DEFAULT_CREDENTIAL_DURATION_SECONDS")
	if c.Enabled && strconv.Itoa(c.DefaultCredentialDurationSeconds) != "" {
		t.withEnv("FLOCI_SERVICES_REDSHIFT_DEFAULT_CREDENTIAL_DURATION_SECONDS", strconv.Itoa(c.DefaultCredentialDurationSeconds))
	}
	delete(t.envVars, "FLOCI_SERVICES_REDSHIFT_PROXY_HANDSHAKE_TIMEOUT_MILLIS")
	if c.Enabled && strconv.Itoa(c.ProxyHandshakeTimeoutMillis) != "" {
		t.withEnv("FLOCI_SERVICES_REDSHIFT_PROXY_HANDSHAKE_TIMEOUT_MILLIS", strconv.Itoa(c.ProxyHandshakeTimeoutMillis))
	}
	delete(t.envVars, "FLOCI_SERVICES_REDSHIFT_PROXY_BACKEND_CONNECT_TIMEOUT_MILLIS")
	if c.Enabled && strconv.Itoa(c.ProxyBackendConnectTimeoutMillis) != "" {
		t.withEnv("FLOCI_SERVICES_REDSHIFT_PROXY_BACKEND_CONNECT_TIMEOUT_MILLIS", strconv.Itoa(c.ProxyBackendConnectTimeoutMillis))
	}
	delete(t.envVars, "FLOCI_SERVICES_REDSHIFT_PROXY_MAX_CONNECTIONS")
	if c.Enabled && strconv.Itoa(c.ProxyMaxConnections) != "" {
		t.withEnv("FLOCI_SERVICES_REDSHIFT_PROXY_MAX_CONNECTIONS", strconv.Itoa(c.ProxyMaxConnections))
	}
	delete(t.envVars, "FLOCI_SERVICES_REDSHIFT_SPECTRUM_MAX_ROWS")
	if c.Enabled && strconv.FormatInt(c.SpectrumMaxRows, 10) != "" {
		t.withEnv("FLOCI_SERVICES_REDSHIFT_SPECTRUM_MAX_ROWS", strconv.FormatInt(c.SpectrumMaxRows, 10))
	}
	delete(t.envVars, "FLOCI_SERVICES_REDSHIFT_AUTOMATED_SNAPSHOTS_ENABLED")
	if c.Enabled && boolStr(c.AutomatedSnapshotsEnabled) != "" {
		t.withEnv("FLOCI_SERVICES_REDSHIFT_AUTOMATED_SNAPSHOTS_ENABLED", boolStr(c.AutomatedSnapshotsEnabled))
	}
	delete(t.envVars, "FLOCI_SERVICES_REDSHIFT_CLOUDWATCH_METRICS_ENABLED")
	if c.Enabled && boolStr(c.CloudwatchMetricsEnabled) != "" {
		t.withEnv("FLOCI_SERVICES_REDSHIFT_CLOUDWATCH_METRICS_ENABLED", boolStr(c.CloudwatchMetricsEnabled))
	}
	delete(t.envVars, "FLOCI_SERVICES_REDSHIFT_SNAPSHOT_SWEEP_INTERVAL_SECONDS")
	if c.Enabled && strconv.FormatInt(c.SnapshotSweepIntervalSeconds, 10) != "" {
		t.withEnv("FLOCI_SERVICES_REDSHIFT_SNAPSHOT_SWEEP_INTERVAL_SECONDS", strconv.FormatInt(c.SnapshotSweepIntervalSeconds, 10))
	}
	delete(t.envVars, "FLOCI_SERVICES_REDSHIFT_SNAPSHOT_COPY_ENABLED")
	if c.Enabled && boolStr(c.SnapshotCopyEnabled) != "" {
		t.withEnv("FLOCI_SERVICES_REDSHIFT_SNAPSHOT_COPY_ENABLED", boolStr(c.SnapshotCopyEnabled))
	}
	delete(t.envVars, "FLOCI_SERVICES_REDSHIFT_SNAPSHOT_COPY_SWEEP_INTERVAL_SECONDS")
	if c.Enabled && strconv.FormatInt(c.SnapshotCopySweepIntervalSeconds, 10) != "" {
		t.withEnv("FLOCI_SERVICES_REDSHIFT_SNAPSHOT_COPY_SWEEP_INTERVAL_SECONDS", strconv.FormatInt(c.SnapshotCopySweepIntervalSeconds, 10))
	}
	delete(t.envVars, "FLOCI_SERVICES_REDSHIFT_SCHEDULED_ACTIONS_ENABLED")
	if c.Enabled && boolStr(c.ScheduledActionsEnabled) != "" {
		t.withEnv("FLOCI_SERVICES_REDSHIFT_SCHEDULED_ACTIONS_ENABLED", boolStr(c.ScheduledActionsEnabled))
	}
	delete(t.envVars, "FLOCI_SERVICES_REDSHIFT_SCHEDULED_ACTION_SWEEP_INTERVAL_SECONDS")
	if c.Enabled && strconv.FormatInt(c.ScheduledActionSweepIntervalSeconds, 10) != "" {
		t.withEnv("FLOCI_SERVICES_REDSHIFT_SCHEDULED_ACTION_SWEEP_INTERVAL_SECONDS", strconv.FormatInt(c.ScheduledActionSweepIntervalSeconds, 10))
	}
	delete(t.envVars, "FLOCI_SERVICES_REDSHIFT_SPECTRUM_LAKE_FORMATION_ENFORCEMENT")
	if c.Enabled && boolStr(c.SpectrumLakeFormationEnforcement) != "" {
		t.withEnv("FLOCI_SERVICES_REDSHIFT_SPECTRUM_LAKE_FORMATION_ENFORCEMENT", boolStr(c.SpectrumLakeFormationEnforcement))
	}

}

// WithRedshiftConfig applies REDSHIFT configuration.
func (c *FlociContainer) WithRedshiftConfig(cfg RedshiftConfig) *FlociContainer {
	c.redshiftConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// RedshiftDataConfig configures REDSHIFT_DATA. Use DefaultRedshiftDataConfig for reference defaults.
type RedshiftDataConfig struct {
	Enabled                 bool
	ResultTtlHours          int
	MaxConcurrentStatements int
	QueueCapacity           int
	ShutdownTimeoutSeconds  int
}

func DefaultRedshiftDataConfig() RedshiftDataConfig {
	return RedshiftDataConfig{Enabled: true, ResultTtlHours: 24, MaxConcurrentStatements: 10, QueueCapacity: 100, ShutdownTimeoutSeconds: 10}
}

func (c RedshiftDataConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_REDSHIFT_DATA_ENABLED", boolStr(c.Enabled))
	delete(t.envVars, "FLOCI_SERVICES_REDSHIFT_DATA_RESULT_TTL_HOURS")
	if c.Enabled && strconv.Itoa(c.ResultTtlHours) != "" {
		t.withEnv("FLOCI_SERVICES_REDSHIFT_DATA_RESULT_TTL_HOURS", strconv.Itoa(c.ResultTtlHours))
	}
	delete(t.envVars, "FLOCI_SERVICES_REDSHIFT_DATA_MAX_CONCURRENT_STATEMENTS")
	if c.Enabled && strconv.Itoa(c.MaxConcurrentStatements) != "" {
		t.withEnv("FLOCI_SERVICES_REDSHIFT_DATA_MAX_CONCURRENT_STATEMENTS", strconv.Itoa(c.MaxConcurrentStatements))
	}
	delete(t.envVars, "FLOCI_SERVICES_REDSHIFT_DATA_QUEUE_CAPACITY")
	if c.Enabled && strconv.Itoa(c.QueueCapacity) != "" {
		t.withEnv("FLOCI_SERVICES_REDSHIFT_DATA_QUEUE_CAPACITY", strconv.Itoa(c.QueueCapacity))
	}
	delete(t.envVars, "FLOCI_SERVICES_REDSHIFT_DATA_SHUTDOWN_TIMEOUT_SECONDS")
	if c.Enabled && strconv.Itoa(c.ShutdownTimeoutSeconds) != "" {
		t.withEnv("FLOCI_SERVICES_REDSHIFT_DATA_SHUTDOWN_TIMEOUT_SECONDS", strconv.Itoa(c.ShutdownTimeoutSeconds))
	}

}

// WithRedshiftDataConfig applies REDSHIFT_DATA configuration.
func (c *FlociContainer) WithRedshiftDataConfig(cfg RedshiftDataConfig) *FlociContainer {
	c.redshiftDataConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// BedrockAgentCoreConfig configures BEDROCK_AGENT_CORE. Use DefaultBedrockAgentCoreConfig for reference defaults.
type BedrockAgentCoreConfig struct {
	Enabled               bool
	InvokeResponse        string
	ValidateRuntimeExists bool
	HarnessEchoPrefix     string
	HarnessEmptyReply     string
}

func DefaultBedrockAgentCoreConfig() BedrockAgentCoreConfig {
	return BedrockAgentCoreConfig{Enabled: true, InvokeResponse: "{\"output\":\"yes\"}", HarnessEchoPrefix: "You said: ", HarnessEmptyReply: "No user message was supplied."}
}

func (c BedrockAgentCoreConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_BEDROCK_AGENT_CORE_ENABLED", boolStr(c.Enabled))
	delete(t.envVars, "FLOCI_SERVICES_BEDROCK_AGENT_CORE_INVOKE_RESPONSE")
	if c.Enabled && c.InvokeResponse != "" {
		t.withEnv("FLOCI_SERVICES_BEDROCK_AGENT_CORE_INVOKE_RESPONSE", c.InvokeResponse)
	}
	delete(t.envVars, "FLOCI_SERVICES_BEDROCK_AGENT_CORE_VALIDATE_RUNTIME_EXISTS")
	if c.Enabled && boolStr(c.ValidateRuntimeExists) != "" {
		t.withEnv("FLOCI_SERVICES_BEDROCK_AGENT_CORE_VALIDATE_RUNTIME_EXISTS", boolStr(c.ValidateRuntimeExists))
	}
	delete(t.envVars, "FLOCI_SERVICES_BEDROCK_AGENT_CORE_HARNESS_ECHO_PREFIX")
	if c.Enabled && c.HarnessEchoPrefix != "" {
		t.withEnv("FLOCI_SERVICES_BEDROCK_AGENT_CORE_HARNESS_ECHO_PREFIX", c.HarnessEchoPrefix)
	}
	delete(t.envVars, "FLOCI_SERVICES_BEDROCK_AGENT_CORE_HARNESS_EMPTY_REPLY")
	if c.Enabled && c.HarnessEmptyReply != "" {
		t.withEnv("FLOCI_SERVICES_BEDROCK_AGENT_CORE_HARNESS_EMPTY_REPLY", c.HarnessEmptyReply)
	}

}

// WithBedrockAgentCoreConfig applies BEDROCK_AGENT_CORE configuration.
func (c *FlociContainer) WithBedrockAgentCoreConfig(cfg BedrockAgentCoreConfig) *FlociContainer {
	c.bedrockAgentCoreConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// DocumentDbConfig configures DOCDB. Use DefaultDocumentDbConfig for reference defaults.
type DocumentDbConfig struct {
	Enabled       bool
	Mock          bool
	DefaultImage  string
	DockerNetwork string
}

func DefaultDocumentDbConfig() DocumentDbConfig {
	return DocumentDbConfig{Enabled: true, DefaultImage: "mongo:7.0"}
}

func (c DocumentDbConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_DOCDB_ENABLED", boolStr(c.Enabled))
	delete(t.envVars, "FLOCI_SERVICES_DOCDB_MOCK")
	if c.Enabled && boolStr(c.Mock) != "" {
		t.withEnv("FLOCI_SERVICES_DOCDB_MOCK", boolStr(c.Mock))
	}
	delete(t.envVars, "FLOCI_SERVICES_DOCDB_DEFAULT_IMAGE")
	if c.Enabled && c.DefaultImage != "" {
		t.withEnv("FLOCI_SERVICES_DOCDB_DEFAULT_IMAGE", c.DefaultImage)
	}
	delete(t.envVars, "FLOCI_SERVICES_DOCDB_DOCKER_NETWORK")
	if c.Enabled && c.DockerNetwork != "" {
		t.withEnv("FLOCI_SERVICES_DOCDB_DOCKER_NETWORK", c.DockerNetwork)
	}

}

// WithDocumentDbConfig applies DOCDB configuration.
func (c *FlociContainer) WithDocumentDbConfig(cfg DocumentDbConfig) *FlociContainer {
	c.documentDbConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// TimestreamInfluxDbConfig configures TIMESTREAM_INFLUXDB. Use DefaultTimestreamInfluxDbConfig for reference defaults.
type TimestreamInfluxDbConfig struct {
	Enabled                 bool
	Mock                    bool
	DefaultImage            string
	HostPortBase            int
	HostPortsCount          int
	ReadinessTimeoutSeconds int
	DockerNetwork           string
}

func DefaultTimestreamInfluxDbConfig() TimestreamInfluxDbConfig {
	return TimestreamInfluxDbConfig{Enabled: true, DefaultImage: "influxdb:2.7", HostPortBase: 8086, HostPortsCount: 10, ReadinessTimeoutSeconds: 120}
}

func (c TimestreamInfluxDbConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_TIMESTREAM_INFLUXDB_ENABLED", boolStr(c.Enabled))
	delete(t.envVars, "FLOCI_SERVICES_TIMESTREAM_INFLUXDB_MOCK")
	if c.Enabled && boolStr(c.Mock) != "" {
		t.withEnv("FLOCI_SERVICES_TIMESTREAM_INFLUXDB_MOCK", boolStr(c.Mock))
	}
	delete(t.envVars, "FLOCI_SERVICES_TIMESTREAM_INFLUXDB_DEFAULT_IMAGE")
	if c.Enabled && c.DefaultImage != "" {
		t.withEnv("FLOCI_SERVICES_TIMESTREAM_INFLUXDB_DEFAULT_IMAGE", c.DefaultImage)
	}
	delete(t.envVars, "FLOCI_SERVICES_TIMESTREAM_INFLUXDB_HOST_PORT_BASE")
	if c.Enabled && strconv.Itoa(c.HostPortBase) != "" {
		t.withEnv("FLOCI_SERVICES_TIMESTREAM_INFLUXDB_HOST_PORT_BASE", strconv.Itoa(c.HostPortBase))
	}
	delete(t.envVars, "FLOCI_SERVICES_TIMESTREAM_INFLUXDB_HOST_PORT_MAX")
	if c.Enabled && strconv.Itoa(c.HostPortBase+c.HostPortsCount-1) != "" {
		t.withEnv("FLOCI_SERVICES_TIMESTREAM_INFLUXDB_HOST_PORT_MAX", strconv.Itoa(c.HostPortBase+c.HostPortsCount-1))
	}
	delete(t.envVars, "FLOCI_SERVICES_TIMESTREAM_INFLUXDB_READINESS_TIMEOUT_SECONDS")
	if c.Enabled && strconv.Itoa(c.ReadinessTimeoutSeconds) != "" {
		t.withEnv("FLOCI_SERVICES_TIMESTREAM_INFLUXDB_READINESS_TIMEOUT_SECONDS", strconv.Itoa(c.ReadinessTimeoutSeconds))
	}
	delete(t.envVars, "FLOCI_SERVICES_TIMESTREAM_INFLUXDB_DOCKER_NETWORK")
	if c.Enabled && c.DockerNetwork != "" {
		t.withEnv("FLOCI_SERVICES_TIMESTREAM_INFLUXDB_DOCKER_NETWORK", c.DockerNetwork)
	}

}

// WithTimestreamInfluxDbConfig applies TIMESTREAM_INFLUXDB configuration.
func (c *FlociContainer) WithTimestreamInfluxDbConfig(cfg TimestreamInfluxDbConfig) *FlociContainer {
	c.timestreamInfluxDbConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// PricingConfig configures PRICING. Use DefaultPricingConfig for reference defaults.
type PricingConfig struct {
	Enabled      bool
	SnapshotPath string
}

func DefaultPricingConfig() PricingConfig { return PricingConfig{Enabled: true} }

func (c PricingConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_PRICING_ENABLED", boolStr(c.Enabled))
	delete(t.envVars, "FLOCI_SERVICES_PRICING_SNAPSHOT_PATH")
	if c.Enabled && c.SnapshotPath != "" {
		t.withEnv("FLOCI_SERVICES_PRICING_SNAPSHOT_PATH", c.SnapshotPath)
	}

}

// WithPricingConfig applies PRICING configuration.
func (c *FlociContainer) WithPricingConfig(cfg PricingConfig) *FlociContainer {
	c.pricingConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// VerifiedPermissionsConfig configures VERIFIEDPERMISSIONS. Use DefaultVerifiedPermissionsConfig for reference defaults.
type VerifiedPermissionsConfig struct {
	Enabled    bool
	CedarUrl   string
	CedarImage string
}

func DefaultVerifiedPermissionsConfig() VerifiedPermissionsConfig {
	return VerifiedPermissionsConfig{Enabled: true, CedarImage: "floci/floci-sidecar-cedar:1.1.0"}
}

func (c VerifiedPermissionsConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_VERIFIEDPERMISSIONS_ENABLED", boolStr(c.Enabled))
	delete(t.envVars, "FLOCI_SERVICES_VERIFIEDPERMISSIONS_CEDAR_URL")
	if c.Enabled && c.CedarUrl != "" {
		t.withEnv("FLOCI_SERVICES_VERIFIEDPERMISSIONS_CEDAR_URL", c.CedarUrl)
	}
	delete(t.envVars, "FLOCI_SERVICES_VERIFIEDPERMISSIONS_CEDAR_IMAGE")
	if c.Enabled && c.CedarImage != "" {
		t.withEnv("FLOCI_SERVICES_VERIFIEDPERMISSIONS_CEDAR_IMAGE", c.CedarImage)
	}

}

// WithVerifiedPermissionsConfig applies VERIFIEDPERMISSIONS configuration.
func (c *FlociContainer) WithVerifiedPermissionsConfig(cfg VerifiedPermissionsConfig) *FlociContainer {
	c.verifiedPermissionsConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// CodePipelineConfig configures CODEPIPELINE. Use DefaultCodePipelineConfig for reference defaults.
type CodePipelineConfig struct {
	Enabled              bool
	SourcePollIntervalMs int64
	WorkerPollIntervalMs int64
}

func DefaultCodePipelineConfig() CodePipelineConfig {
	return CodePipelineConfig{Enabled: true, SourcePollIntervalMs: 500, WorkerPollIntervalMs: 100}
}

func (c CodePipelineConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_CODEPIPELINE_ENABLED", boolStr(c.Enabled))
	delete(t.envVars, "FLOCI_SERVICES_CODEPIPELINE_SOURCE_POLL_INTERVAL_MS")
	if c.Enabled && strconv.FormatInt(c.SourcePollIntervalMs, 10) != "" {
		t.withEnv("FLOCI_SERVICES_CODEPIPELINE_SOURCE_POLL_INTERVAL_MS", strconv.FormatInt(c.SourcePollIntervalMs, 10))
	}
	delete(t.envVars, "FLOCI_SERVICES_CODEPIPELINE_WORKER_POLL_INTERVAL_MS")
	if c.Enabled && strconv.FormatInt(c.WorkerPollIntervalMs, 10) != "" {
		t.withEnv("FLOCI_SERVICES_CODEPIPELINE_WORKER_POLL_INTERVAL_MS", strconv.FormatInt(c.WorkerPollIntervalMs, 10))
	}

}

// WithCodePipelineConfig applies CODEPIPELINE configuration.
func (c *FlociContainer) WithCodePipelineConfig(cfg CodePipelineConfig) *FlociContainer {
	c.codePipelineConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// EmrServerlessConfig configures EMRSERVERLESS. Use DefaultEmrServerlessConfig for reference defaults.
type EmrServerlessConfig struct {
	Enabled                      bool
	JobRunDurationSeconds        int
	RunnerMode                   string
	DockerNetwork                string
	ImageTemplate                string
	HiveImageTemplate            string
	ExecutorContainers           int
	HonourArchitectures          bool
	ReconcileContainersOnStartup bool
}

func DefaultEmrServerlessConfig() EmrServerlessConfig {
	return EmrServerlessConfig{Enabled: true, RunnerMode: "immediate", ReconcileContainersOnStartup: true}
}

func (c EmrServerlessConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_EMRSERVERLESS_ENABLED", boolStr(c.Enabled))
	delete(t.envVars, "FLOCI_SERVICES_EMRSERVERLESS_JOB_RUN_DURATION_SECONDS")
	if c.Enabled && strconv.Itoa(c.JobRunDurationSeconds) != "" {
		t.withEnv("FLOCI_SERVICES_EMRSERVERLESS_JOB_RUN_DURATION_SECONDS", strconv.Itoa(c.JobRunDurationSeconds))
	}
	delete(t.envVars, "FLOCI_SERVICES_EMRSERVERLESS_RUNNER_MODE")
	if c.Enabled && c.RunnerMode != "" {
		t.withEnv("FLOCI_SERVICES_EMRSERVERLESS_RUNNER_MODE", c.RunnerMode)
	}
	delete(t.envVars, "FLOCI_SERVICES_EMRSERVERLESS_DOCKER_NETWORK")
	if c.Enabled && c.DockerNetwork != "" {
		t.withEnv("FLOCI_SERVICES_EMRSERVERLESS_DOCKER_NETWORK", c.DockerNetwork)
	}
	delete(t.envVars, "FLOCI_SERVICES_EMRSERVERLESS_IMAGE_TEMPLATE")
	if c.Enabled && c.ImageTemplate != "" {
		t.withEnv("FLOCI_SERVICES_EMRSERVERLESS_IMAGE_TEMPLATE", c.ImageTemplate)
	}
	delete(t.envVars, "FLOCI_SERVICES_EMRSERVERLESS_HIVE_IMAGE_TEMPLATE")
	if c.Enabled && c.HiveImageTemplate != "" {
		t.withEnv("FLOCI_SERVICES_EMRSERVERLESS_HIVE_IMAGE_TEMPLATE", c.HiveImageTemplate)
	}
	delete(t.envVars, "FLOCI_SERVICES_EMRSERVERLESS_EXECUTOR_CONTAINERS")
	if c.Enabled && strconv.Itoa(c.ExecutorContainers) != "" {
		t.withEnv("FLOCI_SERVICES_EMRSERVERLESS_EXECUTOR_CONTAINERS", strconv.Itoa(c.ExecutorContainers))
	}
	delete(t.envVars, "FLOCI_SERVICES_EMRSERVERLESS_HONOUR_ARCHITECTURES")
	if c.Enabled && boolStr(c.HonourArchitectures) != "" {
		t.withEnv("FLOCI_SERVICES_EMRSERVERLESS_HONOUR_ARCHITECTURES", boolStr(c.HonourArchitectures))
	}
	delete(t.envVars, "FLOCI_SERVICES_EMRSERVERLESS_RECONCILE_CONTAINERS_ON_STARTUP")
	if c.Enabled && boolStr(c.ReconcileContainersOnStartup) != "" {
		t.withEnv("FLOCI_SERVICES_EMRSERVERLESS_RECONCILE_CONTAINERS_ON_STARTUP", boolStr(c.ReconcileContainersOnStartup))
	}

}

// WithEmrServerlessConfig applies EMRSERVERLESS configuration.
func (c *FlociContainer) WithEmrServerlessConfig(cfg EmrServerlessConfig) *FlociContainer {
	c.emrServerlessConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// EmrContainersConfig configures EMR on EKS (EMRCONTAINERS). Use DefaultEmrContainersConfig for
// reference defaults.
type EmrContainersConfig struct {
	Enabled bool
	// JobRunDurationSeconds is how long a job run stays RUNNING in the immediate runner mode;
	// 0 completes it as soon as it is submitted.
	JobRunDurationSeconds *int
	// RunnerMode is "immediate", which follows the job run states without running anything, or
	// "docker", which runs each job run's Spark job in a container of its release's EMR on EKS
	// image and needs the Docker socket.
	RunnerMode string
	// DockerNetwork is the Docker network the containers of the docker runner mode join.
	DockerNetwork string
	// ImageTemplate is the image a docker job run uses when it names no custom image, %s standing
	// for its release's container image tag.
	ImageTemplate string
	// GatewayImageTemplate is the image a managed endpoint's Jupyter Enterprise Gateway and its
	// kernels run in, in the docker runner mode, %s standing for the release's container image tag.
	GatewayImageTemplate string
	// ReconcileContainersOnStartup removes, in the docker runner mode, every EMR on EKS driver a
	// previous run of the same Floci left on the Docker daemon before its first job run starts.
	ReconcileContainersOnStartup *bool
}

func DefaultEmrContainersConfig() EmrContainersConfig {
	return EmrContainersConfig{Enabled: true,
		JobRunDurationSeconds:        value[int](0),
		RunnerMode:                   "immediate",
		ReconcileContainersOnStartup: value[bool](true),
	}
}

func (c EmrContainersConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_EMRCONTAINERS_ENABLED", boolStr(c.Enabled))
	delete(t.envVars, "FLOCI_SERVICES_EMRCONTAINERS_JOB_RUN_DURATION_SECONDS")
	if c.Enabled && optionalInt(c.JobRunDurationSeconds) != "" {
		t.withEnv("FLOCI_SERVICES_EMRCONTAINERS_JOB_RUN_DURATION_SECONDS", optionalInt(c.JobRunDurationSeconds))
	}
	delete(t.envVars, "FLOCI_SERVICES_EMRCONTAINERS_RUNNER_MODE")
	if c.Enabled && c.RunnerMode != "" {
		t.withEnv("FLOCI_SERVICES_EMRCONTAINERS_RUNNER_MODE", c.RunnerMode)
	}
	delete(t.envVars, "FLOCI_SERVICES_EMRCONTAINERS_DOCKER_NETWORK")
	if c.Enabled && c.DockerNetwork != "" {
		t.withEnv("FLOCI_SERVICES_EMRCONTAINERS_DOCKER_NETWORK", c.DockerNetwork)
	}
	delete(t.envVars, "FLOCI_SERVICES_EMRCONTAINERS_IMAGE_TEMPLATE")
	if c.Enabled && c.ImageTemplate != "" {
		t.withEnv("FLOCI_SERVICES_EMRCONTAINERS_IMAGE_TEMPLATE", c.ImageTemplate)
	}
	delete(t.envVars, "FLOCI_SERVICES_EMRCONTAINERS_GATEWAY_IMAGE_TEMPLATE")
	if c.Enabled && c.GatewayImageTemplate != "" {
		t.withEnv("FLOCI_SERVICES_EMRCONTAINERS_GATEWAY_IMAGE_TEMPLATE", c.GatewayImageTemplate)
	}
	delete(t.envVars, "FLOCI_SERVICES_EMRCONTAINERS_RECONCILE_CONTAINERS_ON_STARTUP")
	if c.Enabled && optionalBool(c.ReconcileContainersOnStartup) != "" {
		t.withEnv("FLOCI_SERVICES_EMRCONTAINERS_RECONCILE_CONTAINERS_ON_STARTUP", optionalBool(c.ReconcileContainersOnStartup))
	}
}

// WithEmrContainersConfig applies EMRCONTAINERS configuration.
func (c *FlociContainer) WithEmrContainersConfig(cfg EmrContainersConfig) *FlociContainer {
	c.emrContainersConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// CostExplorerConfig configures CE. Use DefaultCostExplorerConfig for reference defaults.
type CostExplorerConfig struct {
	Enabled          bool
	CreditUsdMonthly float64
}

func DefaultCostExplorerConfig() CostExplorerConfig {
	return CostExplorerConfig{Enabled: true, CreditUsdMonthly: 0.0}
}

func (c CostExplorerConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_CE_ENABLED", boolStr(c.Enabled))
	delete(t.envVars, "FLOCI_SERVICES_CE_CREDIT_USD_MONTHLY")
	if c.Enabled && strconv.FormatFloat(c.CreditUsdMonthly, 'f', -1, 64) != "" {
		t.withEnv("FLOCI_SERVICES_CE_CREDIT_USD_MONTHLY", strconv.FormatFloat(c.CreditUsdMonthly, 'f', -1, 64))
	}

}

// WithCostExplorerConfig applies CE configuration.
func (c *FlociContainer) WithCostExplorerConfig(cfg CostExplorerConfig) *FlociContainer {
	c.costExplorerConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// CurConfig configures CUR. Use DefaultCurConfig for reference defaults.
type CurConfig struct {
	Enabled       bool
	EmitMode      string
	StagingBucket string
}

func DefaultCurConfig() CurConfig {
	return CurConfig{Enabled: true, EmitMode: "synchronous", StagingBucket: "floci-cur-staging"}
}

func (c CurConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_CUR_ENABLED", boolStr(c.Enabled))
	delete(t.envVars, "FLOCI_SERVICES_CUR_EMIT_MODE")
	if c.Enabled && c.EmitMode != "" {
		t.withEnv("FLOCI_SERVICES_CUR_EMIT_MODE", c.EmitMode)
	}
	delete(t.envVars, "FLOCI_SERVICES_CUR_STAGING_BUCKET")
	if c.Enabled && c.StagingBucket != "" {
		t.withEnv("FLOCI_SERVICES_CUR_STAGING_BUCKET", c.StagingBucket)
	}

}

// WithCurConfig applies CUR configuration.
func (c *FlociContainer) WithCurConfig(cfg CurConfig) *FlociContainer {
	c.curConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// CloudTrailConfig configures CLOUDTRAIL. Use DefaultCloudTrailConfig for reference defaults.
type CloudTrailConfig struct {
	Enabled              bool
	FlushIntervalSeconds int
}

func DefaultCloudTrailConfig() CloudTrailConfig {
	return CloudTrailConfig{Enabled: true, FlushIntervalSeconds: 60}
}

func (c CloudTrailConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_CLOUDTRAIL_ENABLED", boolStr(c.Enabled))
	delete(t.envVars, "FLOCI_SERVICES_CLOUDTRAIL_FLUSH_INTERVAL_SECONDS")
	if c.Enabled && strconv.Itoa(c.FlushIntervalSeconds) != "" {
		t.withEnv("FLOCI_SERVICES_CLOUDTRAIL_FLUSH_INTERVAL_SECONDS", strconv.Itoa(c.FlushIntervalSeconds))
	}

}

// WithCloudTrailConfig applies CLOUDTRAIL configuration.
func (c *FlociContainer) WithCloudTrailConfig(cfg CloudTrailConfig) *FlociContainer {
	c.cloudTrailConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// OrganizationsConfig configures ORGANIZATIONS. Use DefaultOrganizationsConfig for reference defaults.
type OrganizationsConfig struct {
	Enabled                bool
	ScpEnforcementEnabled  bool
	ManagementAccountEmail string
}

func DefaultOrganizationsConfig() OrganizationsConfig { return OrganizationsConfig{Enabled: true} }

func (c OrganizationsConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_ORGANIZATIONS_ENABLED", boolStr(c.Enabled))
	delete(t.envVars, "FLOCI_SERVICES_ORGANIZATIONS_SCP_ENFORCEMENT_ENABLED")
	if c.Enabled && boolStr(c.ScpEnforcementEnabled) != "" {
		t.withEnv("FLOCI_SERVICES_ORGANIZATIONS_SCP_ENFORCEMENT_ENABLED", boolStr(c.ScpEnforcementEnabled))
	}
	delete(t.envVars, "FLOCI_SERVICES_ORGANIZATIONS_MANAGEMENT_ACCOUNT_EMAIL")
	if c.Enabled && c.ManagementAccountEmail != "" {
		t.withEnv("FLOCI_SERVICES_ORGANIZATIONS_MANAGEMENT_ACCOUNT_EMAIL", c.ManagementAccountEmail)
	}

}

// WithOrganizationsConfig applies ORGANIZATIONS configuration.
func (c *FlociContainer) WithOrganizationsConfig(cfg OrganizationsConfig) *FlociContainer {
	c.organizationsConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// IdentityStoreConfig configures IDENTITYSTORE. Use DefaultIdentityStoreConfig for reference defaults.
type IdentityStoreConfig struct {
	Enabled         bool
	ScimBearerToken string
}

func DefaultIdentityStoreConfig() IdentityStoreConfig {
	return IdentityStoreConfig{Enabled: true, ScimBearerToken: "floci-scim-token"}
}

func (c IdentityStoreConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_IDENTITYSTORE_ENABLED", boolStr(c.Enabled))
	delete(t.envVars, "FLOCI_SERVICES_IDENTITYSTORE_SCIM_BEARER_TOKEN")
	if c.Enabled && c.ScimBearerToken != "" {
		t.withEnv("FLOCI_SERVICES_IDENTITYSTORE_SCIM_BEARER_TOKEN", c.ScimBearerToken)
	}

}

// WithIdentityStoreConfig applies IDENTITYSTORE configuration.
func (c *FlociContainer) WithIdentityStoreConfig(cfg IdentityStoreConfig) *FlociContainer {
	c.identityStoreConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// ControlTowerConfig configures CONTROLTOWER. Use DefaultControlTowerConfig for reference defaults.
type ControlTowerConfig struct {
	Enabled         bool
	SeedLandingZone bool
}

func DefaultControlTowerConfig() ControlTowerConfig { return ControlTowerConfig{Enabled: true} }

func (c ControlTowerConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_CONTROLTOWER_ENABLED", boolStr(c.Enabled))
	delete(t.envVars, "FLOCI_SERVICES_CONTROLTOWER_SEED_LANDING_ZONE")
	if c.Enabled && boolStr(c.SeedLandingZone) != "" {
		t.withEnv("FLOCI_SERVICES_CONTROLTOWER_SEED_LANDING_ZONE", boolStr(c.SeedLandingZone))
	}

}

// WithControlTowerConfig applies CONTROLTOWER configuration.
func (c *FlociContainer) WithControlTowerConfig(cfg ControlTowerConfig) *FlociContainer {
	c.controlTowerConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// MemoryDbConfig configures MEMORYDB. Use DefaultMemoryDbConfig for reference defaults.
type MemoryDbConfig struct {
	Enabled         bool
	Mock            bool
	ProxyBasePort   int
	ProxyPortsCount int
	DefaultImage    string
	DockerNetwork   string
}

func DefaultMemoryDbConfig() MemoryDbConfig {
	return MemoryDbConfig{Enabled: true, ProxyBasePort: 6400, ProxyPortsCount: 10, DefaultImage: "valkey/valkey:8"}
}

func (c MemoryDbConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_MEMORYDB_ENABLED", boolStr(c.Enabled))
	delete(t.envVars, "FLOCI_SERVICES_MEMORYDB_MOCK")
	if c.Enabled && boolStr(c.Mock) != "" {
		t.withEnv("FLOCI_SERVICES_MEMORYDB_MOCK", boolStr(c.Mock))
	}
	delete(t.envVars, "FLOCI_SERVICES_MEMORYDB_PROXY_BASE_PORT")
	if c.Enabled && strconv.Itoa(c.ProxyBasePort) != "" {
		t.withEnv("FLOCI_SERVICES_MEMORYDB_PROXY_BASE_PORT", strconv.Itoa(c.ProxyBasePort))
	}
	delete(t.envVars, "FLOCI_SERVICES_MEMORYDB_PROXY_MAX_PORT")
	if c.Enabled && strconv.Itoa(c.ProxyBasePort+c.ProxyPortsCount-1) != "" {
		t.withEnv("FLOCI_SERVICES_MEMORYDB_PROXY_MAX_PORT", strconv.Itoa(c.ProxyBasePort+c.ProxyPortsCount-1))
	}
	delete(t.envVars, "FLOCI_SERVICES_MEMORYDB_DEFAULT_IMAGE")
	if c.Enabled && c.DefaultImage != "" {
		t.withEnv("FLOCI_SERVICES_MEMORYDB_DEFAULT_IMAGE", c.DefaultImage)
	}
	delete(t.envVars, "FLOCI_SERVICES_MEMORYDB_DOCKER_NETWORK")
	if c.Enabled && c.DockerNetwork != "" {
		t.withEnv("FLOCI_SERVICES_MEMORYDB_DOCKER_NETWORK", c.DockerNetwork)
	}

}

// WithMemoryDbConfig applies MEMORYDB configuration.
func (c *FlociContainer) WithMemoryDbConfig(cfg MemoryDbConfig) *FlociContainer {
	c.memoryDbConfig = cfg
	cfg.applyEnvVars(c)
	c.refreshExposedPorts()
	return c
}

func (c MemoryDbConfig) applyExposedPorts(t *FlociContainer) {
	if c.Enabled {
		for port := c.ProxyBasePort; port < c.ProxyBasePort+c.ProxyPortsCount; port++ {
			t.withPort(port)
		}
	}
}

// SwfConfig configures SWF. Use DefaultSwfConfig for reference defaults.
type SwfConfig struct {
	Enabled                     bool
	TimeoutSweepEnabled         bool
	TimeoutSweepIntervalSeconds int64
}

func DefaultSwfConfig() SwfConfig {
	return SwfConfig{Enabled: true, TimeoutSweepEnabled: true, TimeoutSweepIntervalSeconds: 1}
}

func (c SwfConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_SWF_ENABLED", boolStr(c.Enabled))
	delete(t.envVars, "FLOCI_SERVICES_SWF_TIMEOUT_SWEEP_ENABLED")
	if c.Enabled && boolStr(c.TimeoutSweepEnabled) != "" {
		t.withEnv("FLOCI_SERVICES_SWF_TIMEOUT_SWEEP_ENABLED", boolStr(c.TimeoutSweepEnabled))
	}
	delete(t.envVars, "FLOCI_SERVICES_SWF_TIMEOUT_SWEEP_INTERVAL_SECONDS")
	if c.Enabled && strconv.FormatInt(c.TimeoutSweepIntervalSeconds, 10) != "" {
		t.withEnv("FLOCI_SERVICES_SWF_TIMEOUT_SWEEP_INTERVAL_SECONDS", strconv.FormatInt(c.TimeoutSweepIntervalSeconds, 10))
	}

}

// WithSwfConfig applies SWF configuration.
func (c *FlociContainer) WithSwfConfig(cfg SwfConfig) *FlociContainer {
	c.swfConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// CodeArtifactConfig configures CODEARTIFACT. Use DefaultCodeArtifactConfig for reference defaults.
type CodeArtifactConfig struct {
	Enabled    bool
	MavenUrl   string
	MavenToken string
	MavenImage string
	NpmImage   string
	PypiImage  string
	NugetImage string
	CargoImage string
}

func DefaultCodeArtifactConfig() CodeArtifactConfig {
	return CodeArtifactConfig{Enabled: true, MavenImage: "dzikoysk/reposilite:3.6.3", NpmImage: "verdaccio/verdaccio:6.10.4", PypiImage: "pypiserver/pypiserver:v2.4.2", NugetImage: "bagetter/bagetter:1.6.5", CargoImage: "ghcr.io/kellnr/kellnr:5.14.1"}
}

func (c CodeArtifactConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_CODEARTIFACT_ENABLED", boolStr(c.Enabled))
	delete(t.envVars, "FLOCI_SERVICES_CODEARTIFACT_MAVEN_URL")
	if c.Enabled && c.MavenUrl != "" {
		t.withEnv("FLOCI_SERVICES_CODEARTIFACT_MAVEN_URL", c.MavenUrl)
	}
	delete(t.envVars, "FLOCI_SERVICES_CODEARTIFACT_MAVEN_TOKEN")
	if c.Enabled && c.MavenToken != "" {
		t.withEnv("FLOCI_SERVICES_CODEARTIFACT_MAVEN_TOKEN", c.MavenToken)
	}
	delete(t.envVars, "FLOCI_SERVICES_CODEARTIFACT_MAVEN_IMAGE")
	if c.Enabled && c.MavenImage != "" {
		t.withEnv("FLOCI_SERVICES_CODEARTIFACT_MAVEN_IMAGE", c.MavenImage)
	}
	delete(t.envVars, "FLOCI_SERVICES_CODEARTIFACT_NPM_IMAGE")
	if c.Enabled && c.NpmImage != "" {
		t.withEnv("FLOCI_SERVICES_CODEARTIFACT_NPM_IMAGE", c.NpmImage)
	}
	delete(t.envVars, "FLOCI_SERVICES_CODEARTIFACT_PYPI_IMAGE")
	if c.Enabled && c.PypiImage != "" {
		t.withEnv("FLOCI_SERVICES_CODEARTIFACT_PYPI_IMAGE", c.PypiImage)
	}
	delete(t.envVars, "FLOCI_SERVICES_CODEARTIFACT_NUGET_IMAGE")
	if c.Enabled && c.NugetImage != "" {
		t.withEnv("FLOCI_SERVICES_CODEARTIFACT_NUGET_IMAGE", c.NugetImage)
	}
	delete(t.envVars, "FLOCI_SERVICES_CODEARTIFACT_CARGO_IMAGE")
	if c.Enabled && c.CargoImage != "" {
		t.withEnv("FLOCI_SERVICES_CODEARTIFACT_CARGO_IMAGE", c.CargoImage)
	}

}

// WithCodeArtifactConfig applies CODEARTIFACT configuration.
func (c *FlociContainer) WithCodeArtifactConfig(cfg CodeArtifactConfig) *FlociContainer {
	c.codeArtifactConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// NeptuneConfig configures NEPTUNE. Use DefaultNeptuneConfig for reference defaults.
type NeptuneConfig struct {
	Enabled           bool
	ProxyBasePort     int
	ProxyPortsCount   int
	DbType            string
	DefaultImage      string
	DefaultNeo4jImage string
	DockerNetwork     string
}

func DefaultNeptuneConfig() NeptuneConfig {
	return NeptuneConfig{Enabled: true, ProxyBasePort: 8182, ProxyPortsCount: 10, DbType: "gremlin", DefaultImage: "tinkerpop/gremlin-server:3.7.3", DefaultNeo4jImage: "neo4j:5-community"}
}

func (c NeptuneConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_NEPTUNE_ENABLED", boolStr(c.Enabled))
	delete(t.envVars, "FLOCI_SERVICES_NEPTUNE_PROXY_BASE_PORT")
	if c.Enabled && strconv.Itoa(c.ProxyBasePort) != "" {
		t.withEnv("FLOCI_SERVICES_NEPTUNE_PROXY_BASE_PORT", strconv.Itoa(c.ProxyBasePort))
	}
	delete(t.envVars, "FLOCI_SERVICES_NEPTUNE_PROXY_MAX_PORT")
	if c.Enabled && strconv.Itoa(c.ProxyBasePort+c.ProxyPortsCount-1) != "" {
		t.withEnv("FLOCI_SERVICES_NEPTUNE_PROXY_MAX_PORT", strconv.Itoa(c.ProxyBasePort+c.ProxyPortsCount-1))
	}
	delete(t.envVars, "FLOCI_SERVICES_NEPTUNE_DB_TYPE")
	if c.Enabled && c.DbType != "" {
		t.withEnv("FLOCI_SERVICES_NEPTUNE_DB_TYPE", c.DbType)
	}
	delete(t.envVars, "FLOCI_SERVICES_NEPTUNE_DEFAULT_IMAGE")
	if c.Enabled && c.DefaultImage != "" {
		t.withEnv("FLOCI_SERVICES_NEPTUNE_DEFAULT_IMAGE", c.DefaultImage)
	}
	delete(t.envVars, "FLOCI_SERVICES_NEPTUNE_DEFAULT_NEO4J_IMAGE")
	if c.Enabled && c.DefaultNeo4jImage != "" {
		t.withEnv("FLOCI_SERVICES_NEPTUNE_DEFAULT_NEO4J_IMAGE", c.DefaultNeo4jImage)
	}
	delete(t.envVars, "FLOCI_SERVICES_NEPTUNE_DOCKER_NETWORK")
	if c.Enabled && c.DockerNetwork != "" {
		t.withEnv("FLOCI_SERVICES_NEPTUNE_DOCKER_NETWORK", c.DockerNetwork)
	}

}

// WithNeptuneConfig applies NEPTUNE configuration.
func (c *FlociContainer) WithNeptuneConfig(cfg NeptuneConfig) *FlociContainer {
	c.neptuneConfig = cfg
	cfg.applyEnvVars(c)
	c.refreshExposedPorts()
	return c
}

func (c NeptuneConfig) applyExposedPorts(t *FlociContainer) {
	if c.Enabled {
		for port := c.ProxyBasePort; port < c.ProxyBasePort+c.ProxyPortsCount; port++ {
			t.withPort(port)
		}
	}
}

// SageMakerConfig configures SAGEMAKER. Use DefaultSageMakerConfig for reference defaults.
type SageMakerConfig struct {
	Enabled       bool
	DockerNetwork string
	GpuEnabled    bool
	GpuMode       string
	GpuDevices    []string
}

func DefaultSageMakerConfig() SageMakerConfig { return SageMakerConfig{Enabled: true, GpuMode: "cdi"} }

func (c SageMakerConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_SAGEMAKER_ENABLED", boolStr(c.Enabled))
	delete(t.envVars, "FLOCI_SERVICES_SAGEMAKER_DOCKER_NETWORK")
	if c.Enabled && c.DockerNetwork != "" {
		t.withEnv("FLOCI_SERVICES_SAGEMAKER_DOCKER_NETWORK", c.DockerNetwork)
	}
	delete(t.envVars, "FLOCI_SERVICES_SAGEMAKER_GPU_ENABLED")
	if c.Enabled && boolStr(c.GpuEnabled) != "" {
		t.withEnv("FLOCI_SERVICES_SAGEMAKER_GPU_ENABLED", boolStr(c.GpuEnabled))
	}
	delete(t.envVars, "FLOCI_SERVICES_SAGEMAKER_GPU_MODE")
	if c.Enabled && c.GpuMode != "" {
		t.withEnv("FLOCI_SERVICES_SAGEMAKER_GPU_MODE", c.GpuMode)
	}
	delete(t.envVars, "FLOCI_SERVICES_SAGEMAKER_GPU_DEVICES")
	if c.Enabled && strings.Join(c.GpuDevices, ",") != "" {
		t.withEnv("FLOCI_SERVICES_SAGEMAKER_GPU_DEVICES", strings.Join(c.GpuDevices, ","))
	}
	if c.Enabled && c.GpuDevices != nil {
		t.withEnv("FLOCI_SERVICES_SAGEMAKER_GPU_DEVICES", strings.Join(c.GpuDevices, ","))
	}
}

// WithSageMakerConfig applies SAGEMAKER configuration.
func (c *FlociContainer) WithSageMakerConfig(cfg SageMakerConfig) *FlociContainer {
	c.sageMakerConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// SignerConfig configures SIGNER. Use DefaultSignerConfig for reference defaults.
type SignerConfig struct {
	Enabled         bool
	MockSigningJobs bool
}

func DefaultSignerConfig() SignerConfig { return SignerConfig{Enabled: true} }

func (c SignerConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_SIGNER_ENABLED", boolStr(c.Enabled))
	delete(t.envVars, "FLOCI_SERVICES_SIGNER_MOCK_SIGNING_JOBS")
	if c.Enabled && boolStr(c.MockSigningJobs) != "" {
		t.withEnv("FLOCI_SERVICES_SIGNER_MOCK_SIGNING_JOBS", boolStr(c.MockSigningJobs))
	}

}

// WithSignerConfig applies SIGNER configuration.
func (c *FlociContainer) WithSignerConfig(cfg SignerConfig) *FlociContainer {
	c.signerConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// RdsDataConfig configures RDS_DATA. Use DefaultRdsDataConfig for reference defaults.
type RdsDataConfig struct {
	Enabled                          bool
	TransactionTtlSeconds            int64
	DatabaseResumingExceptionEnabled bool
}

func DefaultRdsDataConfig() RdsDataConfig {
	return RdsDataConfig{Enabled: true, TransactionTtlSeconds: 180}
}

func (c RdsDataConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_RDS_DATA_ENABLED", boolStr(c.Enabled))
	delete(t.envVars, "FLOCI_SERVICES_RDS_DATA_TRANSACTION_TTL_SECONDS")
	if c.Enabled && strconv.FormatInt(c.TransactionTtlSeconds, 10) != "" {
		t.withEnv("FLOCI_SERVICES_RDS_DATA_TRANSACTION_TTL_SECONDS", strconv.FormatInt(c.TransactionTtlSeconds, 10))
	}
	delete(t.envVars, "FLOCI_SERVICES_RDS_DATA_DATABASE_RESUMING_EXCEPTION_ENABLED")
	if c.Enabled && boolStr(c.DatabaseResumingExceptionEnabled) != "" {
		t.withEnv("FLOCI_SERVICES_RDS_DATA_DATABASE_RESUMING_EXCEPTION_ENABLED", boolStr(c.DatabaseResumingExceptionEnabled))
	}

}

// WithRdsDataConfig applies RDS_DATA configuration.
func (c *FlociContainer) WithRdsDataConfig(cfg RdsDataConfig) *FlociContainer {
	c.rdsDataConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// EmrConfig configures EMR. Use DefaultEmrConfig for reference defaults.
type EmrConfig struct {
	Enabled                        bool
	DefaultReleaseLabel            string
	ClusterStartupDelaySeconds     int
	StepDurationSeconds            int
	ClusterTerminationDelaySeconds int
	RunnerMode                     string
	DockerNetwork                  string
	ImageTemplate                  string
	HiveImageTemplate              string
	YarnNodeMemoryMb               int
	YarnNodeVcores                 int
	YarnMaxWorkerNodes             int
	ReconcileContainersOnStartup   bool
	// PigEnabled adds Apache Pig, downloaded from PigUrls, to docker clusters whose
	// Applications name Pig, and runs their Pig steps on it.
	PigEnabled *bool
	// PigUrls are where Floci downloads Apache Pig's binary distribution from, the first that answers.
	PigUrls []string
	// PigSha256 is the SHA-256 of the distribution PigUrls name.
	PigSha256 string
	// TrinoEnabled runs Trino's coordinator on docker clusters whose Applications name Trino.
	TrinoEnabled *bool
	// TrinoImage is the image Trino runs from, %s standing for the release's Trino version.
	TrinoImage string
	// TrinoMemoryMb is the memory, in MiB, of the container Trino runs in.
	TrinoMemoryMb *int
}

func DefaultEmrConfig() EmrConfig {
	return EmrConfig{Enabled: true, DefaultReleaseLabel: "emr-7.5.0", RunnerMode: "immediate", YarnNodeMemoryMb: 4096, YarnNodeVcores: 4, YarnMaxWorkerNodes: 4, ReconcileContainersOnStartup: true,
		PigEnabled: value[bool](false),
		PigUrls: []string{
			"https://dlcdn.apache.org/pig/pig-0.18.0/pig-0.18.0.tar.gz",
			"https://archive.apache.org/dist/pig/pig-0.18.0/pig-0.18.0.tar.gz",
		},
		PigSha256:     "6845adb936a3c3bcc71451765953cae4103e410ba2f6c5a47cc9becade0a434a",
		TrinoEnabled:  value[bool](false),
		TrinoImage:    "trinodb/trino:%s",
		TrinoMemoryMb: value[int](2048),
	}
}

func (c EmrConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_EMR_ENABLED", boolStr(c.Enabled))
	delete(t.envVars, "FLOCI_SERVICES_EMR_DEFAULT_RELEASE_LABEL")
	if c.Enabled && c.DefaultReleaseLabel != "" {
		t.withEnv("FLOCI_SERVICES_EMR_DEFAULT_RELEASE_LABEL", c.DefaultReleaseLabel)
	}
	delete(t.envVars, "FLOCI_SERVICES_EMR_CLUSTER_STARTUP_DELAY_SECONDS")
	if c.Enabled && strconv.Itoa(c.ClusterStartupDelaySeconds) != "" {
		t.withEnv("FLOCI_SERVICES_EMR_CLUSTER_STARTUP_DELAY_SECONDS", strconv.Itoa(c.ClusterStartupDelaySeconds))
	}
	delete(t.envVars, "FLOCI_SERVICES_EMR_STEP_DURATION_SECONDS")
	if c.Enabled && strconv.Itoa(c.StepDurationSeconds) != "" {
		t.withEnv("FLOCI_SERVICES_EMR_STEP_DURATION_SECONDS", strconv.Itoa(c.StepDurationSeconds))
	}
	delete(t.envVars, "FLOCI_SERVICES_EMR_CLUSTER_TERMINATION_DELAY_SECONDS")
	if c.Enabled && strconv.Itoa(c.ClusterTerminationDelaySeconds) != "" {
		t.withEnv("FLOCI_SERVICES_EMR_CLUSTER_TERMINATION_DELAY_SECONDS", strconv.Itoa(c.ClusterTerminationDelaySeconds))
	}
	delete(t.envVars, "FLOCI_SERVICES_EMR_RUNNER_MODE")
	if c.Enabled && c.RunnerMode != "" {
		t.withEnv("FLOCI_SERVICES_EMR_RUNNER_MODE", c.RunnerMode)
	}
	delete(t.envVars, "FLOCI_SERVICES_EMR_DOCKER_NETWORK")
	if c.Enabled && c.DockerNetwork != "" {
		t.withEnv("FLOCI_SERVICES_EMR_DOCKER_NETWORK", c.DockerNetwork)
	}
	delete(t.envVars, "FLOCI_SERVICES_EMR_IMAGE_TEMPLATE")
	if c.Enabled && c.ImageTemplate != "" {
		t.withEnv("FLOCI_SERVICES_EMR_IMAGE_TEMPLATE", c.ImageTemplate)
	}
	delete(t.envVars, "FLOCI_SERVICES_EMR_HIVE_IMAGE_TEMPLATE")
	if c.Enabled && c.HiveImageTemplate != "" {
		t.withEnv("FLOCI_SERVICES_EMR_HIVE_IMAGE_TEMPLATE", c.HiveImageTemplate)
	}
	delete(t.envVars, "FLOCI_SERVICES_EMR_YARN_NODE_MEMORY_MB")
	if c.Enabled && strconv.Itoa(c.YarnNodeMemoryMb) != "" {
		t.withEnv("FLOCI_SERVICES_EMR_YARN_NODE_MEMORY_MB", strconv.Itoa(c.YarnNodeMemoryMb))
	}
	delete(t.envVars, "FLOCI_SERVICES_EMR_YARN_NODE_VCORES")
	if c.Enabled && strconv.Itoa(c.YarnNodeVcores) != "" {
		t.withEnv("FLOCI_SERVICES_EMR_YARN_NODE_VCORES", strconv.Itoa(c.YarnNodeVcores))
	}
	delete(t.envVars, "FLOCI_SERVICES_EMR_YARN_MAX_WORKER_NODES")
	if c.Enabled && strconv.Itoa(c.YarnMaxWorkerNodes) != "" {
		t.withEnv("FLOCI_SERVICES_EMR_YARN_MAX_WORKER_NODES", strconv.Itoa(c.YarnMaxWorkerNodes))
	}
	delete(t.envVars, "FLOCI_SERVICES_EMR_RECONCILE_CONTAINERS_ON_STARTUP")
	if c.Enabled && boolStr(c.ReconcileContainersOnStartup) != "" {
		t.withEnv("FLOCI_SERVICES_EMR_RECONCILE_CONTAINERS_ON_STARTUP", boolStr(c.ReconcileContainersOnStartup))
	}
	delete(t.envVars, "FLOCI_SERVICES_EMR_PIG_ENABLED")
	if c.Enabled && optionalBool(c.PigEnabled) != "" {
		t.withEnv("FLOCI_SERVICES_EMR_PIG_ENABLED", optionalBool(c.PigEnabled))
	}
	delete(t.envVars, "FLOCI_SERVICES_EMR_PIG_URLS")
	if c.Enabled && len(c.PigUrls) > 0 {
		t.withEnv("FLOCI_SERVICES_EMR_PIG_URLS", strings.Join(c.PigUrls, ","))
	}
	delete(t.envVars, "FLOCI_SERVICES_EMR_PIG_SHA256")
	if c.Enabled && c.PigSha256 != "" {
		t.withEnv("FLOCI_SERVICES_EMR_PIG_SHA256", c.PigSha256)
	}
	delete(t.envVars, "FLOCI_SERVICES_EMR_TRINO_ENABLED")
	if c.Enabled && optionalBool(c.TrinoEnabled) != "" {
		t.withEnv("FLOCI_SERVICES_EMR_TRINO_ENABLED", optionalBool(c.TrinoEnabled))
	}
	delete(t.envVars, "FLOCI_SERVICES_EMR_TRINO_IMAGE")
	if c.Enabled && c.TrinoImage != "" {
		t.withEnv("FLOCI_SERVICES_EMR_TRINO_IMAGE", c.TrinoImage)
	}
	delete(t.envVars, "FLOCI_SERVICES_EMR_TRINO_MEMORY_MB")
	if c.Enabled && optionalInt(c.TrinoMemoryMb) != "" {
		t.withEnv("FLOCI_SERVICES_EMR_TRINO_MEMORY_MB", optionalInt(c.TrinoMemoryMb))
	}

}

// WithEmrConfig applies EMR configuration.
func (c *FlociContainer) WithEmrConfig(cfg EmrConfig) *FlociContainer {
	c.emrConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// BcmDataExportsConfig configures BCM_DATA_EXPORTS. Use DefaultBcmDataExportsConfig for reference defaults.
type BcmDataExportsConfig struct {
	Enabled  bool
	EmitMode string
}

func DefaultBcmDataExportsConfig() BcmDataExportsConfig {
	return BcmDataExportsConfig{Enabled: true, EmitMode: "synchronous"}
}

func (c BcmDataExportsConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_BCM_DATA_EXPORTS_ENABLED", boolStr(c.Enabled))
	delete(t.envVars, "FLOCI_SERVICES_BCM_DATA_EXPORTS_EMIT_MODE")
	if c.Enabled && c.EmitMode != "" {
		t.withEnv("FLOCI_SERVICES_BCM_DATA_EXPORTS_EMIT_MODE", c.EmitMode)
	}

}

// WithBcmDataExportsConfig applies BCM_DATA_EXPORTS configuration.
func (c *FlociContainer) WithBcmDataExportsConfig(cfg BcmDataExportsConfig) *FlociContainer {
	c.bcmDataExportsConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// QuickSightConfig configures QUICKSIGHT. Use DefaultQuickSightConfig for reference defaults.
type QuickSightConfig struct {
	Enabled      bool
	EmbedBaseUrl string
}

func DefaultQuickSightConfig() QuickSightConfig { return QuickSightConfig{Enabled: true} }

func (c QuickSightConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_QUICKSIGHT_ENABLED", boolStr(c.Enabled))
	delete(t.envVars, "FLOCI_SERVICES_QUICKSIGHT_EMBED_BASE_URL")
	if c.Enabled && c.EmbedBaseUrl != "" {
		t.withEnv("FLOCI_SERVICES_QUICKSIGHT_EMBED_BASE_URL", c.EmbedBaseUrl)
	}

}

// WithQuickSightConfig applies QUICKSIGHT configuration.
func (c *FlociContainer) WithQuickSightConfig(cfg QuickSightConfig) *FlociContainer {
	c.quickSightConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// CloudMapConfig configures CLOUDMAP. Use DefaultCloudMapConfig for reference defaults.
type CloudMapConfig struct {
	Enabled                         bool
	OperationCompletionDelaySeconds int
}

func DefaultCloudMapConfig() CloudMapConfig { return CloudMapConfig{Enabled: true} }

func (c CloudMapConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_CLOUDMAP_ENABLED", boolStr(c.Enabled))
	delete(t.envVars, "FLOCI_SERVICES_CLOUDMAP_OPERATION_COMPLETION_DELAY_SECONDS")
	if c.Enabled && strconv.Itoa(c.OperationCompletionDelaySeconds) != "" {
		t.withEnv("FLOCI_SERVICES_CLOUDMAP_OPERATION_COMPLETION_DELAY_SECONDS", strconv.Itoa(c.OperationCompletionDelaySeconds))
	}

}

// WithCloudMapConfig applies CLOUDMAP configuration.
func (c *FlociContainer) WithCloudMapConfig(cfg CloudMapConfig) *FlociContainer {
	c.cloudMapConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// CloudControlConfig configures CLOUDCONTROL. Use DefaultCloudControlConfig for reference defaults.
type CloudControlConfig struct {
	Enabled             bool
	CreateWorkerThreads int
	CreateQueueCapacity int
}

func DefaultCloudControlConfig() CloudControlConfig {
	return CloudControlConfig{Enabled: true, CreateWorkerThreads: 4, CreateQueueCapacity: 64}
}

func (c CloudControlConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_CLOUDCONTROL_ENABLED", boolStr(c.Enabled))
	delete(t.envVars, "FLOCI_SERVICES_CLOUDCONTROL_CREATE_WORKER_THREADS")
	if c.Enabled && strconv.Itoa(c.CreateWorkerThreads) != "" {
		t.withEnv("FLOCI_SERVICES_CLOUDCONTROL_CREATE_WORKER_THREADS", strconv.Itoa(c.CreateWorkerThreads))
	}
	delete(t.envVars, "FLOCI_SERVICES_CLOUDCONTROL_CREATE_QUEUE_CAPACITY")
	if c.Enabled && strconv.Itoa(c.CreateQueueCapacity) != "" {
		t.withEnv("FLOCI_SERVICES_CLOUDCONTROL_CREATE_QUEUE_CAPACITY", strconv.Itoa(c.CreateQueueCapacity))
	}

}

// WithCloudControlConfig applies CLOUDCONTROL configuration.
func (c *FlociContainer) WithCloudControlConfig(cfg CloudControlConfig) *FlociContainer {
	c.cloudControlConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// DsqlConfig configures DSQL. Use DefaultDsqlConfig for reference defaults.
type DsqlConfig struct {
	Enabled        bool
	Mock           bool
	Port           int
	EndpointSuffix string
	Image          string
	DockerNetwork  string
	// Backend is where cluster databases live: DsqlBackendDocker ("docker") runs a PostgreSQL
	// container per cluster and needs the Docker socket; DsqlBackendExternal ("external") uses
	// one PostgreSQL server that already runs, set with ExternalHost and the other External fields.
	Backend string
	// ExternalHost is the host of the external backend's PostgreSQL server; required with that backend.
	ExternalHost string
	// ExternalPort is the port of the external backend's PostgreSQL server.
	ExternalPort *int
	// ExternalDatabase is the maintenance database Floci connects to on the external server.
	ExternalDatabase string
	// ExternalUsername is the role Floci connects to the external server as; it must be a superuser.
	ExternalUsername string
	// ExternalPassword is the password of ExternalUsername; empty when the server trusts the connection.
	ExternalPassword string
}

// Values of DsqlConfig.Backend.
const (
	DsqlBackendDocker   = "docker"
	DsqlBackendExternal = "external"
)

func DefaultDsqlConfig() DsqlConfig {
	return DsqlConfig{Enabled: true, Port: 5432, EndpointSuffix: "localhost.floci.io", Image: "postgres:16-alpine",
		Backend:          DsqlBackendDocker,
		ExternalPort:     value[int](5432),
		ExternalDatabase: "postgres",
		ExternalUsername: "postgres",
	}
}

func (c DsqlConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_DSQL_ENABLED", boolStr(c.Enabled))
	delete(t.envVars, "FLOCI_SERVICES_DSQL_MOCK")
	if c.Enabled && boolStr(c.Mock) != "" {
		t.withEnv("FLOCI_SERVICES_DSQL_MOCK", boolStr(c.Mock))
	}
	delete(t.envVars, "FLOCI_SERVICES_DSQL_PORT")
	if c.Enabled && strconv.Itoa(c.Port) != "" {
		t.withEnv("FLOCI_SERVICES_DSQL_PORT", strconv.Itoa(c.Port))
	}
	delete(t.envVars, "FLOCI_SERVICES_DSQL_ENDPOINT_SUFFIX")
	if c.Enabled && c.EndpointSuffix != "" {
		t.withEnv("FLOCI_SERVICES_DSQL_ENDPOINT_SUFFIX", c.EndpointSuffix)
	}
	delete(t.envVars, "FLOCI_SERVICES_DSQL_IMAGE")
	if c.Enabled && c.Image != "" {
		t.withEnv("FLOCI_SERVICES_DSQL_IMAGE", c.Image)
	}
	delete(t.envVars, "FLOCI_SERVICES_DSQL_DOCKER_NETWORK")
	if c.Enabled && c.DockerNetwork != "" {
		t.withEnv("FLOCI_SERVICES_DSQL_DOCKER_NETWORK", c.DockerNetwork)
	}
	delete(t.envVars, "FLOCI_SERVICES_DSQL_BACKEND")
	if c.Enabled && c.Backend != "" {
		t.withEnv("FLOCI_SERVICES_DSQL_BACKEND", c.Backend)
	}
	delete(t.envVars, "FLOCI_SERVICES_DSQL_EXTERNAL_HOST")
	if c.Enabled && c.ExternalHost != "" {
		t.withEnv("FLOCI_SERVICES_DSQL_EXTERNAL_HOST", c.ExternalHost)
	}
	delete(t.envVars, "FLOCI_SERVICES_DSQL_EXTERNAL_PORT")
	if c.Enabled && optionalInt(c.ExternalPort) != "" {
		t.withEnv("FLOCI_SERVICES_DSQL_EXTERNAL_PORT", optionalInt(c.ExternalPort))
	}
	delete(t.envVars, "FLOCI_SERVICES_DSQL_EXTERNAL_DATABASE")
	if c.Enabled && c.ExternalDatabase != "" {
		t.withEnv("FLOCI_SERVICES_DSQL_EXTERNAL_DATABASE", c.ExternalDatabase)
	}
	delete(t.envVars, "FLOCI_SERVICES_DSQL_EXTERNAL_USERNAME")
	if c.Enabled && c.ExternalUsername != "" {
		t.withEnv("FLOCI_SERVICES_DSQL_EXTERNAL_USERNAME", c.ExternalUsername)
	}
	delete(t.envVars, "FLOCI_SERVICES_DSQL_EXTERNAL_PASSWORD")
	if c.Enabled && c.ExternalPassword != "" {
		t.withEnv("FLOCI_SERVICES_DSQL_EXTERNAL_PASSWORD", c.ExternalPassword)
	}

}

// WithDsqlConfig applies DSQL configuration.
func (c *FlociContainer) WithDsqlConfig(cfg DsqlConfig) *FlociContainer {
	c.dsqlConfig = cfg
	cfg.applyEnvVars(c)
	c.refreshExposedPorts()
	return c
}

func (c DsqlConfig) applyExposedPorts(t *FlociContainer) {
	if c.Enabled && !c.Mock {
		t.withPort(c.Port)
	}
}

// ElbConfig configures ELB. Use DefaultElbConfig for reference defaults.
type ElbConfig struct {
	Enabled bool
	Mock    bool
}

func DefaultElbConfig() ElbConfig { return ElbConfig{Enabled: true} }

func (c ElbConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_ELB_ENABLED", boolStr(c.Enabled))
	delete(t.envVars, "FLOCI_SERVICES_ELB_MOCK")
	if c.Enabled && boolStr(c.Mock) != "" {
		t.withEnv("FLOCI_SERVICES_ELB_MOCK", boolStr(c.Mock))
	}

}

// WithElbConfig applies ELB configuration.
func (c *FlociContainer) WithElbConfig(cfg ElbConfig) *FlociContainer {
	c.elbConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// IotConfig configures IOT. Use DefaultIotConfig for reference defaults.
type IotConfig struct {
	Enabled         bool
	MqttEnabled     bool
	MqttAutoStart   bool
	MqttHost        string
	MqttPort        int
	RuleSqlStrict   bool
	EndpointAddress string
	MqttTlsPort     int
}

func DefaultIotConfig() IotConfig {
	return IotConfig{Enabled: true, MqttEnabled: true, MqttHost: "0.0.0.0", MqttPort: 1883, MqttTlsPort: 8883}
}

func (c IotConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_IOT_ENABLED", boolStr(c.Enabled))
	delete(t.envVars, "FLOCI_SERVICES_IOT_MQTT_ENABLED")
	if c.Enabled && boolStr(c.MqttEnabled) != "" {
		t.withEnv("FLOCI_SERVICES_IOT_MQTT_ENABLED", boolStr(c.MqttEnabled))
	}
	delete(t.envVars, "FLOCI_SERVICES_IOT_MQTT_AUTO_START")
	if c.Enabled && boolStr(c.MqttAutoStart) != "" {
		t.withEnv("FLOCI_SERVICES_IOT_MQTT_AUTO_START", boolStr(c.MqttAutoStart))
	}
	delete(t.envVars, "FLOCI_SERVICES_IOT_MQTT_HOST")
	if c.Enabled && c.MqttHost != "" {
		t.withEnv("FLOCI_SERVICES_IOT_MQTT_HOST", c.MqttHost)
	}
	delete(t.envVars, "FLOCI_SERVICES_IOT_MQTT_PORT")
	if c.Enabled && strconv.Itoa(c.MqttPort) != "" {
		t.withEnv("FLOCI_SERVICES_IOT_MQTT_PORT", strconv.Itoa(c.MqttPort))
	}
	delete(t.envVars, "FLOCI_SERVICES_IOT_RULE_SQL_STRICT")
	if c.Enabled && boolStr(c.RuleSqlStrict) != "" {
		t.withEnv("FLOCI_SERVICES_IOT_RULE_SQL_STRICT", boolStr(c.RuleSqlStrict))
	}
	delete(t.envVars, "FLOCI_SERVICES_IOT_ENDPOINT_ADDRESS")
	if c.Enabled && c.EndpointAddress != "" {
		t.withEnv("FLOCI_SERVICES_IOT_ENDPOINT_ADDRESS", c.EndpointAddress)
	}
	delete(t.envVars, "FLOCI_SERVICES_IOT_MQTT_TLS_PORT")
	if c.Enabled && strconv.Itoa(c.MqttTlsPort) != "" {
		t.withEnv("FLOCI_SERVICES_IOT_MQTT_TLS_PORT", strconv.Itoa(c.MqttTlsPort))
	}

}

// WithIotConfig applies IOT configuration.
func (c *FlociContainer) WithIotConfig(cfg IotConfig) *FlociContainer {
	c.iotConfig = cfg
	cfg.applyEnvVars(c)
	c.refreshExposedPorts()
	return c
}

func (c IotConfig) applyExposedPorts(t *FlociContainer) {
	if c.Enabled && c.MqttEnabled {
		t.withPort(c.MqttPort)
		if c.MqttTlsPort > 0 && strings.EqualFold(t.envVars["FLOCI_TLS_ENABLED"], "true") {
			t.withPort(c.MqttTlsPort)
		}
	}
}

// SsoOidcConfig configures SSOOIDC. Use DefaultSsoOidcConfig for reference defaults.
type SsoOidcConfig struct {
	Enabled          bool
	LocalPrincipalId string
}

func DefaultSsoOidcConfig() SsoOidcConfig { return SsoOidcConfig{Enabled: true} }

func (c SsoOidcConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_SSOOIDC_ENABLED", boolStr(c.Enabled))
	delete(t.envVars, "FLOCI_SERVICES_SSOOIDC_LOCAL_PRINCIPAL_ID")
	if c.Enabled && c.LocalPrincipalId != "" {
		t.withEnv("FLOCI_SERVICES_SSOOIDC_LOCAL_PRINCIPAL_ID", c.LocalPrincipalId)
	}

}

// WithSsoOidcConfig applies SSOOIDC configuration.
func (c *FlociContainer) WithSsoOidcConfig(cfg SsoOidcConfig) *FlociContainer {
	c.ssoOidcConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// BackupConfig configures BACKUP. Use DefaultBackupConfig for reference defaults.
type BackupConfig struct {
	Enabled                   bool
	JobCompletionDelaySeconds int
}

func DefaultBackupConfig() BackupConfig {
	return BackupConfig{Enabled: true, JobCompletionDelaySeconds: 3}
}

func (c BackupConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_BACKUP_ENABLED", boolStr(c.Enabled))
	delete(t.envVars, "FLOCI_SERVICES_BACKUP_JOB_COMPLETION_DELAY_SECONDS")
	if c.Enabled && strconv.Itoa(c.JobCompletionDelaySeconds) != "" {
		t.withEnv("FLOCI_SERVICES_BACKUP_JOB_COMPLETION_DELAY_SECONDS", strconv.Itoa(c.JobCompletionDelaySeconds))
	}

}

// WithBackupConfig applies BACKUP configuration.
func (c *FlociContainer) WithBackupConfig(cfg BackupConfig) *FlociContainer {
	c.backupConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// AppSyncConfig configures APPSYNC. Use DefaultAppSyncConfig for reference defaults.
type AppSyncConfig struct {
	Enabled                            bool
	SchemaWorkerThreads                int
	SchemaWorkerShutdownTimeoutSeconds int
	VtlMaxLoops                        int
	VtlMaxOutputChars                  int
	VtlTimeoutMillis                   int64
	GraphqlUrl                         string
	GraphqlImage                       string
	JsRuntimeEnabled                   bool
	JsRuntimeUrl                       string
	JsRuntimeImage                     string
	JsRuntimeContainerName             string
	JsRuntimePort                      int
	JsRuntimeStartTimeoutSeconds       int
	JsRuntimeEvaluationTimeoutSeconds  int
	JsRuntimeEnforceAppsyncSubset      bool
	JsRuntimeKeepRunningOnShutdown     bool
	JsRuntimeDockerNetwork             string
}

func DefaultAppSyncConfig() AppSyncConfig {
	return AppSyncConfig{Enabled: true, SchemaWorkerThreads: 4, SchemaWorkerShutdownTimeoutSeconds: 30, VtlMaxLoops: 10000, VtlMaxOutputChars: 1048576, VtlTimeoutMillis: 5000, GraphqlImage: "floci/floci-sidecar-graphql:0.2.0", JsRuntimeEnabled: true, JsRuntimeImage: "node:22-alpine", JsRuntimeContainerName: "appsync-js-runtime", JsRuntimeStartTimeoutSeconds: 60, JsRuntimeEvaluationTimeoutSeconds: 30, JsRuntimeEnforceAppsyncSubset: true}
}

func (c AppSyncConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_APPSYNC_ENABLED", boolStr(c.Enabled))
	delete(t.envVars, "FLOCI_SERVICES_APPSYNC_SCHEMA_WORKER_THREADS")
	if c.Enabled && strconv.Itoa(c.SchemaWorkerThreads) != "" {
		t.withEnv("FLOCI_SERVICES_APPSYNC_SCHEMA_WORKER_THREADS", strconv.Itoa(c.SchemaWorkerThreads))
	}
	delete(t.envVars, "FLOCI_SERVICES_APPSYNC_SCHEMA_WORKER_SHUTDOWN_TIMEOUT_SECONDS")
	if c.Enabled && strconv.Itoa(c.SchemaWorkerShutdownTimeoutSeconds) != "" {
		t.withEnv("FLOCI_SERVICES_APPSYNC_SCHEMA_WORKER_SHUTDOWN_TIMEOUT_SECONDS", strconv.Itoa(c.SchemaWorkerShutdownTimeoutSeconds))
	}
	delete(t.envVars, "FLOCI_SERVICES_APPSYNC_VTL_MAX_LOOPS")
	if c.Enabled && strconv.Itoa(c.VtlMaxLoops) != "" {
		t.withEnv("FLOCI_SERVICES_APPSYNC_VTL_MAX_LOOPS", strconv.Itoa(c.VtlMaxLoops))
	}
	delete(t.envVars, "FLOCI_SERVICES_APPSYNC_VTL_MAX_OUTPUT_CHARS")
	if c.Enabled && strconv.Itoa(c.VtlMaxOutputChars) != "" {
		t.withEnv("FLOCI_SERVICES_APPSYNC_VTL_MAX_OUTPUT_CHARS", strconv.Itoa(c.VtlMaxOutputChars))
	}
	delete(t.envVars, "FLOCI_SERVICES_APPSYNC_VTL_TIMEOUT_MILLIS")
	if c.Enabled && strconv.FormatInt(c.VtlTimeoutMillis, 10) != "" {
		t.withEnv("FLOCI_SERVICES_APPSYNC_VTL_TIMEOUT_MILLIS", strconv.FormatInt(c.VtlTimeoutMillis, 10))
	}
	delete(t.envVars, "FLOCI_SERVICES_APPSYNC_GRAPHQL_URL")
	if c.Enabled && c.GraphqlUrl != "" {
		t.withEnv("FLOCI_SERVICES_APPSYNC_GRAPHQL_URL", c.GraphqlUrl)
	}
	delete(t.envVars, "FLOCI_SERVICES_APPSYNC_GRAPHQL_IMAGE")
	if c.Enabled && c.GraphqlImage != "" {
		t.withEnv("FLOCI_SERVICES_APPSYNC_GRAPHQL_IMAGE", c.GraphqlImage)
	}
	delete(t.envVars, "FLOCI_SERVICES_APPSYNC_JS_RUNTIME_ENABLED")
	if c.Enabled && boolStr(c.JsRuntimeEnabled) != "" {
		t.withEnv("FLOCI_SERVICES_APPSYNC_JS_RUNTIME_ENABLED", boolStr(c.JsRuntimeEnabled))
	}
	delete(t.envVars, "FLOCI_SERVICES_APPSYNC_JS_RUNTIME_URL")
	if c.Enabled && c.JsRuntimeUrl != "" {
		t.withEnv("FLOCI_SERVICES_APPSYNC_JS_RUNTIME_URL", c.JsRuntimeUrl)
	}
	delete(t.envVars, "FLOCI_SERVICES_APPSYNC_JS_RUNTIME_IMAGE")
	if c.Enabled && c.JsRuntimeImage != "" {
		t.withEnv("FLOCI_SERVICES_APPSYNC_JS_RUNTIME_IMAGE", c.JsRuntimeImage)
	}
	delete(t.envVars, "FLOCI_SERVICES_APPSYNC_JS_RUNTIME_CONTAINER_NAME")
	if c.Enabled && c.JsRuntimeContainerName != "" {
		t.withEnv("FLOCI_SERVICES_APPSYNC_JS_RUNTIME_CONTAINER_NAME", c.JsRuntimeContainerName)
	}
	delete(t.envVars, "FLOCI_SERVICES_APPSYNC_JS_RUNTIME_PORT")
	if c.Enabled && strconv.Itoa(c.JsRuntimePort) != "" {
		t.withEnv("FLOCI_SERVICES_APPSYNC_JS_RUNTIME_PORT", strconv.Itoa(c.JsRuntimePort))
	}
	delete(t.envVars, "FLOCI_SERVICES_APPSYNC_JS_RUNTIME_START_TIMEOUT_SECONDS")
	if c.Enabled && strconv.Itoa(c.JsRuntimeStartTimeoutSeconds) != "" {
		t.withEnv("FLOCI_SERVICES_APPSYNC_JS_RUNTIME_START_TIMEOUT_SECONDS", strconv.Itoa(c.JsRuntimeStartTimeoutSeconds))
	}
	delete(t.envVars, "FLOCI_SERVICES_APPSYNC_JS_RUNTIME_EVALUATION_TIMEOUT_SECONDS")
	if c.Enabled && strconv.Itoa(c.JsRuntimeEvaluationTimeoutSeconds) != "" {
		t.withEnv("FLOCI_SERVICES_APPSYNC_JS_RUNTIME_EVALUATION_TIMEOUT_SECONDS", strconv.Itoa(c.JsRuntimeEvaluationTimeoutSeconds))
	}
	delete(t.envVars, "FLOCI_SERVICES_APPSYNC_JS_RUNTIME_ENFORCE_APPSYNC_SUBSET")
	if c.Enabled && boolStr(c.JsRuntimeEnforceAppsyncSubset) != "" {
		t.withEnv("FLOCI_SERVICES_APPSYNC_JS_RUNTIME_ENFORCE_APPSYNC_SUBSET", boolStr(c.JsRuntimeEnforceAppsyncSubset))
	}
	delete(t.envVars, "FLOCI_SERVICES_APPSYNC_JS_RUNTIME_KEEP_RUNNING_ON_SHUTDOWN")
	if c.Enabled && boolStr(c.JsRuntimeKeepRunningOnShutdown) != "" {
		t.withEnv("FLOCI_SERVICES_APPSYNC_JS_RUNTIME_KEEP_RUNNING_ON_SHUTDOWN", boolStr(c.JsRuntimeKeepRunningOnShutdown))
	}
	delete(t.envVars, "FLOCI_SERVICES_APPSYNC_JS_RUNTIME_DOCKER_NETWORK")
	if c.Enabled && c.JsRuntimeDockerNetwork != "" {
		t.withEnv("FLOCI_SERVICES_APPSYNC_JS_RUNTIME_DOCKER_NETWORK", c.JsRuntimeDockerNetwork)
	}

}

// WithAppSyncConfig applies APPSYNC configuration.
func (c *FlociContainer) WithAppSyncConfig(cfg AppSyncConfig) *FlociContainer {
	c.appSyncConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// Route53Config configures ROUTE53. Use DefaultRoute53Config for reference defaults.
type Route53Config struct {
	Enabled                           bool
	DefaultNameserver1                string
	DefaultNameserver2                string
	DefaultNameserver3                string
	DefaultNameserver4                string
	VpcAssociationControlPlaneDelayMs int64
}

func DefaultRoute53Config() Route53Config { return Route53Config{Enabled: true} }

func (c Route53Config) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_ROUTE53_ENABLED", boolStr(c.Enabled))
	delete(t.envVars, "FLOCI_SERVICES_ROUTE53_DEFAULT_NAMESERVER_1")
	if c.Enabled && c.DefaultNameserver1 != "" {
		t.withEnv("FLOCI_SERVICES_ROUTE53_DEFAULT_NAMESERVER_1", c.DefaultNameserver1)
	}
	delete(t.envVars, "FLOCI_SERVICES_ROUTE53_DEFAULT_NAMESERVER_2")
	if c.Enabled && c.DefaultNameserver2 != "" {
		t.withEnv("FLOCI_SERVICES_ROUTE53_DEFAULT_NAMESERVER_2", c.DefaultNameserver2)
	}
	delete(t.envVars, "FLOCI_SERVICES_ROUTE53_DEFAULT_NAMESERVER_3")
	if c.Enabled && c.DefaultNameserver3 != "" {
		t.withEnv("FLOCI_SERVICES_ROUTE53_DEFAULT_NAMESERVER_3", c.DefaultNameserver3)
	}
	delete(t.envVars, "FLOCI_SERVICES_ROUTE53_DEFAULT_NAMESERVER_4")
	if c.Enabled && c.DefaultNameserver4 != "" {
		t.withEnv("FLOCI_SERVICES_ROUTE53_DEFAULT_NAMESERVER_4", c.DefaultNameserver4)
	}
	delete(t.envVars, "FLOCI_SERVICES_ROUTE53_VPC_ASSOCIATION_CONTROL_PLANE_DELAY_MS")
	if c.Enabled && strconv.FormatInt(c.VpcAssociationControlPlaneDelayMs, 10) != "" {
		t.withEnv("FLOCI_SERVICES_ROUTE53_VPC_ASSOCIATION_CONTROL_PLANE_DELAY_MS", strconv.FormatInt(c.VpcAssociationControlPlaneDelayMs, 10))
	}

}

// WithRoute53Config applies ROUTE53 configuration.
func (c *FlociContainer) WithRoute53Config(cfg Route53Config) *FlociContainer {
	c.route53Config = cfg
	cfg.applyEnvVars(c)
	return c
}

// ApplicationAutoScalingConfig configures APPLICATIONAUTOSCALING. Use DefaultApplicationAutoScalingConfig for reference defaults.
type ApplicationAutoScalingConfig struct {
	Enabled                        bool
	ScheduledActionIntervalSeconds int64
}

func DefaultApplicationAutoScalingConfig() ApplicationAutoScalingConfig {
	return ApplicationAutoScalingConfig{Enabled: true, ScheduledActionIntervalSeconds: 1}
}

func (c ApplicationAutoScalingConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_APPLICATIONAUTOSCALING_ENABLED", boolStr(c.Enabled))
	delete(t.envVars, "FLOCI_SERVICES_APPLICATIONAUTOSCALING_SCHEDULED_ACTION_INTERVAL_SECONDS")
	if c.Enabled && strconv.FormatInt(c.ScheduledActionIntervalSeconds, 10) != "" {
		t.withEnv("FLOCI_SERVICES_APPLICATIONAUTOSCALING_SCHEDULED_ACTION_INTERVAL_SECONDS", strconv.FormatInt(c.ScheduledActionIntervalSeconds, 10))
	}

}

// WithApplicationAutoScalingConfig applies APPLICATIONAUTOSCALING configuration.
func (c *FlociContainer) WithApplicationAutoScalingConfig(cfg ApplicationAutoScalingConfig) *FlociContainer {
	c.applicationAutoScalingConfig = cfg
	cfg.applyEnvVars(c)
	return c
}
