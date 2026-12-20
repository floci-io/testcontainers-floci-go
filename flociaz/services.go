package flociaz

import (
	"strconv"
	"strings"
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
	c.withEnv(azDescriptor.ServiceEnv(token, "ENABLED"), boolStr(enabled))
	for _, s := range settings {
		key := azDescriptor.ServiceEnv(token, s.name)
		if enabled && s.value != "" {
			c.withEnv(key, s.value)
		} else {
			delete(c.envVars, key)
		}
	}
}

// service is one Floci Azure service: its token in FLOCI_AZ_SERVICES_<token>_ENABLED, whether it
// has a mock switch (FLOCI_AZ_SERVICES_<token>_MOCKED) and that switch's default. The list mirrors
// ServicesConfig in the emulator's EmulatorConfig.
type service struct {
	token           string
	mockable        bool
	mockedByDefault bool
}

var services = []service{
	{token: "RESOURCE_GRAPH"},
	{token: "MANAGEMENT_GROUPS"},
	{token: "DEPLOYMENTS"},
	{token: "AUTHORIZATION"},
	{token: "ACI", mockable: true, mockedByDefault: true},
	{token: "ACR", mockable: true},
	{token: "AKS", mockable: true},
	{token: "APIM"},
	{token: "APP_CONFIG"},
	{token: "ARM"},
	{token: "BLOB"},
	{token: "CONTAINER_APPS", mockable: true, mockedByDefault: true},
	{token: "COSMOS", mockable: true},
	{token: "EMAIL"},
	{token: "ENTRA"},
	{token: "EVENT_GRID"},
	{token: "EVENT_HUB", mockable: true},
	{token: "FUNCTIONS", mockable: true},
	{token: "GRAPH"},
	{token: "KEY_VAULT"},
	{token: "MANAGED_IDENTITY"},
	{token: "MARIA_DB", mockable: true},
	{token: "MONITOR"},
	{token: "MYSQL", mockable: true},
	{token: "NETWORK"},
	{token: "POLICY"},
	{token: "POSTGRES", mockable: true},
	{token: "QUEUE"},
	{token: "REDIS", mockable: true},
	{token: "SERVICE_BUS", mockable: true, mockedByDefault: true},
	{token: "SIGNALR"},
	{token: "SQL"},
	{token: "TABLE"},
	{token: "VM", mockable: true, mockedByDefault: true},
}

// ApimConfig configures the API Management service.
type ApimConfig struct {
	Enabled bool
}

func DefaultApimConfig() ApimConfig { return ApimConfig{Enabled: true} }

func (c ApimConfig) applyEnvVars(t *builder) {
	t.applyService("APIM", c.Enabled)
}

// AppConfigConfig configures the App Configuration service.
type AppConfigConfig struct {
	Enabled bool
}

func DefaultAppConfigConfig() AppConfigConfig { return AppConfigConfig{Enabled: true} }

func (c AppConfigConfig) applyEnvVars(t *builder) {
	t.applyService("APP_CONFIG", c.Enabled)
}

// CosmosApiConfig configures one Cosmos DB API engine.
type CosmosApiConfig struct {
	Image   string
	Port    *int
	Enabled bool
}

// CosmosConfig configures the Cosmos DB service. EngineStartup is "on-demand" (the default when
// empty), "eager" or "disabled". Every API engine is off by default; the MongoDB, PostgreSQL,
// Cassandra and Gremlin engines run in sibling containers.
type CosmosConfig struct {
	Enabled       bool
	Mocked        bool
	EngineStartup string
	DefaultApi    string
	Nosql         CosmosApiConfig
	Mongodb       CosmosApiConfig
	Postgresql    CosmosApiConfig
	Cassandra     CosmosApiConfig
	Gremlin       CosmosApiConfig
	Table         CosmosApiConfig
}

func DefaultCosmosConfig() CosmosConfig {
	return CosmosConfig{Enabled: true, Mocked: false, EngineStartup: "on-demand", DefaultApi: "nosql"}
}

