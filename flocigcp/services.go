package flocigcp

import (
	"strconv"
	"strings"
	"time"
)

func boolStr(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

// setting is one service setting other than ENABLED; an empty value leaves the emulator's default.
type setting struct{ name, value string }

// applyService emits <prefix>SERVICES_<token>_ENABLED always and the other settings only while
// the service is enabled, dropping what an earlier config of the same service set.
func (c *builder) applyService(token string, enabled bool, settings ...setting) {
	c.withEnv(gcpDescriptor.ServiceEnv(token, "ENABLED"), boolStr(enabled))
	for _, s := range settings {
		key := gcpDescriptor.ServiceEnv(token, s.name)
		if enabled && s.value != "" {
			c.withEnv(key, s.value)
		} else {
			delete(c.envVars, key)
		}
	}
}

// service is one Floci GCP service: its token in FLOCI_GCP_SERVICES_<token>_ENABLED and whether it
// has a mock switch (FLOCI_GCP_SERVICES_<token>_MOCK, false by default). The list mirrors ServicesConfig
// in the emulator's EmulatorConfig.
type service struct {
	token    string
	mockable bool
}

var services = []service{
	{token: "CLOUDBILLING"},
	{token: "COMPUTE", mockable: true},
	{token: "GCS"},
	{token: "PUBSUB"},
	{token: "FIRESTORE"},
	{token: "DATASTORE"},
	{token: "IAM"},
	{token: "IAMCREDENTIALS"},
	{token: "STS"},
	{token: "SECRETMANAGER"},
	{token: "LOGGING"},
	{token: "KMS"},
	{token: "KAFKA", mockable: true},
	{token: "CLOUDSQL", mockable: true},
	{token: "CLOUDTASKS"},
	{token: "CLOUDRUN", mockable: true},
	{token: "CLOUDFUNCTIONS"},
	{token: "MONITORING"},
	{token: "SCHEDULER"},
	{token: "EVENTARC"},
	{token: "GKE", mockable: true},
	{token: "SERVICEUSAGE"},
	{token: "RESOURCEMANAGER"},
	{token: "FIREBASEAUTH"},
	{token: "BIGQUERY", mockable: true},
}

// ComputeConfig configures the Compute Engine service.

// PubSubConfig configures the Pub/Sub service.
type PubSubConfig struct {
	Enabled bool
}

func DefaultPubSubConfig() PubSubConfig { return PubSubConfig{Enabled: true} }

func (c PubSubConfig) applyEnvVars(t *builder) {
	t.applyService("PUBSUB", c.Enabled)
}

// FirestoreConfig configures the Firestore service.
type FirestoreConfig struct {
	Enabled bool
}

func DefaultFirestoreConfig() FirestoreConfig { return FirestoreConfig{Enabled: true} }

func (c FirestoreConfig) applyEnvVars(t *builder) {
	t.applyService("FIRESTORE", c.Enabled)
}

// DatastoreConfig configures the Datastore service.
type DatastoreConfig struct {
	Enabled bool
}

func DefaultDatastoreConfig() DatastoreConfig { return DatastoreConfig{Enabled: true} }

func (c DatastoreConfig) applyEnvVars(t *builder) {
	t.applyService("DATASTORE", c.Enabled)
}

// IamCredentialsConfig configures the IAM Service Account Credentials service.
type IamCredentialsConfig struct {
	Enabled bool
}

func DefaultIamCredentialsConfig() IamCredentialsConfig { return IamCredentialsConfig{Enabled: true} }

func (c IamCredentialsConfig) applyEnvVars(t *builder) {
	t.applyService("IAMCREDENTIALS", c.Enabled)
}

// StsConfig configures the Security Token Service service.
type StsConfig struct {
	Enabled bool
}

func DefaultStsConfig() StsConfig { return StsConfig{Enabled: true} }

func (c StsConfig) applyEnvVars(t *builder) {
	t.applyService("STS", c.Enabled)
}

// SecretManagerConfig configures the Secret Manager service.
type SecretManagerConfig struct {
	Enabled bool
}

func DefaultSecretManagerConfig() SecretManagerConfig { return SecretManagerConfig{Enabled: true} }

func (c SecretManagerConfig) applyEnvVars(t *builder) {
	t.applyService("SECRETMANAGER", c.Enabled)
}

// LoggingConfig configures the Cloud Logging service.
type LoggingConfig struct {
	Enabled bool
}

func DefaultLoggingConfig() LoggingConfig { return LoggingConfig{Enabled: true} }

func (c LoggingConfig) applyEnvVars(t *builder) {
	t.applyService("LOGGING", c.Enabled)
}

// KmsConfig configures the Cloud KMS service.
type KmsConfig struct {
	Enabled bool
}

func DefaultKmsConfig() KmsConfig { return KmsConfig{Enabled: true} }

func (c KmsConfig) applyEnvVars(t *builder) {
	t.applyService("KMS", c.Enabled)
}

// CloudTasksConfig configures the Cloud Tasks service.
type CloudTasksConfig struct {
	Enabled bool
}

func DefaultCloudTasksConfig() CloudTasksConfig { return CloudTasksConfig{Enabled: true} }

func (c CloudTasksConfig) applyEnvVars(t *builder) {
	t.applyService("CLOUDTASKS", c.Enabled)
}

// CloudFunctionsConfig configures the Cloud Functions service.
type CloudFunctionsConfig struct {
	Enabled bool
}

func DefaultCloudFunctionsConfig() CloudFunctionsConfig { return CloudFunctionsConfig{Enabled: true} }

func (c CloudFunctionsConfig) applyEnvVars(t *builder) {
	t.applyService("CLOUDFUNCTIONS", c.Enabled)
}

// MonitoringConfig configures the Cloud Monitoring service.
type MonitoringConfig struct {
	Enabled bool
}

func DefaultMonitoringConfig() MonitoringConfig { return MonitoringConfig{Enabled: true} }

func (c MonitoringConfig) applyEnvVars(t *builder) {
	t.applyService("MONITORING", c.Enabled)
}

// EventarcConfig configures the Eventarc service.
type EventarcConfig struct {
	Enabled bool
}

func DefaultEventarcConfig() EventarcConfig { return EventarcConfig{Enabled: true} }

func (c EventarcConfig) applyEnvVars(t *builder) {
	t.applyService("EVENTARC", c.Enabled)
}

// ResourceManagerConfig configures the Resource Manager service.
type ResourceManagerConfig struct {
	Enabled bool
}

func DefaultResourceManagerConfig() ResourceManagerConfig {
	return ResourceManagerConfig{Enabled: true}
}

func (c ResourceManagerConfig) applyEnvVars(t *builder) {
	t.applyService("RESOURCEMANAGER", c.Enabled)
}

// FirebaseAuthConfig configures the Firebase Auth service.
type FirebaseAuthConfig struct {
	Enabled bool
}

func DefaultFirebaseAuthConfig() FirebaseAuthConfig { return FirebaseAuthConfig{Enabled: true} }

func (c FirebaseAuthConfig) applyEnvVars(t *builder) {
	t.applyService("FIREBASEAUTH", c.Enabled)
}

// bigQueryNeedsDocker reports whether BigQuery starts its own floci-duck container, which it does
// unless one is configured.
func bigQueryNeedsDocker(setting func(string) string) bool { return setting("DUCK_URL") == "" }

// applyAllConfigs applies the default config of every service.
func (c *builder) applyAllConfigs() {
	DefaultCloudBillingConfig().applyEnvVars(c)
	DefaultComputeConfig().applyEnvVars(c)
	DefaultGcsConfig().applyEnvVars(c)
	DefaultPubSubConfig().applyEnvVars(c)
	DefaultFirestoreConfig().applyEnvVars(c)
	DefaultDatastoreConfig().applyEnvVars(c)
	DefaultIamConfig().applyEnvVars(c)
	DefaultIamCredentialsConfig().applyEnvVars(c)
	DefaultStsConfig().applyEnvVars(c)
	DefaultSecretManagerConfig().applyEnvVars(c)
	DefaultLoggingConfig().applyEnvVars(c)
	DefaultKmsConfig().applyEnvVars(c)
	DefaultKafkaConfig().applyEnvVars(c)
	DefaultCloudSqlConfig().applyEnvVars(c)
	DefaultCloudTasksConfig().applyEnvVars(c)
	DefaultCloudRunConfig().applyEnvVars(c)
	DefaultCloudFunctionsConfig().applyEnvVars(c)
	DefaultMonitoringConfig().applyEnvVars(c)
	DefaultSchedulerConfig().applyEnvVars(c)
	DefaultEventarcConfig().applyEnvVars(c)
	DefaultGkeConfig().applyEnvVars(c)
	DefaultServiceUsageConfig().applyEnvVars(c)
	DefaultResourceManagerConfig().applyEnvVars(c)
	DefaultFirebaseAuthConfig().applyEnvVars(c)
	DefaultBigQueryConfig().applyEnvVars(c)
}

// CloudBillingConfig configures the CloudBilling service.
type CloudBillingConfig struct{ Enabled bool }

func DefaultCloudBillingConfig() CloudBillingConfig  { return CloudBillingConfig{Enabled: true} }
func (c CloudBillingConfig) applyEnvVars(t *builder) { t.applyService("CLOUDBILLING", c.Enabled) }

// BigQueryConfig configures the BigQuery service. Use DefaultBigQueryConfig for emulator defaults.
type BigQueryConfig struct {
	Enabled                           bool
	Mock                              bool
	UploadSessionIdleTimeoutSeconds   *int64
	UploadSessionSweepIntervalSeconds *int64
	DuckURL                           string
	DuckCallbackURL                   string
	DuckDefaultImage                  string
}

func DefaultBigQueryConfig() BigQueryConfig {
	return BigQueryConfig{Enabled: true, UploadSessionIdleTimeoutSeconds: value[int64](604800), UploadSessionSweepIntervalSeconds: value[int64](3600), DuckDefaultImage: "floci/floci-duck:latest"}
}

func (c BigQueryConfig) applyEnvVars(t *builder) {
	t.applyService("BIGQUERY", c.Enabled, setting{"MOCK", boolStr(c.Mock)},
		setting{"UPLOAD_SESSION_IDLE_TIMEOUT_SECONDS", optionalInt64(c.UploadSessionIdleTimeoutSeconds)},
		setting{"UPLOAD_SESSION_SWEEP_INTERVAL_SECONDS", optionalInt64(c.UploadSessionSweepIntervalSeconds)},
		setting{"DUCK_URL", c.DuckURL},
		setting{"DUCK_CALLBACK_URL", c.DuckCallbackURL},
		setting{"DUCK_DEFAULT_IMAGE", c.DuckDefaultImage})
}

// CloudRunConfig configures the CloudRun service. Use DefaultCloudRunConfig for emulator defaults.
type CloudRunConfig struct {
	Enabled            bool
	Mock               bool
	DefaultPort        *int
	StartupTimeout     *time.Duration
	RequestTimeout     *time.Duration
	OperationTimeout   *time.Duration
	CleanupTimeout     *time.Duration
	UrlHostSuffix      string
	MaxWorkerInstances *int
	SecurityOpts       []string
}

func DefaultCloudRunConfig() CloudRunConfig {
	return CloudRunConfig{Enabled: true, DefaultPort: value[int](8080), StartupTimeout: value[time.Duration](240 * time.Second), RequestTimeout: value[time.Duration](300 * time.Second), OperationTimeout: value[time.Duration](300 * time.Second), CleanupTimeout: value[time.Duration](15 * time.Second), MaxWorkerInstances: value[int](1)}
}

func (c CloudRunConfig) applyEnvVars(t *builder) {
	t.applyService("CLOUDRUN", c.Enabled, setting{"MOCK", boolStr(c.Mock)},
		setting{"EXECUTION_DEFAULT_PORT", optionalInt(c.DefaultPort)},
		setting{"EXECUTION_STARTUP_TIMEOUT", optionalDuration(c.StartupTimeout)},
		setting{"EXECUTION_REQUEST_TIMEOUT", optionalDuration(c.RequestTimeout)},
		setting{"EXECUTION_OPERATION_TIMEOUT", optionalDuration(c.OperationTimeout)},
		setting{"EXECUTION_CLEANUP_TIMEOUT", optionalDuration(c.CleanupTimeout)},
		setting{"EXECUTION_URL_HOST_SUFFIX", c.UrlHostSuffix},
		setting{"EXECUTION_MAX_WORKER_INSTANCES", optionalInt(c.MaxWorkerInstances)},
		setting{"EXECUTION_SECURITY_OPTS", strings.Join(c.SecurityOpts, ",")})
	if c.Enabled && c.SecurityOpts != nil {
		t.withEnv("FLOCI_GCP_SERVICES_CLOUDRUN_EXECUTION_SECURITY_OPTS", strings.Join(c.SecurityOpts, ","))
	}
}

// CloudSqlConfig configures the CloudSql service. Use DefaultCloudSqlConfig for emulator defaults.
type CloudSqlConfig struct {
	Enabled               bool
	Mock                  bool
	Postgres15Image       string
	Postgres16Image       string
	Postgres17Image       string
	Postgres18Image       string
	Mysql80Image          string
	Mysql84Image          string
	StartupTimeoutSeconds *int
}

func DefaultCloudSqlConfig() CloudSqlConfig {
	return CloudSqlConfig{Enabled: true, Postgres15Image: "postgres:15.18-alpine", Postgres16Image: "postgres:16.14-alpine", Postgres17Image: "postgres:17.10-alpine", Postgres18Image: "postgres:18.4-alpine", Mysql80Image: "mysql:8.0.46", Mysql84Image: "mysql:8.4.11", StartupTimeoutSeconds: value[int](90)}
}

func (c CloudSqlConfig) applyEnvVars(t *builder) {
	t.applyService("CLOUDSQL", c.Enabled, setting{"MOCK", boolStr(c.Mock)},
		setting{"POSTGRES15_IMAGE", c.Postgres15Image},
		setting{"POSTGRES16_IMAGE", c.Postgres16Image},
		setting{"POSTGRES17_IMAGE", c.Postgres17Image},
		setting{"POSTGRES18_IMAGE", c.Postgres18Image},
		setting{"MYSQL80_IMAGE", c.Mysql80Image},
		setting{"MYSQL84_IMAGE", c.Mysql84Image},
		setting{"STARTUP_TIMEOUT_SECONDS", optionalInt(c.StartupTimeoutSeconds)})
}

// GcsConfig configures the Gcs service. Use DefaultGcsConfig for emulator defaults.
type GcsConfig struct {
	Enabled                           bool
	UploadSessionIdleTimeoutSeconds   *int64
	UploadSessionSweepIntervalSeconds *int64
	SoftDeleteSweepIntervalSeconds    *int64
}

func DefaultGcsConfig() GcsConfig {
	return GcsConfig{Enabled: true, UploadSessionIdleTimeoutSeconds: value[int64](604800), UploadSessionSweepIntervalSeconds: value[int64](3600), SoftDeleteSweepIntervalSeconds: value[int64](3600)}
}

func (c GcsConfig) applyEnvVars(t *builder) {
	t.applyService("GCS", c.Enabled, setting{"UPLOAD_SESSION_IDLE_TIMEOUT_SECONDS", optionalInt64(c.UploadSessionIdleTimeoutSeconds)},
		setting{"UPLOAD_SESSION_SWEEP_INTERVAL_SECONDS", optionalInt64(c.UploadSessionSweepIntervalSeconds)},
		setting{"SOFT_DELETE_SWEEP_INTERVAL_SECONDS", optionalInt64(c.SoftDeleteSweepIntervalSeconds)})
}

// GkeConfig configures the Gke service. Use DefaultGkeConfig for emulator defaults.
type GkeConfig struct {
	Enabled               bool
	Mock                  bool
	DefaultImage          string
	ApiServerBasePort     *int
	ApiServerPortsCount   *int
	KeepRunningOnShutdown *bool
	EndpointMode          string
	DockerNetwork         string
}

func DefaultGkeConfig() GkeConfig {
	return GkeConfig{Enabled: true, DefaultImage: "rancher/k3s:latest", ApiServerBasePort: value[int](6550), ApiServerPortsCount: value[int](10), EndpointMode: "host", KeepRunningOnShutdown: value[bool](false)}
}

func (c GkeConfig) applyEnvVars(t *builder) {
	t.applyService("GKE", c.Enabled, setting{"MOCK", boolStr(c.Mock)},
		setting{"DEFAULT_IMAGE", c.DefaultImage},
		setting{"API_SERVER_BASE_PORT", optionalInt(c.ApiServerBasePort)},
		setting{"API_SERVER_MAX_PORT", maxPort(c.ApiServerBasePort, c.ApiServerPortsCount)},
		setting{"KEEP_RUNNING_ON_SHUTDOWN", optionalBool(c.KeepRunningOnShutdown)},
		setting{"ENDPOINT_MODE", c.EndpointMode},
		setting{"DOCKER_NETWORK", c.DockerNetwork})
}

// IamConfig configures the Iam service. Use DefaultIamConfig for emulator defaults.
type IamConfig struct {
	Enabled              bool
	AuthorizationMode    string
	BootstrapAdminMember string
}

func DefaultIamConfig() IamConfig { return IamConfig{Enabled: true, AuthorizationMode: "disabled"} }

func (c IamConfig) applyEnvVars(t *builder) {
	t.applyService("IAM", c.Enabled, setting{"AUTHORIZATION_MODE", c.AuthorizationMode},
		setting{"BOOTSTRAP_ADMIN_MEMBER", c.BootstrapAdminMember})
}

// KafkaConfig configures the Kafka service. Use DefaultKafkaConfig for emulator defaults.
type KafkaConfig struct {
	Enabled       bool
	Mock          bool
	DefaultImage  string
	ConnectImage  string
	DockerNetwork string
}

func DefaultKafkaConfig() KafkaConfig {
	return KafkaConfig{Enabled: true, DefaultImage: "redpandadata/redpanda:latest", ConnectImage: "apache/kafka:4.3.1"}
}

func (c KafkaConfig) applyEnvVars(t *builder) {
	t.applyService("KAFKA", c.Enabled, setting{"MOCK", boolStr(c.Mock)},
		setting{"DEFAULT_IMAGE", c.DefaultImage},
		setting{"CONNECT_IMAGE", c.ConnectImage},
		setting{"DOCKER_NETWORK", c.DockerNetwork})
}

// SchedulerConfig configures the Scheduler service. Use DefaultSchedulerConfig for emulator defaults.
type SchedulerConfig struct {
	Enabled             bool
	InvocationEnabled   *bool
	TickIntervalSeconds *int64
}

func DefaultSchedulerConfig() SchedulerConfig {
	return SchedulerConfig{Enabled: true, InvocationEnabled: value[bool](true), TickIntervalSeconds: value[int64](10)}
}

func (c SchedulerConfig) applyEnvVars(t *builder) {
	t.applyService("SCHEDULER", c.Enabled, setting{"INVOCATION_ENABLED", optionalBool(c.InvocationEnabled)},
		setting{"TICK_INTERVAL_SECONDS", optionalInt64(c.TickIntervalSeconds)})
}

// ServiceUsageConfig configures the ServiceUsage service. Use DefaultServiceUsageConfig for emulator defaults.
type ServiceUsageConfig struct {
	Enabled            bool
	EnforcementEnabled *bool
	DefaultEnabled     []string
}

func DefaultServiceUsageConfig() ServiceUsageConfig {
	return ServiceUsageConfig{Enabled: true, DefaultEnabled: []string{
		"analyticshub.googleapis.com", "apptopology.googleapis.com", "bigquery.googleapis.com",
		"bigqueryconnection.googleapis.com", "bigquerydatapolicy.googleapis.com",
		"bigquerydatatransfer.googleapis.com", "bigquerymigration.googleapis.com",
		"bigqueryreservation.googleapis.com", "bigquerystorage.googleapis.com", "cloudapis.googleapis.com",
		"cloudtrace.googleapis.com", "dataform.googleapis.com", "dataplex.googleapis.com",
		"datastore.googleapis.com", "logging.googleapis.com", "monitoring.googleapis.com",
		"servicemanagement.googleapis.com", "serviceusage.googleapis.com", "sql-component.googleapis.com",
		"storage-api.googleapis.com", "storage-component.googleapis.com", "storage.googleapis.com",
		"telemetry.googleapis.com"}, EnforcementEnabled: value[bool](false)}
}

func (c ServiceUsageConfig) applyEnvVars(t *builder) {
	t.applyService("SERVICEUSAGE", c.Enabled, setting{"ENFORCEMENT_ENABLED", optionalBool(c.EnforcementEnabled)},
		setting{"DEFAULT_ENABLED", strings.Join(c.DefaultEnabled, ",")})
	if c.Enabled && c.DefaultEnabled != nil {
		t.withEnv("FLOCI_GCP_SERVICES_SERVICEUSAGE_DEFAULT_ENABLED", strings.Join(c.DefaultEnabled, ","))
	}
}

// formatDuration uses the emulator duration syntax and retains millisecond precision.
func formatDuration(d time.Duration) string {
	if d%time.Second == 0 {
		return strconv.FormatInt(int64(d/time.Second), 10) + "s"
	}
	return strconv.FormatInt(d.Milliseconds(), 10) + "ms"
}

// ComputeConfig configures the Compute service. Use DefaultComputeConfig for emulator defaults.
type ComputeConfig struct {
	Enabled                          bool
	OperationDelayMs                 *int64
	Regions                          []string
	Mock                             *bool
	DefaultImage                     string
	ImageCatalogPath                 string
	ImageCatalog                     string
	DockerNetwork                    string
	InstanceResourceLimits           *bool
	AllowPrivilegedContainers        *bool
	ReconcileContainersOnStartup     *bool
	LaunchTimeout                    *time.Duration
	StartupScriptTimeout             *time.Duration
	ShutdownScriptTimeout            *time.Duration
	MetadataServerEnabled            *bool
	MetadataServerDefaultWaitTimeout *time.Duration
}

func DefaultComputeConfig() ComputeConfig {
	return ComputeConfig{Enabled: true, OperationDelayMs: value[int64](50), Mock: value[bool](true), DefaultImage: "debian:12", InstanceResourceLimits: value[bool](true), ReconcileContainersOnStartup: value[bool](true), LaunchTimeout: value[time.Duration](5 * time.Minute), StartupScriptTimeout: value[time.Duration](30 * time.Minute), ShutdownScriptTimeout: value[time.Duration](90 * time.Second), MetadataServerEnabled: value[bool](true), MetadataServerDefaultWaitTimeout: value[time.Duration](300 * time.Second), AllowPrivilegedContainers: value[bool](false)}
}

func (c ComputeConfig) applyEnvVars(t *builder) {
	if c.ImageCatalog != "" && c.ImageCatalogPath == "" {
		c.ImageCatalogPath = "/tmp/floci-compute-image-catalog.json"
	}
	t.setServiceFile("COMPUTE", c.Enabled, c.ImageCatalogPath, c.ImageCatalog)
	t.applyService("COMPUTE", c.Enabled, setting{"OPERATION_DELAY_MS", optionalInt64(c.OperationDelayMs)},
		setting{"REGIONS", strings.Join(c.Regions, ",")},
		setting{"MOCK", optionalBool(c.Mock)},
		setting{"DEFAULT_IMAGE", c.DefaultImage},
		setting{"IMAGE_CATALOG_PATH", c.ImageCatalogPath},
		setting{"DOCKER_NETWORK", c.DockerNetwork},
		setting{"INSTANCE_RESOURCE_LIMITS", optionalBool(c.InstanceResourceLimits)},
		setting{"ALLOW_PRIVILEGED_CONTAINERS", optionalBool(c.AllowPrivilegedContainers)},
		setting{"RECONCILE_CONTAINERS_ON_STARTUP", optionalBool(c.ReconcileContainersOnStartup)},
		setting{"LAUNCH_TIMEOUT", optionalDuration(c.LaunchTimeout)},
		setting{"STARTUP_SCRIPT_TIMEOUT", optionalDuration(c.StartupScriptTimeout)},
		setting{"SHUTDOWN_SCRIPT_TIMEOUT", optionalDuration(c.ShutdownScriptTimeout)},
		setting{"METADATA_SERVER_ENABLED", optionalBool(c.MetadataServerEnabled)},
		setting{"METADATA_SERVER_DEFAULT_WAIT_TIMEOUT", optionalDuration(c.MetadataServerDefaultWaitTimeout)})
	if c.Enabled && c.Regions != nil {
		t.withEnv("FLOCI_GCP_SERVICES_COMPUTE_REGIONS", strings.Join(c.Regions, ","))
	}
}
