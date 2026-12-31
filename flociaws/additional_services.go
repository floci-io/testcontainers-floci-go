package flociaws

// AccessAnalyzerConfig configures the AccessAnalyzer service.
type AccessAnalyzerConfig struct{ Enabled bool }

// DefaultAccessAnalyzerConfig returns the Java reference default.
func DefaultAccessAnalyzerConfig() AccessAnalyzerConfig { return AccessAnalyzerConfig{Enabled: true} }

func (c AccessAnalyzerConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_ACCESSANALYZER_ENABLED", boolStr(c.Enabled))
}

// WithAccessAnalyzerConfig applies AccessAnalyzer service configuration.
func (c *FlociContainer) WithAccessAnalyzerConfig(cfg AccessAnalyzerConfig) *FlociContainer {
	c.accessAnalyzerConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// AccountConfig configures the Account service.
type AccountConfig struct{ Enabled bool }

// DefaultAccountConfig returns the Java reference default.
func DefaultAccountConfig() AccountConfig { return AccountConfig{Enabled: true} }

func (c AccountConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_ACCOUNT_ENABLED", boolStr(c.Enabled))
}

// WithAccountConfig applies Account service configuration.
func (c *FlociContainer) WithAccountConfig(cfg AccountConfig) *FlociContainer {
	c.accountConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// AppIntegrationsConfig configures the AppIntegrations service.
type AppIntegrationsConfig struct{ Enabled bool }

// DefaultAppIntegrationsConfig returns the Java reference default.
func DefaultAppIntegrationsConfig() AppIntegrationsConfig {
	return AppIntegrationsConfig{Enabled: true}
}

func (c AppIntegrationsConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_APPINTEGRATIONS_ENABLED", boolStr(c.Enabled))
}

// WithAppIntegrationsConfig applies AppIntegrations service configuration.
func (c *FlociContainer) WithAppIntegrationsConfig(cfg AppIntegrationsConfig) *FlociContainer {
	c.appIntegrationsConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// ApsConfig configures the Aps service.
type ApsConfig struct{ Enabled bool }

// DefaultApsConfig returns the Java reference default.
func DefaultApsConfig() ApsConfig { return ApsConfig{Enabled: true} }

func (c ApsConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_APS_ENABLED", boolStr(c.Enabled))
}

// WithApsConfig applies Aps service configuration.
func (c *FlociContainer) WithApsConfig(cfg ApsConfig) *FlociContainer {
	c.apsConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// BcmPricingCalculatorConfig configures the BcmPricingCalculator service.
type BcmPricingCalculatorConfig struct{ Enabled bool }

// DefaultBcmPricingCalculatorConfig returns the Java reference default.
func DefaultBcmPricingCalculatorConfig() BcmPricingCalculatorConfig {
	return BcmPricingCalculatorConfig{Enabled: true}
}

func (c BcmPricingCalculatorConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_BCM_PRICING_CALCULATOR_ENABLED", boolStr(c.Enabled))
}

// WithBcmPricingCalculatorConfig applies BcmPricingCalculator service configuration.
func (c *FlociContainer) WithBcmPricingCalculatorConfig(cfg BcmPricingCalculatorConfig) *FlociContainer {
	c.bcmPricingCalculatorConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// BedrockAgentCoreControlConfig configures the BedrockAgentCoreControl service.
type BedrockAgentCoreControlConfig struct{ Enabled bool }

// DefaultBedrockAgentCoreControlConfig returns the Java reference default.
func DefaultBedrockAgentCoreControlConfig() BedrockAgentCoreControlConfig {
	return BedrockAgentCoreControlConfig{Enabled: true}
}

func (c BedrockAgentCoreControlConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_BEDROCK_AGENT_CORE_CONTROL_ENABLED", boolStr(c.Enabled))
}

// WithBedrockAgentCoreControlConfig applies BedrockAgentCoreControl service configuration.
func (c *FlociContainer) WithBedrockAgentCoreControlConfig(cfg BedrockAgentCoreControlConfig) *FlociContainer {
	c.bedrockAgentCoreControlConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// BedrockConfig configures the Bedrock service.
type BedrockConfig struct{ Enabled bool }

// DefaultBedrockConfig returns the Java reference default.
func DefaultBedrockConfig() BedrockConfig { return BedrockConfig{Enabled: true} }

func (c BedrockConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_BEDROCK_ENABLED", boolStr(c.Enabled))
}

// WithBedrockConfig applies Bedrock service configuration.
func (c *FlociContainer) WithBedrockConfig(cfg BedrockConfig) *FlociContainer {
	c.bedrockConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// BudgetsConfig configures the Budgets service.
type BudgetsConfig struct{ Enabled bool }

// DefaultBudgetsConfig returns the Java reference default.
func DefaultBudgetsConfig() BudgetsConfig { return BudgetsConfig{Enabled: true} }

func (c BudgetsConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_BUDGETS_ENABLED", boolStr(c.Enabled))
}

// WithBudgetsConfig applies Budgets service configuration.
func (c *FlociContainer) WithBudgetsConfig(cfg BudgetsConfig) *FlociContainer {
	c.budgetsConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// CloudHsmV2Config configures the CloudHsmV2 service.
type CloudHsmV2Config struct{ Enabled bool }

// DefaultCloudHsmV2Config returns the Java reference default.
func DefaultCloudHsmV2Config() CloudHsmV2Config { return CloudHsmV2Config{Enabled: true} }

func (c CloudHsmV2Config) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_CLOUDHSMV2_ENABLED", boolStr(c.Enabled))
}

// WithCloudHsmV2Config applies CloudHsmV2 service configuration.
func (c *FlociContainer) WithCloudHsmV2Config(cfg CloudHsmV2Config) *FlociContainer {
	c.cloudHsmV2Config = cfg
	cfg.applyEnvVars(c)
	return c
}

// CodeGuruReviewerConfig configures the CodeGuruReviewer service.
type CodeGuruReviewerConfig struct{ Enabled bool }

// DefaultCodeGuruReviewerConfig returns the Java reference default.
func DefaultCodeGuruReviewerConfig() CodeGuruReviewerConfig {
	return CodeGuruReviewerConfig{Enabled: true}
}

func (c CodeGuruReviewerConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_CODEGURUREVIEWER_ENABLED", boolStr(c.Enabled))
}

// WithCodeGuruReviewerConfig applies CodeGuruReviewer service configuration.
func (c *FlociContainer) WithCodeGuruReviewerConfig(cfg CodeGuruReviewerConfig) *FlociContainer {
	c.codeGuruReviewerConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// CognitoIdentityConfig configures the CognitoIdentity service.
type CognitoIdentityConfig struct{ Enabled bool }

// DefaultCognitoIdentityConfig returns the Java reference default.
func DefaultCognitoIdentityConfig() CognitoIdentityConfig {
	return CognitoIdentityConfig{Enabled: true}
}

func (c CognitoIdentityConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_COGNITOIDENTITY_ENABLED", boolStr(c.Enabled))
}

// WithCognitoIdentityConfig applies CognitoIdentity service configuration.
func (c *FlociContainer) WithCognitoIdentityConfig(cfg CognitoIdentityConfig) *FlociContainer {
	c.cognitoIdentityConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// ComprehendConfig configures the Comprehend service.
type ComprehendConfig struct{ Enabled bool }

// DefaultComprehendConfig returns the Java reference default.
func DefaultComprehendConfig() ComprehendConfig { return ComprehendConfig{Enabled: true} }

func (c ComprehendConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_COMPREHEND_ENABLED", boolStr(c.Enabled))
}

// WithComprehendConfig applies Comprehend service configuration.
func (c *FlociContainer) WithComprehendConfig(cfg ComprehendConfig) *FlociContainer {
	c.comprehendConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// ConfigServiceConfig configures the ConfigService service.
type ConfigServiceConfig struct{ Enabled bool }

// DefaultConfigServiceConfig returns the Java reference default.
func DefaultConfigServiceConfig() ConfigServiceConfig { return ConfigServiceConfig{Enabled: true} }

func (c ConfigServiceConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_CONFIGSERVICE_ENABLED", boolStr(c.Enabled))
}

// WithConfigServiceConfig applies ConfigService service configuration.
func (c *FlociContainer) WithConfigServiceConfig(cfg ConfigServiceConfig) *FlociContainer {
	c.configServiceConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// ConnectConfig configures the Connect service.
type ConnectConfig struct{ Enabled bool }

// DefaultConnectConfig returns the Java reference default.
func DefaultConnectConfig() ConnectConfig { return ConnectConfig{Enabled: true} }

func (c ConnectConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_CONNECT_ENABLED", boolStr(c.Enabled))
}

// WithConnectConfig applies Connect service configuration.
func (c *FlociContainer) WithConnectConfig(cfg ConnectConfig) *FlociContainer {
	c.connectConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// ControlCatalogConfig configures the ControlCatalog service.
type ControlCatalogConfig struct{ Enabled bool }

// DefaultControlCatalogConfig returns the Java reference default.
func DefaultControlCatalogConfig() ControlCatalogConfig { return ControlCatalogConfig{Enabled: true} }

func (c ControlCatalogConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_CONTROLCATALOG_ENABLED", boolStr(c.Enabled))
}

// WithControlCatalogConfig applies ControlCatalog service configuration.
func (c *FlociContainer) WithControlCatalogConfig(cfg ControlCatalogConfig) *FlociContainer {
	c.controlCatalogConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// DataSyncConfig configures the DataSync service.
type DataSyncConfig struct{ Enabled bool }

// DefaultDataSyncConfig returns the Java reference default.
func DefaultDataSyncConfig() DataSyncConfig { return DataSyncConfig{Enabled: true} }

func (c DataSyncConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_DATASYNC_ENABLED", boolStr(c.Enabled))
}

// WithDataSyncConfig applies DataSync service configuration.
func (c *FlociContainer) WithDataSyncConfig(cfg DataSyncConfig) *FlociContainer {
	c.dataSyncConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// DetectiveConfig configures the Detective service.
type DetectiveConfig struct{ Enabled bool }

// DefaultDetectiveConfig returns the Java reference default.
func DefaultDetectiveConfig() DetectiveConfig { return DetectiveConfig{Enabled: true} }

func (c DetectiveConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_DETECTIVE_ENABLED", boolStr(c.Enabled))
}

// WithDetectiveConfig applies Detective service configuration.
func (c *FlociContainer) WithDetectiveConfig(cfg DetectiveConfig) *FlociContainer {
	c.detectiveConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// DlmConfig configures the Dlm service.
type DlmConfig struct{ Enabled bool }

// DefaultDlmConfig returns the Java reference default.
func DefaultDlmConfig() DlmConfig { return DlmConfig{Enabled: true} }

func (c DlmConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_DLM_ENABLED", boolStr(c.Enabled))
}

// WithDlmConfig applies Dlm service configuration.
func (c *FlociContainer) WithDlmConfig(cfg DlmConfig) *FlociContainer {
	c.dlmConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// DmsConfig configures the Dms service.
type DmsConfig struct{ Enabled bool }

// DefaultDmsConfig returns the Java reference default.
func DefaultDmsConfig() DmsConfig { return DmsConfig{Enabled: true} }

func (c DmsConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_DMS_ENABLED", boolStr(c.Enabled))
}

// WithDmsConfig applies Dms service configuration.
func (c *FlociContainer) WithDmsConfig(cfg DmsConfig) *FlociContainer {
	c.dmsConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// Ec2InstanceConnectConfig configures the Ec2InstanceConnect service.
type Ec2InstanceConnectConfig struct{ Enabled bool }

// DefaultEc2InstanceConnectConfig returns the Java reference default.
func DefaultEc2InstanceConnectConfig() Ec2InstanceConnectConfig {
	return Ec2InstanceConnectConfig{Enabled: true}
}

func (c Ec2InstanceConnectConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_EC2INSTANCECONNECT_ENABLED", boolStr(c.Enabled))
}

// WithEc2InstanceConnectConfig applies Ec2InstanceConnect service configuration.
func (c *FlociContainer) WithEc2InstanceConnectConfig(cfg Ec2InstanceConnectConfig) *FlociContainer {
	c.ec2InstanceConnectConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// EfsConfig configures the Efs service.
type EfsConfig struct{ Enabled bool }

// DefaultEfsConfig returns the Java reference default.
func DefaultEfsConfig() EfsConfig { return EfsConfig{Enabled: true} }

func (c EfsConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_EFS_ENABLED", boolStr(c.Enabled))
}

// WithEfsConfig applies Efs service configuration.
func (c *FlociContainer) WithEfsConfig(cfg EfsConfig) *FlociContainer {
	c.efsConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// ElasticBeanstalkConfig configures the ElasticBeanstalk service.
type ElasticBeanstalkConfig struct{ Enabled bool }

// DefaultElasticBeanstalkConfig returns the Java reference default.
func DefaultElasticBeanstalkConfig() ElasticBeanstalkConfig {
	return ElasticBeanstalkConfig{Enabled: true}
}

func (c ElasticBeanstalkConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_ELASTICBEANSTALK_ENABLED", boolStr(c.Enabled))
}

// WithElasticBeanstalkConfig applies ElasticBeanstalk service configuration.
func (c *FlociContainer) WithElasticBeanstalkConfig(cfg ElasticBeanstalkConfig) *FlociContainer {
	c.elasticBeanstalkConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// EventBridgeV2Config configures the EventBridgeV2 service.
type EventBridgeV2Config struct{ Enabled bool }

// DefaultEventBridgeV2Config returns the Java reference default.
func DefaultEventBridgeV2Config() EventBridgeV2Config { return EventBridgeV2Config{Enabled: true} }

func (c EventBridgeV2Config) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_EVENTBRIDGEV2_ENABLED", boolStr(c.Enabled))
}

// WithEventBridgeV2Config applies EventBridgeV2 service configuration.
func (c *FlociContainer) WithEventBridgeV2Config(cfg EventBridgeV2Config) *FlociContainer {
	c.eventBridgeV2Config = cfg
	cfg.applyEnvVars(c)
	return c
}

// FisConfig configures the Fis service.
type FisConfig struct {
	Enabled bool

	// InjectApiAnyService lets the aws:fis:inject-api-* actions take any service namespace
	// instead of only the ec2 and kinesis ones AWS supports.
	InjectApiAnyService *bool
}

// DefaultFisConfig returns the Java reference default.
func DefaultFisConfig() FisConfig {
	return FisConfig{Enabled: true, InjectApiAnyService: value[bool](false)}
}

func (c FisConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_FIS_ENABLED", boolStr(c.Enabled))
	delete(t.envVars, "FLOCI_SERVICES_FIS_INJECT_API_ANY_SERVICE")
	if c.Enabled && optionalBool(c.InjectApiAnyService) != "" {
		t.withEnv("FLOCI_SERVICES_FIS_INJECT_API_ANY_SERVICE", optionalBool(c.InjectApiAnyService))
	}
}

// WithFisConfig applies Fis service configuration.
func (c *FlociContainer) WithFisConfig(cfg FisConfig) *FlociContainer {
	c.fisConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// GlobalAcceleratorConfig configures the GlobalAccelerator service.
type GlobalAcceleratorConfig struct{ Enabled bool }

// DefaultGlobalAcceleratorConfig returns the Java reference default.
func DefaultGlobalAcceleratorConfig() GlobalAcceleratorConfig {
	return GlobalAcceleratorConfig{Enabled: true}
}

func (c GlobalAcceleratorConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_GLOBALACCELERATOR_ENABLED", boolStr(c.Enabled))
}

// WithGlobalAcceleratorConfig applies GlobalAccelerator service configuration.
func (c *FlociContainer) WithGlobalAcceleratorConfig(cfg GlobalAcceleratorConfig) *FlociContainer {
	c.globalAcceleratorConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// GuardDutyConfig configures the GuardDuty service.
type GuardDutyConfig struct{ Enabled bool }

// DefaultGuardDutyConfig returns the Java reference default.
func DefaultGuardDutyConfig() GuardDutyConfig { return GuardDutyConfig{Enabled: true} }

func (c GuardDutyConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_GUARDDUTY_ENABLED", boolStr(c.Enabled))
}

// WithGuardDutyConfig applies GuardDuty service configuration.
func (c *FlociContainer) WithGuardDutyConfig(cfg GuardDutyConfig) *FlociContainer {
	c.guardDutyConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// Inspector2Config configures the Inspector2 service.
type Inspector2Config struct{ Enabled bool }

// DefaultInspector2Config returns the Java reference default.
func DefaultInspector2Config() Inspector2Config { return Inspector2Config{Enabled: true} }

func (c Inspector2Config) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_INSPECTOR2_ENABLED", boolStr(c.Enabled))
}

// WithInspector2Config applies Inspector2 service configuration.
func (c *FlociContainer) WithInspector2Config(cfg Inspector2Config) *FlociContainer {
	c.inspector2Config = cfg
	cfg.applyEnvVars(c)
	return c
}

// IotDataConfig configures the IotData service.
type IotDataConfig struct{ Enabled bool }

// DefaultIotDataConfig returns the Java reference default.
func DefaultIotDataConfig() IotDataConfig { return IotDataConfig{Enabled: true} }

func (c IotDataConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_IOTDATA_ENABLED", boolStr(c.Enabled))
}

// WithIotDataConfig applies IotData service configuration.
func (c *FlociContainer) WithIotDataConfig(cfg IotDataConfig) *FlociContainer {
	c.iotDataConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// LakeFormationConfig configures the LakeFormation service.
type LakeFormationConfig struct{ Enabled bool }

// DefaultLakeFormationConfig returns the Java reference default.
func DefaultLakeFormationConfig() LakeFormationConfig { return LakeFormationConfig{Enabled: true} }

func (c LakeFormationConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_LAKEFORMATION_ENABLED", boolStr(c.Enabled))
}

// WithLakeFormationConfig applies LakeFormation service configuration.
func (c *FlociContainer) WithLakeFormationConfig(cfg LakeFormationConfig) *FlociContainer {
	c.lakeFormationConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// LightsailConfig configures the Lightsail service.
type LightsailConfig struct{ Enabled bool }

// DefaultLightsailConfig returns the Java reference default.
func DefaultLightsailConfig() LightsailConfig { return LightsailConfig{Enabled: true} }

func (c LightsailConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_LIGHTSAIL_ENABLED", boolStr(c.Enabled))
}

// WithLightsailConfig applies Lightsail service configuration.
func (c *FlociContainer) WithLightsailConfig(cfg LightsailConfig) *FlociContainer {
	c.lightsailConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// Macie2Config configures the Macie2 service.
type Macie2Config struct{ Enabled bool }

// DefaultMacie2Config returns the Java reference default.
func DefaultMacie2Config() Macie2Config { return Macie2Config{Enabled: true} }

func (c Macie2Config) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_MACIE2_ENABLED", boolStr(c.Enabled))
}

// WithMacie2Config applies Macie2 service configuration.
func (c *FlociContainer) WithMacie2Config(cfg Macie2Config) *FlociContainer {
	c.macie2Config = cfg
	cfg.applyEnvVars(c)
	return c
}

// MarketplaceConfig configures the Marketplace service.
type MarketplaceConfig struct{ Enabled bool }

// DefaultMarketplaceConfig returns the Java reference default.
func DefaultMarketplaceConfig() MarketplaceConfig { return MarketplaceConfig{Enabled: true} }

func (c MarketplaceConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_MARKETPLACE_ENABLED", boolStr(c.Enabled))
}

// WithMarketplaceConfig applies Marketplace service configuration.
func (c *FlociContainer) WithMarketplaceConfig(cfg MarketplaceConfig) *FlociContainer {
	c.marketplaceConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// NetworkFirewallConfig configures the NetworkFirewall service.
type NetworkFirewallConfig struct{ Enabled bool }

// DefaultNetworkFirewallConfig returns the Java reference default.
func DefaultNetworkFirewallConfig() NetworkFirewallConfig {
	return NetworkFirewallConfig{Enabled: true}
}

func (c NetworkFirewallConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_NETWORKFIREWALL_ENABLED", boolStr(c.Enabled))
}

// WithNetworkFirewallConfig applies NetworkFirewall service configuration.
func (c *FlociContainer) WithNetworkFirewallConfig(cfg NetworkFirewallConfig) *FlociContainer {
	c.networkFirewallConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// OamConfig configures the Oam service.
type OamConfig struct{ Enabled bool }

// DefaultOamConfig returns the Java reference default.
func DefaultOamConfig() OamConfig { return OamConfig{Enabled: true} }

func (c OamConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_OAM_ENABLED", boolStr(c.Enabled))
}

// WithOamConfig applies Oam service configuration.
func (c *FlociContainer) WithOamConfig(cfg OamConfig) *FlociContainer {
	c.oamConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// PaymentCryptographyConfig configures the PaymentCryptography service.
type PaymentCryptographyConfig struct{ Enabled bool }

// DefaultPaymentCryptographyConfig returns the Java reference default.
func DefaultPaymentCryptographyConfig() PaymentCryptographyConfig {
	return PaymentCryptographyConfig{Enabled: true}
}

func (c PaymentCryptographyConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_PAYMENTCRYPTOGRAPHY_ENABLED", boolStr(c.Enabled))
}

// WithPaymentCryptographyConfig applies PaymentCryptography service configuration.
func (c *FlociContainer) WithPaymentCryptographyConfig(cfg PaymentCryptographyConfig) *FlociContainer {
	c.paymentCryptographyConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// RamConfig configures the Ram service.
type RamConfig struct{ Enabled bool }

// DefaultRamConfig returns the Java reference default.
func DefaultRamConfig() RamConfig { return RamConfig{Enabled: true} }

func (c RamConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_RAM_ENABLED", boolStr(c.Enabled))
}

// WithRamConfig applies Ram service configuration.
func (c *FlociContainer) WithRamConfig(cfg RamConfig) *FlociContainer {
	c.ramConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// RekognitionConfig configures the Rekognition service.
type RekognitionConfig struct{ Enabled bool }

// DefaultRekognitionConfig returns the Java reference default.
func DefaultRekognitionConfig() RekognitionConfig { return RekognitionConfig{Enabled: true} }

func (c RekognitionConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_REKOGNITION_ENABLED", boolStr(c.Enabled))
}

// WithRekognitionConfig applies Rekognition service configuration.
func (c *FlociContainer) WithRekognitionConfig(cfg RekognitionConfig) *FlociContainer {
	c.rekognitionConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// ResourceExplorer2Config configures the ResourceExplorer2 service.
type ResourceExplorer2Config struct{ Enabled bool }

// DefaultResourceExplorer2Config returns the Java reference default.
func DefaultResourceExplorer2Config() ResourceExplorer2Config {
	return ResourceExplorer2Config{Enabled: true}
}

func (c ResourceExplorer2Config) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_RESOURCEEXPLORER2_ENABLED", boolStr(c.Enabled))
}

// WithResourceExplorer2Config applies ResourceExplorer2 service configuration.
func (c *FlociContainer) WithResourceExplorer2Config(cfg ResourceExplorer2Config) *FlociContainer {
	c.resourceExplorer2Config = cfg
	cfg.applyEnvVars(c)
	return c
}

// ResourceGroupsConfig configures the ResourceGroups service.
type ResourceGroupsConfig struct{ Enabled bool }

// DefaultResourceGroupsConfig returns the Java reference default.
func DefaultResourceGroupsConfig() ResourceGroupsConfig { return ResourceGroupsConfig{Enabled: true} }

func (c ResourceGroupsConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_RESOURCE_GROUPS_ENABLED", boolStr(c.Enabled))
}

// WithResourceGroupsConfig applies ResourceGroups service configuration.
func (c *FlociContainer) WithResourceGroupsConfig(cfg ResourceGroupsConfig) *FlociContainer {
	c.resourceGroupsConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// Route53ResolverConfig configures the Route53Resolver service.
type Route53ResolverConfig struct{ Enabled bool }

// DefaultRoute53ResolverConfig returns the Java reference default.
func DefaultRoute53ResolverConfig() Route53ResolverConfig {
	return Route53ResolverConfig{Enabled: true}
}

func (c Route53ResolverConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_ROUTE53RESOLVER_ENABLED", boolStr(c.Enabled))
}

// WithRoute53ResolverConfig applies Route53Resolver service configuration.
func (c *FlociContainer) WithRoute53ResolverConfig(cfg Route53ResolverConfig) *FlociContainer {
	c.route53ResolverConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// RumConfig configures the Rum service.
type RumConfig struct{ Enabled bool }

// DefaultRumConfig returns the Java reference default.
func DefaultRumConfig() RumConfig { return RumConfig{Enabled: true} }

func (c RumConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_RUM_ENABLED", boolStr(c.Enabled))
}

// WithRumConfig applies Rum service configuration.
func (c *FlociContainer) WithRumConfig(cfg RumConfig) *FlociContainer {
	c.rumConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// S3TablesConfig configures the S3Tables service.
type S3TablesConfig struct{ Enabled bool }

// DefaultS3TablesConfig returns the Java reference default.
func DefaultS3TablesConfig() S3TablesConfig { return S3TablesConfig{Enabled: true} }

func (c S3TablesConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_S3TABLES_ENABLED", boolStr(c.Enabled))
}

// WithS3TablesConfig applies S3Tables service configuration.
func (c *FlociContainer) WithS3TablesConfig(cfg S3TablesConfig) *FlociContainer {
	c.s3TablesConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// S3VectorsConfig configures the S3Vectors service.
type S3VectorsConfig struct{ Enabled bool }

// DefaultS3VectorsConfig returns the Java reference default.
func DefaultS3VectorsConfig() S3VectorsConfig { return S3VectorsConfig{Enabled: true} }

func (c S3VectorsConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_S3VECTORS_ENABLED", boolStr(c.Enabled))
}

// WithS3VectorsConfig applies S3Vectors service configuration.
func (c *FlociContainer) WithS3VectorsConfig(cfg S3VectorsConfig) *FlociContainer {
	c.s3VectorsConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// SecurityHubConfig configures the SecurityHub service.
type SecurityHubConfig struct{ Enabled bool }

// DefaultSecurityHubConfig returns the Java reference default.
func DefaultSecurityHubConfig() SecurityHubConfig { return SecurityHubConfig{Enabled: true} }

func (c SecurityHubConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_SECURITYHUB_ENABLED", boolStr(c.Enabled))
}

// WithSecurityHubConfig applies SecurityHub service configuration.
func (c *FlociContainer) WithSecurityHubConfig(cfg SecurityHubConfig) *FlociContainer {
	c.securityHubConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// ServiceCatalogConfig configures the ServiceCatalog service.
type ServiceCatalogConfig struct{ Enabled bool }

// DefaultServiceCatalogConfig returns the Java reference default.
func DefaultServiceCatalogConfig() ServiceCatalogConfig { return ServiceCatalogConfig{Enabled: true} }

func (c ServiceCatalogConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_SERVICECATALOG_ENABLED", boolStr(c.Enabled))
}

// WithServiceCatalogConfig applies ServiceCatalog service configuration.
func (c *FlociContainer) WithServiceCatalogConfig(cfg ServiceCatalogConfig) *FlociContainer {
	c.serviceCatalogConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// SsoAdminConfig configures the SsoAdmin service.
type SsoAdminConfig struct{ Enabled bool }

// DefaultSsoAdminConfig returns the Java reference default.
func DefaultSsoAdminConfig() SsoAdminConfig { return SsoAdminConfig{Enabled: true} }

func (c SsoAdminConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_SSOADMIN_ENABLED", boolStr(c.Enabled))
}

// WithSsoAdminConfig applies SsoAdmin service configuration.
func (c *FlociContainer) WithSsoAdminConfig(cfg SsoAdminConfig) *FlociContainer {
	c.ssoAdminConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// TextractConfig configures the Textract service.
type TextractConfig struct{ Enabled bool }

// DefaultTextractConfig returns the Java reference default.
func DefaultTextractConfig() TextractConfig { return TextractConfig{Enabled: true} }

func (c TextractConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_TEXTRACT_ENABLED", boolStr(c.Enabled))
}

// WithTextractConfig applies Textract service configuration.
func (c *FlociContainer) WithTextractConfig(cfg TextractConfig) *FlociContainer {
	c.textractConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// TranscribeConfig configures the Transcribe service.
type TranscribeConfig struct{ Enabled bool }

// DefaultTranscribeConfig returns the Java reference default.
func DefaultTranscribeConfig() TranscribeConfig { return TranscribeConfig{Enabled: true} }

func (c TranscribeConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_TRANSCRIBE_ENABLED", boolStr(c.Enabled))
}

// WithTranscribeConfig applies Transcribe service configuration.
func (c *FlociContainer) WithTranscribeConfig(cfg TranscribeConfig) *FlociContainer {
	c.transcribeConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// TransferFamilyConfig configures the TransferFamily service.
type TransferFamilyConfig struct{ Enabled bool }

// DefaultTransferFamilyConfig returns the Java reference default.
func DefaultTransferFamilyConfig() TransferFamilyConfig { return TransferFamilyConfig{Enabled: true} }

func (c TransferFamilyConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_TRANSFER_ENABLED", boolStr(c.Enabled))
}

// WithTransferFamilyConfig applies TransferFamily service configuration.
func (c *FlociContainer) WithTransferFamilyConfig(cfg TransferFamilyConfig) *FlociContainer {
	c.transferFamilyConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// TranslateConfig configures the Translate service.
type TranslateConfig struct{ Enabled bool }

// DefaultTranslateConfig returns the Java reference default.
func DefaultTranslateConfig() TranslateConfig { return TranslateConfig{Enabled: true} }

func (c TranslateConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_TRANSLATE_ENABLED", boolStr(c.Enabled))
}

// WithTranslateConfig applies Translate service configuration.
func (c *FlociContainer) WithTranslateConfig(cfg TranslateConfig) *FlociContainer {
	c.translateConfig = cfg
	cfg.applyEnvVars(c)
	return c
}

// WafV2Config configures the WafV2 service.
type WafV2Config struct{ Enabled bool }

// DefaultWafV2Config returns the Java reference default.
func DefaultWafV2Config() WafV2Config { return WafV2Config{Enabled: true} }

func (c WafV2Config) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_WAFV2_ENABLED", boolStr(c.Enabled))
}

// WithWafV2Config applies WafV2 service configuration.
func (c *FlociContainer) WithWafV2Config(cfg WafV2Config) *FlociContainer {
	c.wafV2Config = cfg
	cfg.applyEnvVars(c)
	return c
}

// XrayConfig configures the Xray service.
type XrayConfig struct{ Enabled bool }

// DefaultXrayConfig returns the Java reference default.
func DefaultXrayConfig() XrayConfig { return XrayConfig{Enabled: true} }

func (c XrayConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_XRAY_ENABLED", boolStr(c.Enabled))
}

// WithXrayConfig applies Xray service configuration.
func (c *FlociContainer) WithXrayConfig(cfg XrayConfig) *FlociContainer {
	c.xrayConfig = cfg
	cfg.applyEnvVars(c)
	return c
}