func (c CosmosConfig) applyEnvVars(t *builder) {
	t.applyService("COSMOS", c.Enabled,
		setting{"MOCKED", boolStr(c.Mocked)},
		setting{"ENGINES_STARTUP", c.EngineStartup},
		setting{"ENGINES_DEFAULT_API", c.DefaultApi},
		setting{"ENGINES_NOSQL_ENABLED", boolStr(c.Nosql.Enabled)},
		setting{"ENGINES_MONGODB_ENABLED", boolStr(c.Mongodb.Enabled)},
		setting{"ENGINES_POSTGRESQL_ENABLED", boolStr(c.Postgresql.Enabled)},
		setting{"ENGINES_CASSANDRA_ENABLED", boolStr(c.Cassandra.Enabled)},
		setting{"ENGINES_GREMLIN_ENABLED", boolStr(c.Gremlin.Enabled)},
		setting{"ENGINES_TABLE_ENABLED", boolStr(c.Table.Enabled)},
	)
	for _, api := range []struct {
		token  string
		config CosmosApiConfig
	}{{"NOSQL", c.Nosql}, {"MONGODB", c.Mongodb}, {"POSTGRESQL", c.Postgresql}, {"CASSANDRA", c.Cassandra}, {"GREMLIN", c.Gremlin}, {"TABLE", c.Table}} {
		for suffix, value := range map[string]string{"IMAGE": api.config.Image, "PORT": optionalPort(api.config.Port)} {
			key := "FLOCI_AZ_SERVICES_COSMOS_ENGINES_" + api.token + "_" + suffix
			delete(t.envVars, key)
			if c.Enabled && value != "" {
				t.withEnv(key, value)
			}
		}
	}

}

// cosmosDockerEngines are the Cosmos DB API engines that run in sibling containers.
var cosmosDockerEngines = []string{"MONGODB", "POSTGRESQL", "CASSANDRA", "GREMLIN"}

// cosmosNeedsDocker mirrors CosmosConfig.requiresDockerSocket() in the Java module: engines start
// unless the startup mode is "disabled", and only the Docker-backed ones spawn a container.
func cosmosNeedsDocker(setting func(string) string) bool {
	if strings.EqualFold(setting("ENGINES_STARTUP"), "disabled") {
		return false
	}
	for _, api := range cosmosDockerEngines {
		if strings.EqualFold(setting("ENGINES_"+api+"_ENABLED"), "true") {
			return true
		}
	}
	return false
}

// EmailConfig configures the Communication Services Email service.
type EmailConfig struct {
	Enabled bool
}

func DefaultEmailConfig() EmailConfig { return EmailConfig{Enabled: true} }

func (c EmailConfig) applyEnvVars(t *builder) {
	t.applyService("EMAIL", c.Enabled)
}

// EventHubConfig configures the Event Hubs service. With Mocked true it spawns no sibling containers.

// GraphConfig configures the Microsoft Graph service.
type GraphConfig struct {
	Enabled bool
}

func DefaultGraphConfig() GraphConfig { return GraphConfig{Enabled: true} }

func (c GraphConfig) applyEnvVars(t *builder) {
	t.applyService("GRAPH", c.Enabled)
}

// KeyVaultConfig configures the Key Vault service.
type KeyVaultConfig struct {
	Enabled bool
}

func DefaultKeyVaultConfig() KeyVaultConfig { return KeyVaultConfig{Enabled: true} }

func (c KeyVaultConfig) applyEnvVars(t *builder) {
	t.applyService("KEY_VAULT", c.Enabled)
}

// NetworkConfig configures the Virtual Network service.
type NetworkConfig struct {
	Enabled bool
}

func DefaultNetworkConfig() NetworkConfig { return NetworkConfig{Enabled: true} }

func (c NetworkConfig) applyEnvVars(t *builder) {
	t.applyService("NETWORK", c.Enabled)
}

// QueueConfig configures the Queue Storage service.
type QueueConfig struct {
	Enabled bool
}

func DefaultQueueConfig() QueueConfig { return QueueConfig{Enabled: true} }

func (c QueueConfig) applyEnvVars(t *builder) {
	t.applyService("QUEUE", c.Enabled)
}

// SqlDataPlaneProvider says what serves the data plane of the Azure SQL servers.
type SqlDataPlaneProvider string

const (
	// SqlDataPlaneNone serves the control plane only.
	SqlDataPlaneNone SqlDataPlaneProvider = "none"
	// SqlDataPlaneManaged runs SQL Server in sibling containers.
	SqlDataPlaneManaged SqlDataPlaneProvider = "managed"
	// SqlDataPlaneExternal points at a SQL Server the caller runs.
	SqlDataPlaneExternal SqlDataPlaneProvider = "external"
)

