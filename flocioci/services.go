package flocioci

import (
	"strconv"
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
	c.withEnv(ociDescriptor.ServiceEnv(token, "ENABLED"), boolStr(enabled))
	for _, s := range settings {
		key := ociDescriptor.ServiceEnv(token, s.name)
		if enabled && s.value != "" {
			c.withEnv(key, s.value)
		} else {
			delete(c.envVars, key)
		}
	}
}

// service is one Floci OCI service: its token in FLOCI_OCI_SERVICES_<token>_ENABLED and whether it
// has a mock switch (FLOCI_OCI_SERVICES_<token>_MOCK, false by default). The list mirrors ServicesConfig
// in the emulator's EmulatorConfig.
type service struct {
	token    string
	mockable bool
}

var services = []service{
	{token: "PSQL", mockable: true},
	{token: "GOVERNANCERULES"},
	{token: "ORGANIZATIONS"},
	{token: "IDENTITY"},
	{token: "OBJECTSTORAGE"},
	{token: "QUEUE"},
	{token: "KMS"},
	{token: "VAULT"},
	{token: "STREAMING"},
	{token: "FUNCTIONS", mockable: true},
	{token: "OKE", mockable: true},
}

// IdentityConfig configures the Identity (IAM) service.
type IdentityConfig struct {
	Enabled bool
}

func DefaultIdentityConfig() IdentityConfig { return IdentityConfig{Enabled: true} }

func (c IdentityConfig) applyEnvVars(t *builder) {
	t.applyService("IDENTITY", c.Enabled)
}

// ObjectStorageConfig configures the Object Storage service.
type ObjectStorageConfig struct {
	Enabled bool
}

func DefaultObjectStorageConfig() ObjectStorageConfig { return ObjectStorageConfig{Enabled: true} }

func (c ObjectStorageConfig) applyEnvVars(t *builder) {
	t.applyService("OBJECTSTORAGE", c.Enabled)
}

// QueueConfig configures the Queue service.
type QueueConfig struct {
	Enabled bool
}

func DefaultQueueConfig() QueueConfig { return QueueConfig{Enabled: true} }

func (c QueueConfig) applyEnvVars(t *builder) {
	t.applyService("QUEUE", c.Enabled)
}

// KmsConfig configures the Key Management service.
type KmsConfig struct {
	Enabled bool
}

func DefaultKmsConfig() KmsConfig { return KmsConfig{Enabled: true} }

func (c KmsConfig) applyEnvVars(t *builder) {
	t.applyService("KMS", c.Enabled)
}

// VaultConfig configures the Vault (secrets) service.
type VaultConfig struct {
	Enabled bool
}

func DefaultVaultConfig() VaultConfig { return VaultConfig{Enabled: true} }

func (c VaultConfig) applyEnvVars(t *builder) {
	t.applyService("VAULT", c.Enabled)
}

// StreamingConfig configures the Streaming service.
type StreamingConfig struct {
	Enabled bool
}

func DefaultStreamingConfig() StreamingConfig { return StreamingConfig{Enabled: true} }

func (c StreamingConfig) applyEnvVars(t *builder) {
	t.applyService("STREAMING", c.Enabled)
}

// applyAllConfigs applies the default config of every service.
func (c *builder) applyAllConfigs() {
	DefaultPsqlConfig().applyEnvVars(c)
	DefaultGovernanceRulesConfig().applyEnvVars(c)
	DefaultOrganizationsConfig().applyEnvVars(c)
	DefaultIdentityConfig().applyEnvVars(c)
	DefaultObjectStorageConfig().applyEnvVars(c)
	DefaultQueueConfig().applyEnvVars(c)
	DefaultKmsConfig().applyEnvVars(c)
	DefaultVaultConfig().applyEnvVars(c)
	DefaultStreamingConfig().applyEnvVars(c)
	DefaultFunctionsConfig().applyEnvVars(c)
	DefaultOkeConfig().applyEnvVars(c)
}

// OrganizationsConfig configures the Organizations service.
type OrganizationsConfig struct{ Enabled bool }

func DefaultOrganizationsConfig() OrganizationsConfig { return OrganizationsConfig{Enabled: true} }
func (c OrganizationsConfig) applyEnvVars(t *builder) { t.applyService("ORGANIZATIONS", c.Enabled) }