// sqlNeedsDocker reports whether the effective data plane provider is "managed", resolved as the
// emulator does: the explicit provider, then the deprecated MOCKED switch, then the EULA.
func sqlNeedsDocker(setting func(string) string) bool {
	if provider := setting("DATA_PLANE_PROVIDER"); provider != "" {
		return strings.EqualFold(provider, string(SqlDataPlaneManaged))
	}
	if mocked := setting("MOCKED"); mocked != "" {
		return !strings.EqualFold(mocked, "true")
	}
	return strings.EqualFold(setting("ACCEPT_EULA"), "Y")
}

// TableConfig configures the Table Storage service.
type TableConfig struct {
	Enabled bool
}

func DefaultTableConfig() TableConfig { return TableConfig{Enabled: true} }

func (c TableConfig) applyEnvVars(t *builder) {
	t.applyService("TABLE", c.Enabled)
}

// applyAllConfigs applies the default config of every service.
func (c *builder) applyAllConfigs() {
	DefaultResourceGraphConfig().applyEnvVars(c)
	DefaultManagementGroupsConfig().applyEnvVars(c)
	DefaultDeploymentsConfig().applyEnvVars(c)
	DefaultAuthorizationConfig().applyEnvVars(c)
	DefaultAciConfig().applyEnvVars(c)
	DefaultAcrConfig().applyEnvVars(c)
	DefaultAksConfig().applyEnvVars(c)
	DefaultApimConfig().applyEnvVars(c)
	DefaultAppConfigConfig().applyEnvVars(c)
	DefaultArmConfig().applyEnvVars(c)
	DefaultBlobConfig().applyEnvVars(c)
	DefaultContainerAppsConfig().applyEnvVars(c)
	DefaultCosmosConfig().applyEnvVars(c)
	DefaultEmailConfig().applyEnvVars(c)
	DefaultEntraConfig().applyEnvVars(c)
	DefaultEventGridConfig().applyEnvVars(c)
	DefaultEventHubConfig().applyEnvVars(c)
	DefaultFunctionsConfig().applyEnvVars(c)
	DefaultGraphConfig().applyEnvVars(c)
	DefaultKeyVaultConfig().applyEnvVars(c)
	DefaultManagedIdentityConfig().applyEnvVars(c)
	DefaultMariaDbConfig().applyEnvVars(c)
	DefaultMonitorConfig().applyEnvVars(c)
	DefaultMySqlConfig().applyEnvVars(c)
	DefaultNetworkConfig().applyEnvVars(c)
	DefaultPolicyConfig().applyEnvVars(c)
	DefaultPostgresConfig().applyEnvVars(c)
	DefaultQueueConfig().applyEnvVars(c)
	DefaultRedisConfig().applyEnvVars(c)
	DefaultServiceBusConfig().applyEnvVars(c)
	DefaultSignalRConfig().applyEnvVars(c)
	DefaultSqlConfig().applyEnvVars(c)
	DefaultTableConfig().applyEnvVars(c)
	DefaultVmConfig().applyEnvVars(c)
}

// AuthorizationConfig configures the Authorization service.
type AuthorizationConfig struct{ Enabled bool }

func DefaultAuthorizationConfig() AuthorizationConfig { return AuthorizationConfig{Enabled: true} }
func (c AuthorizationConfig) applyEnvVars(t *builder) { t.applyService("AUTHORIZATION", c.Enabled) }

// DeploymentsConfig configures the Deployments service.
type DeploymentsConfig struct{ Enabled bool }

func DefaultDeploymentsConfig() DeploymentsConfig   { return DeploymentsConfig{Enabled: true} }
func (c DeploymentsConfig) applyEnvVars(t *builder) { t.applyService("DEPLOYMENTS", c.Enabled) }

// ManagementGroupsConfig configures the ManagementGroups service.
type ManagementGroupsConfig struct{ Enabled bool }

func DefaultManagementGroupsConfig() ManagementGroupsConfig {
	return ManagementGroupsConfig{Enabled: true}
}
func (c ManagementGroupsConfig) applyEnvVars(t *builder) {
	t.applyService("MANAGEMENT_GROUPS", c.Enabled)
}

// ResourceGraphConfig configures the ResourceGraph service.
type ResourceGraphConfig struct{ Enabled bool }

func DefaultResourceGraphConfig() ResourceGraphConfig { return ResourceGraphConfig{Enabled: true} }
func (c ResourceGraphConfig) applyEnvVars(t *builder) { t.applyService("RESOURCE_GRAPH", c.Enabled) }

// AciConfig configures the Aci service. Use DefaultAciConfig for emulator defaults.
type AciConfig struct {
	Enabled    bool
	Mocked     bool
	BasePort   *int
	PortsCount *int
}

func DefaultAciConfig() AciConfig {
	return AciConfig{Enabled: true, Mocked: true, BasePort: value[int](7500), PortsCount: value[int](10)}
}

func (c AciConfig) applyEnvVars(t *builder) {
	t.applyService("ACI", c.Enabled, setting{"MOCKED", boolStr(c.Mocked)},
		setting{"BASE_PORT", optionalInt(c.BasePort)},
		setting{"MAX_PORT", maxPort(c.BasePort, c.PortsCount)})
}

// AcrConfig configures the Acr service. Use DefaultAcrConfig for emulator defaults.
type AcrConfig struct {
	Enabled      bool
	Mocked       bool
	DefaultImage string
	BasePort     *int
	PortsCount   *int
}

func DefaultAcrConfig() AcrConfig {
	return AcrConfig{Enabled: true, DefaultImage: "registry:2", BasePort: value[int](5000), PortsCount: value[int](10)}
}

func (c AcrConfig) applyEnvVars(t *builder) {
	t.applyService("ACR", c.Enabled, setting{"MOCKED", boolStr(c.Mocked)},
		setting{"DEFAULT_IMAGE", c.DefaultImage},
		setting{"BASE_PORT", optionalInt(c.BasePort)},
		setting{"MAX_PORT", maxPort(c.BasePort, c.PortsCount)})
}

// AksConfig configures the Aks service. Use DefaultAksConfig for emulator defaults.
type AksConfig struct {
	Enabled               bool
	Mocked                bool
	DefaultImage          string
	ApiServerBasePort     *int
	ApiServerPortsCount   *int
	KeepRunningOnShutdown *bool
}

func DefaultAksConfig() AksConfig {
	return AksConfig{Enabled: true, DefaultImage: "rancher/k3s:latest", ApiServerBasePort: value[int](6443), ApiServerPortsCount: value[int](10), KeepRunningOnShutdown: value[bool](false)}
}

func (c AksConfig) applyEnvVars(t *builder) {
	t.applyService("AKS", c.Enabled, setting{"MOCKED", boolStr(c.Mocked)},
		setting{"DEFAULT_IMAGE", c.DefaultImage},
		setting{"API_SERVER_BASE_PORT", optionalInt(c.ApiServerBasePort)},
		setting{"API_SERVER_MAX_PORT", maxPort(c.ApiServerBasePort, c.ApiServerPortsCount)},
		setting{"KEEP_RUNNING_ON_SHUTDOWN", optionalBool(c.KeepRunningOnShutdown)})
}

// ArmConfig configures the Arm service. Use DefaultArmConfig for emulator defaults.
type ArmConfig struct {
	Enabled               bool
	DefaultSubscriptionId string
}

func DefaultArmConfig() ArmConfig {
	return ArmConfig{Enabled: true, DefaultSubscriptionId: "00000000-0000-0000-0000-000000000001"}
}

func (c ArmConfig) applyEnvVars(t *builder) {
	t.applyService("ARM", c.Enabled, setting{"DEFAULT_SUBSCRIPTION_ID", c.DefaultSubscriptionId})
}

// BlobConfig configures the Blob service. Use DefaultBlobConfig for emulator defaults.
type BlobConfig struct {
	Enabled                       bool
	HierarchicalNamespaceAccounts []string
}

func DefaultBlobConfig() BlobConfig {
	return BlobConfig{Enabled: true, HierarchicalNamespaceAccounts: []string{"devstoreaccount1"}}
}

func (c BlobConfig) applyEnvVars(t *builder) {
	t.applyService("BLOB", c.Enabled, setting{"HIERARCHICAL_NAMESPACE_ACCOUNTS", strings.Join(c.HierarchicalNamespaceAccounts, ",")})
	if c.Enabled && c.HierarchicalNamespaceAccounts != nil {
		t.withEnv("FLOCI_AZ_SERVICES_BLOB_HIERARCHICAL_NAMESPACE_ACCOUNTS", strings.Join(c.HierarchicalNamespaceAccounts, ","))
	}
}