// GovernanceRulesConfig configures the GovernanceRules service.
type GovernanceRulesConfig struct{ Enabled bool }

func DefaultGovernanceRulesConfig() GovernanceRulesConfig {
	return GovernanceRulesConfig{Enabled: true}
}
func (c GovernanceRulesConfig) applyEnvVars(t *builder) { t.applyService("GOVERNANCERULES", c.Enabled) }

// FunctionsConfig configures the Functions service. Use DefaultFunctionsConfig for emulator defaults.
type FunctionsConfig struct {
	Enabled               bool
	Mock                  bool
	ServerImage           string
	ServerBasePort        *int
	ServerPortsCount      *int
	StartupTimeoutSeconds *int
}

func DefaultFunctionsConfig() FunctionsConfig {
	return FunctionsConfig{Enabled: true, ServerImage: "fnproject/fnserver:latest", ServerBasePort: value[int](8085), ServerPortsCount: value[int](10), StartupTimeoutSeconds: value[int](120)}
}

func (c FunctionsConfig) applyEnvVars(t *builder) {
	t.applyService("FUNCTIONS", c.Enabled, setting{"MOCK", boolStr(c.Mock)},
		setting{"SERVER_IMAGE", c.ServerImage},
		setting{"SERVER_BASE_PORT", optionalInt(c.ServerBasePort)},
		setting{"SERVER_MAX_PORT", maxPort(c.ServerBasePort, c.ServerPortsCount)},
		setting{"STARTUP_TIMEOUT_SECONDS", optionalInt(c.StartupTimeoutSeconds)})
}

// OkeConfig configures the Oke service. Use DefaultOkeConfig for emulator defaults.
type OkeConfig struct {
	Enabled             bool
	Mock                bool
	DefaultImage        string
	ApiServerBasePort   *int
	ApiServerPortsCount *int
	KubeconfigAuth      string
	EndpointMode        string
	ReadyTimeoutSeconds *int
}

func DefaultOkeConfig() OkeConfig {
	return OkeConfig{Enabled: true, DefaultImage: "rancher/k3s:v1.30.1-k3s1", ApiServerBasePort: value[int](6443), ApiServerPortsCount: value[int](10), KubeconfigAuth: "exec", EndpointMode: "host", ReadyTimeoutSeconds: value[int](300)}
}

func (c OkeConfig) applyEnvVars(t *builder) {
	t.applyService("OKE", c.Enabled, setting{"MOCK", boolStr(c.Mock)},
		setting{"DEFAULT_IMAGE", c.DefaultImage},
		setting{"API_SERVER_BASE_PORT", optionalInt(c.ApiServerBasePort)},
		setting{"API_SERVER_MAX_PORT", maxPort(c.ApiServerBasePort, c.ApiServerPortsCount)},
		setting{"KUBECONFIG_AUTH", c.KubeconfigAuth},
		setting{"ENDPOINT_MODE", c.EndpointMode},
		setting{"READY_TIMEOUT_SECONDS", optionalInt(c.ReadyTimeoutSeconds)})
}

// PsqlConfig configures the Psql service. Use DefaultPsqlConfig for emulator defaults.
type PsqlConfig struct {
	Enabled             bool
	Mock                bool
	Image               string
	BasePort            int
	PortsCount          int
	ReadyTimeoutSeconds int
}

func DefaultPsqlConfig() PsqlConfig {
	return PsqlConfig{Enabled: true, Image: "postgres:{major}-alpine", BasePort: 15432, PortsCount: 10, ReadyTimeoutSeconds: 120}
}

func (c PsqlConfig) applyEnvVars(t *builder) {
	t.applyService("PSQL", c.Enabled, setting{"MOCK", boolStr(c.Mock)},
		setting{"IMAGE", c.Image},
		setting{"BASE_PORT", strconv.Itoa(c.BasePort)},
		setting{"MAX_PORT", strconv.Itoa(c.BasePort + c.PortsCount - 1)},
		setting{"READY_TIMEOUT_SECONDS", strconv.Itoa(c.ReadyTimeoutSeconds)})
}