// ContainerAppsConfig configures the ContainerApps service. Use DefaultContainerAppsConfig for emulator defaults.
type ContainerAppsConfig struct {
	Enabled               bool
	Mocked                bool
	DnsSuffix             string
	IngressTimeoutSeconds *int
}

func DefaultContainerAppsConfig() ContainerAppsConfig {
	return ContainerAppsConfig{Enabled: true, Mocked: true, DnsSuffix: "azurecontainerapps.io", IngressTimeoutSeconds: value[int](60)}
}

func (c ContainerAppsConfig) applyEnvVars(t *builder) {
	t.applyService("CONTAINER_APPS", c.Enabled, setting{"MOCKED", boolStr(c.Mocked)},
		setting{"DNS_SUFFIX", c.DnsSuffix},
		setting{"INGRESS_TIMEOUT_SECONDS", optionalInt(c.IngressTimeoutSeconds)})
}

// EventGridConfig configures the EventGrid service. Use DefaultEventGridConfig for emulator defaults.
type EventGridConfig struct {
	Enabled             bool
	DefaultRegion       string
	MaxDeliveryAttempts *int
}

func DefaultEventGridConfig() EventGridConfig {
	return EventGridConfig{Enabled: true, MaxDeliveryAttempts: value[int](30)}
}

func (c EventGridConfig) applyEnvVars(t *builder) {
	t.applyService("EVENT_GRID", c.Enabled, setting{"DEFAULT_REGION", c.DefaultRegion},
		setting{"MAX_DELIVERY_ATTEMPTS", optionalInt(c.MaxDeliveryAttempts)})
}

// ManagedIdentityConfig configures the ManagedIdentity service. Use DefaultManagedIdentityConfig for emulator defaults.
type ManagedIdentityConfig struct {
	Enabled                bool
	SystemAssignedScope    string
	AppServiceEnabled      *bool
	AppServicePath         string
	AppServiceHeaderSecret string
}

func DefaultManagedIdentityConfig() ManagedIdentityConfig {
	return ManagedIdentityConfig{Enabled: true, AppServiceEnabled: value[bool](true), AppServicePath: "msi/token", AppServiceHeaderSecret: "floci-az-msi-secret"}
}

func (c ManagedIdentityConfig) applyEnvVars(t *builder) {
	t.applyService("MANAGED_IDENTITY", c.Enabled, setting{"APP_SERVICE_ENABLED", optionalBool(c.AppServiceEnabled)},
		setting{"APP_SERVICE_PATH", c.AppServicePath},
		setting{"APP_SERVICE_HEADER_SECRET", c.AppServiceHeaderSecret},
		setting{"SYSTEM_ASSIGNED_SCOPE", c.SystemAssignedScope})
}

// MariaDbConfig configures the MariaDb service. Use DefaultMariaDbConfig for emulator defaults.
type MariaDbConfig struct {
	Enabled               bool
	Mocked                bool
	Image                 string
	StartupTimeoutSeconds *int
	DefaultPort           *int
}

func DefaultMariaDbConfig() MariaDbConfig {
	return MariaDbConfig{Enabled: true, Image: "mariadb:10.11", StartupTimeoutSeconds: value[int](60), DefaultPort: value[int](0)}
}

func (c MariaDbConfig) applyEnvVars(t *builder) {
	t.applyService("MARIA_DB", c.Enabled, setting{"MOCKED", boolStr(c.Mocked)},
		setting{"IMAGE", c.Image},
		setting{"STARTUP_TIMEOUT_SECONDS", optionalInt(c.StartupTimeoutSeconds)},
		setting{"DEFAULT_PORT", optionalInt(c.DefaultPort)})
}

// MonitorConfig configures the Monitor service. Use DefaultMonitorConfig for emulator defaults.
type MonitorConfig struct {
	Enabled             bool
	ActivityLogEnabled  *bool
	ActivityLogCapacity *int
	ActivityLogPageSize *int
}

func DefaultMonitorConfig() MonitorConfig {
	return MonitorConfig{Enabled: true, ActivityLogEnabled: value[bool](true), ActivityLogCapacity: value[int](10000), ActivityLogPageSize: value[int](1000)}
}

func (c MonitorConfig) applyEnvVars(t *builder) {
	t.applyService("MONITOR", c.Enabled, setting{"ACTIVITY_LOG_ENABLED", optionalBool(c.ActivityLogEnabled)},
		setting{"ACTIVITY_LOG_CAPACITY", optionalInt(c.ActivityLogCapacity)},
		setting{"ACTIVITY_LOG_PAGE_SIZE", optionalInt(c.ActivityLogPageSize)})
}

// MySqlConfig configures the MySql service. Use DefaultMySqlConfig for emulator defaults.
type MySqlConfig struct {
	Enabled               bool
	Mocked                bool
	Image                 string
	StartupTimeoutSeconds *int
	DefaultPort           *int
}

func DefaultMySqlConfig() MySqlConfig {
	return MySqlConfig{Enabled: true, Image: "mysql:8.0", StartupTimeoutSeconds: value[int](60), DefaultPort: value[int](0)}
}

func (c MySqlConfig) applyEnvVars(t *builder) {
	t.applyService("MYSQL", c.Enabled, setting{"MOCKED", boolStr(c.Mocked)},
		setting{"IMAGE", c.Image},
		setting{"STARTUP_TIMEOUT_SECONDS", optionalInt(c.StartupTimeoutSeconds)},
		setting{"DEFAULT_PORT", optionalInt(c.DefaultPort)})
}

// PolicyConfig configures the Policy service. Use DefaultPolicyConfig for emulator defaults.
type PolicyConfig struct {
	Enabled     bool
	Enforcement *bool
	Insights    *bool
}

func DefaultPolicyConfig() PolicyConfig {
	return PolicyConfig{Enabled: true, Enforcement: value[bool](true), Insights: value[bool](true)}
}

func (c PolicyConfig) applyEnvVars(t *builder) {
	t.applyService("POLICY", c.Enabled, setting{"ENFORCEMENT", optionalBool(c.Enforcement)},
		setting{"INSIGHTS", optionalBool(c.Insights)})
}

// PostgresConfig configures the Postgres service. Use DefaultPostgresConfig for emulator defaults.
type PostgresConfig struct {
	Enabled               bool
	Mocked                bool
	Image                 string
	StartupTimeoutSeconds *int
	DefaultPort           *int
}

func DefaultPostgresConfig() PostgresConfig {
	return PostgresConfig{Enabled: true, Image: "postgres:17-alpine", StartupTimeoutSeconds: value[int](60), DefaultPort: value[int](0)}
}

func (c PostgresConfig) applyEnvVars(t *builder) {
	t.applyService("POSTGRES", c.Enabled, setting{"MOCKED", boolStr(c.Mocked)},
		setting{"IMAGE", c.Image},
		setting{"STARTUP_TIMEOUT_SECONDS", optionalInt(c.StartupTimeoutSeconds)},
		setting{"DEFAULT_PORT", optionalInt(c.DefaultPort)})
}

// RedisConfig configures the Redis service. Use DefaultRedisConfig for emulator defaults.
type RedisConfig struct {
	Enabled      bool
	Mocked       bool
	DefaultImage string
	BasePort     *int
	PortsCount   *int
	MaxMemory    string
	TlsEnabled   *bool
}

func DefaultRedisConfig() RedisConfig {
	return RedisConfig{Enabled: true, DefaultImage: "valkey/valkey:8-alpine", BasePort: value[int](6379), PortsCount: value[int](10), MaxMemory: "256mb", TlsEnabled: value[bool](false)}
}

func (c RedisConfig) applyEnvVars(t *builder) {
	t.applyService("REDIS", c.Enabled, setting{"MOCKED", boolStr(c.Mocked)},
		setting{"DEFAULT_IMAGE", c.DefaultImage},
		setting{"BASE_PORT", optionalInt(c.BasePort)},
		setting{"MAX_PORT", maxPort(c.BasePort, c.PortsCount)},
		setting{"MAX_MEMORY", c.MaxMemory},
		setting{"TLS_ENABLED", optionalBool(c.TlsEnabled)})
}

// ServiceBusConfig configures the ServiceBus service. Use DefaultServiceBusConfig for emulator defaults.
type ServiceBusConfig struct {
	Enabled             bool
	Mocked              bool
	StartOnBoot         *bool
	TopologyFile        string
	Topology            string
	AmqpPort            *int
	AmqpTlsPort         *int
	ArtemisImage        string
	MaxDeliveryCount    *int
	LockDurationSeconds *int64
}

func DefaultServiceBusConfig() ServiceBusConfig {
	return ServiceBusConfig{Enabled: true, Mocked: true, AmqpPort: value[int](5673), AmqpTlsPort: value[int](5674), ArtemisImage: "apache/artemis:2.57.0", MaxDeliveryCount: value[int](10), LockDurationSeconds: value[int64](60), StartOnBoot: value[bool](false)}
}

func (c ServiceBusConfig) applyEnvVars(t *builder) {
	if c.Topology != "" && c.TopologyFile == "" {
		c.TopologyFile = "/tmp/floci-servicebus-topology.json"
	}
	t.setServiceFile("SERVICE_BUS", c.Enabled, c.TopologyFile, c.Topology)
	t.applyService("SERVICE_BUS", c.Enabled, setting{"MOCKED", boolStr(c.Mocked)},
		setting{"START_ON_BOOT", optionalBool(c.StartOnBoot)},
		setting{"AMQP_PORT", optionalInt(c.AmqpPort)},
		setting{"AMQP_TLS_PORT", optionalInt(c.AmqpTlsPort)},
		setting{"ARTEMIS_IMAGE", c.ArtemisImage},
		setting{"MAX_DELIVERY_COUNT", optionalInt(c.MaxDeliveryCount)},
		setting{"LOCK_DURATION_SECONDS", optionalInt64(c.LockDurationSeconds)},
		setting{"TOPOLOGY_FILE", c.TopologyFile})
}

// SignalRConfig configures the SignalR service. Use DefaultSignalRConfig for emulator defaults.
type SignalRConfig struct {
	Enabled   bool
	AccessKey string
}

func DefaultSignalRConfig() SignalRConfig {
	return SignalRConfig{Enabled: true, AccessKey: "bG9jYWwtc2lnbmFsci1kZXZlbG9wbWVudC1rZXk="}
}

func (c SignalRConfig) applyEnvVars(t *builder) {
	t.applyService("SIGNALR", c.Enabled, setting{"ACCESS_KEY", c.AccessKey})
}

// SqlConfig configures the Sql service. Use DefaultSqlConfig for emulator defaults.
type SqlConfig struct {
	Enabled               bool
	DataPlaneProvider     SqlDataPlaneProvider
	AcceptEula            string
	Image                 string
	SaPassword            string
	StartupTimeoutSeconds *int
	DefaultPort           *int
}

func DefaultSqlConfig() SqlConfig {
	return SqlConfig{Enabled: true, AcceptEula: "N", Image: "mcr.microsoft.com/mssql/server:2025-latest", SaPassword: "FlociAz_Strong123!", StartupTimeoutSeconds: value[int](60), DefaultPort: value[int](0)}
}

func (c SqlConfig) applyEnvVars(t *builder) {
	t.applyService("SQL", c.Enabled, setting{"ACCEPT_EULA", c.AcceptEula},
		setting{"IMAGE", c.Image},
		setting{"SA_PASSWORD", c.SaPassword},
		setting{"STARTUP_TIMEOUT_SECONDS", optionalInt(c.StartupTimeoutSeconds)},
		setting{"DEFAULT_PORT", optionalInt(c.DefaultPort)},
		setting{"DATA_PLANE_PROVIDER", string(c.DataPlaneProvider)})
}

// VmConfig configures the Vm service. Use DefaultVmConfig for emulator defaults.
type VmConfig struct {
	Enabled      bool
	Mocked       bool
	DefaultImage string
}

func DefaultVmConfig() VmConfig {
	return VmConfig{Enabled: true, Mocked: true, DefaultImage: "ubuntu:22.04"}
}

func (c VmConfig) applyEnvVars(t *builder) {
	t.applyService("VM", c.Enabled, setting{"MOCKED", boolStr(c.Mocked)},
		setting{"DEFAULT_IMAGE", c.DefaultImage})
}

// FunctionsConfig configures the Functions service. Use DefaultFunctionsConfig for emulator defaults.
type FunctionsConfig struct {
	Enabled                     bool
	Mocked                      bool
	CodePath                    string
	Ephemeral                   *bool
	ContainerIdleTimeoutSeconds *int
	DockerHostOverride          string
}

func DefaultFunctionsConfig() FunctionsConfig {
	return FunctionsConfig{Enabled: true, ContainerIdleTimeoutSeconds: value[int](300), Ephemeral: value[bool](false)}
}

func (c FunctionsConfig) applyEnvVars(t *builder) {
	delete(t.envVars, "FLOCI_AZ_DOCKER_HOST_OVERRIDE")
	if c.Enabled && c.DockerHostOverride != "" {
		t.withEnv("FLOCI_AZ_DOCKER_HOST_OVERRIDE", c.DockerHostOverride)
	}

	t.applyService("FUNCTIONS", c.Enabled, setting{"MOCKED", boolStr(c.Mocked)},
		setting{"EPHEMERAL", optionalBool(c.Ephemeral)},
		setting{"CONTAINER_IDLE_TIMEOUT_SECONDS", optionalInt(c.ContainerIdleTimeoutSeconds)},
		setting{"CODE_PATH", c.CodePath})
}

// EntraConfig configures the Entra service. Use DefaultEntraConfig for emulator defaults.
type EntraConfig struct {
	Enabled                   bool
	DefaultTenantId           string
	Issuer                    string
	TokenLifetimeSeconds      *int64
	ValidateTokens            *bool
	ValidateClientCredentials *bool
	ValidateUserCredentials   *bool
	SigningKeyPath            string
	SeedFile                  string
	Seed                      string
}

func DefaultEntraConfig() EntraConfig {
	return EntraConfig{Enabled: true, DefaultTenantId: "00000000-0000-0000-0000-000000000002", TokenLifetimeSeconds: value[int64](3599), ValidateTokens: value[bool](false), ValidateClientCredentials: value[bool](false), ValidateUserCredentials: value[bool](false)}
}

func (c EntraConfig) applyEnvVars(t *builder) {
	if c.Seed != "" && c.SeedFile == "" {
		c.SeedFile = "/tmp/floci-entra-seed.json"
	}
	t.setServiceFile("ENTRA", c.Enabled, c.SeedFile, c.Seed)
	t.applyService("ENTRA", c.Enabled, setting{"DEFAULT_TENANT_ID", c.DefaultTenantId},
		setting{"TOKEN_LIFETIME_SECONDS", optionalInt64(c.TokenLifetimeSeconds)},
		setting{"VALIDATE_TOKENS", optionalBool(c.ValidateTokens)},
		setting{"VALIDATE_CLIENT_CREDENTIALS", optionalBool(c.ValidateClientCredentials)},
		setting{"VALIDATE_USER_CREDENTIALS", optionalBool(c.ValidateUserCredentials)},
		setting{"ISSUER", c.Issuer},
		setting{"SIGNING_KEY_PATH", c.SigningKeyPath},
		setting{"SEED_FILE", c.SeedFile})
}

// EventHubConfig configures the EventHub service. Use DefaultEventHubConfig for emulator defaults.
type EventHubConfig struct {
	Enabled          bool
	Mocked           bool
	DefaultNamespace string
	Entities         string
	AmqpPort         *int
	AmqpTlsPort      *int
	KafkaEnabled     *bool
	KafkaPort        *int
	ArtemisImage     string
	RedpandaImage    string
	ConsumerGroups   string
}

func DefaultEventHubConfig() EventHubConfig {
	return EventHubConfig{Enabled: true, DefaultNamespace: "emulatorNs1", Entities: "eh1:4", AmqpPort: value[int](5672), AmqpTlsPort: value[int](5671), KafkaPort: value[int](9093), ArtemisImage: "apache/artemis:2.57.0", RedpandaImage: "redpandadata/redpanda:latest", ConsumerGroups: "$Default,my-consumer-group", KafkaEnabled: value[bool](false)}
}

func (c EventHubConfig) applyEnvVars(t *builder) {
	t.applyService("EVENT_HUB", c.Enabled, setting{"MOCKED", boolStr(c.Mocked)},
		setting{"DEFAULT_NAMESPACE", c.DefaultNamespace},
		setting{"ENTITIES", c.Entities},
		setting{"AMQP_PORT", optionalInt(c.AmqpPort)},
		setting{"AMQP_TLS_PORT", optionalInt(c.AmqpTlsPort)},
		setting{"KAFKA_ENABLED", optionalBool(c.KafkaEnabled)},
		setting{"KAFKA_PORT", optionalInt(c.KafkaPort)},
		setting{"ARTEMIS_IMAGE", c.ArtemisImage},
		setting{"REDPANDA_IMAGE", c.RedpandaImage},
		setting{"CONSUMER_GROUPS", c.ConsumerGroups})
}

func optionalPort(port *int) string {
	if port == nil {
		return ""
	}
	return strconv.Itoa(*port)
}
