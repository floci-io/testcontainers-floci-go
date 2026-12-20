package flociaws

// WithAccessAnalyzerConfig applies AccessAnalyzer service configuration.
func WithAccessAnalyzerConfig(cfg AccessAnalyzerConfig) Option {
	return func(c *FlociContainer) { c.WithAccessAnalyzerConfig(cfg) }
}

// WithAccountConfig applies Account service configuration.
func WithAccountConfig(cfg AccountConfig) Option {
	return func(c *FlociContainer) { c.WithAccountConfig(cfg) }
}

// WithAppIntegrationsConfig applies AppIntegrations service configuration.
func WithAppIntegrationsConfig(cfg AppIntegrationsConfig) Option {
	return func(c *FlociContainer) { c.WithAppIntegrationsConfig(cfg) }
}

// WithApsConfig applies Aps service configuration.
func WithApsConfig(cfg ApsConfig) Option { return func(c *FlociContainer) { c.WithApsConfig(cfg) } }

// WithBcmPricingCalculatorConfig applies BcmPricingCalculator service configuration.
func WithBcmPricingCalculatorConfig(cfg BcmPricingCalculatorConfig) Option {
	return func(c *FlociContainer) { c.WithBcmPricingCalculatorConfig(cfg) }
}

// WithBedrockAgentCoreControlConfig applies BedrockAgentCoreControl service configuration.
func WithBedrockAgentCoreControlConfig(cfg BedrockAgentCoreControlConfig) Option {
	return func(c *FlociContainer) { c.WithBedrockAgentCoreControlConfig(cfg) }
}

// WithBedrockConfig applies Bedrock service configuration.
func WithBedrockConfig(cfg BedrockConfig) Option {
	return func(c *FlociContainer) { c.WithBedrockConfig(cfg) }
}

// WithBudgetsConfig applies Budgets service configuration.
func WithBudgetsConfig(cfg BudgetsConfig) Option {
	return func(c *FlociContainer) { c.WithBudgetsConfig(cfg) }
}

// WithCloudHsmV2Config applies CloudHsmV2 service configuration.
func WithCloudHsmV2Config(cfg CloudHsmV2Config) Option {
	return func(c *FlociContainer) { c.WithCloudHsmV2Config(cfg) }
}

// WithCodeGuruReviewerConfig applies CodeGuruReviewer service configuration.
func WithCodeGuruReviewerConfig(cfg CodeGuruReviewerConfig) Option {
	return func(c *FlociContainer) { c.WithCodeGuruReviewerConfig(cfg) }
}

// WithCognitoIdentityConfig applies CognitoIdentity service configuration.
func WithCognitoIdentityConfig(cfg CognitoIdentityConfig) Option {
	return func(c *FlociContainer) { c.WithCognitoIdentityConfig(cfg) }
}

// WithComprehendConfig applies Comprehend service configuration.
func WithComprehendConfig(cfg ComprehendConfig) Option {
	return func(c *FlociContainer) { c.WithComprehendConfig(cfg) }
}

// WithConfigServiceConfig applies ConfigService service configuration.
func WithConfigServiceConfig(cfg ConfigServiceConfig) Option {
	return func(c *FlociContainer) { c.WithConfigServiceConfig(cfg) }
}

// WithConnectConfig applies Connect service configuration.
func WithConnectConfig(cfg ConnectConfig) Option {
	return func(c *FlociContainer) { c.WithConnectConfig(cfg) }
}

// WithControlCatalogConfig applies ControlCatalog service configuration.
func WithControlCatalogConfig(cfg ControlCatalogConfig) Option {
	return func(c *FlociContainer) { c.WithControlCatalogConfig(cfg) }
}

// WithDataSyncConfig applies DataSync service configuration.
func WithDataSyncConfig(cfg DataSyncConfig) Option {
	return func(c *FlociContainer) { c.WithDataSyncConfig(cfg) }
}

// WithDetectiveConfig applies Detective service configuration.
func WithDetectiveConfig(cfg DetectiveConfig) Option {
	return func(c *FlociContainer) { c.WithDetectiveConfig(cfg) }
}

// WithDlmConfig applies Dlm service configuration.
func WithDlmConfig(cfg DlmConfig) Option { return func(c *FlociContainer) { c.WithDlmConfig(cfg) } }

// WithDmsConfig applies Dms service configuration.
func WithDmsConfig(cfg DmsConfig) Option { return func(c *FlociContainer) { c.WithDmsConfig(cfg) } }

// WithEc2InstanceConnectConfig applies Ec2InstanceConnect service configuration.
func WithEc2InstanceConnectConfig(cfg Ec2InstanceConnectConfig) Option {
	return func(c *FlociContainer) { c.WithEc2InstanceConnectConfig(cfg) }
}

// WithEfsConfig applies Efs service configuration.
func WithEfsConfig(cfg EfsConfig) Option { return func(c *FlociContainer) { c.WithEfsConfig(cfg) } }

// WithElasticBeanstalkConfig applies ElasticBeanstalk service configuration.
func WithElasticBeanstalkConfig(cfg ElasticBeanstalkConfig) Option {
	return func(c *FlociContainer) { c.WithElasticBeanstalkConfig(cfg) }
}

// WithEventBridgeV2Config applies EventBridgeV2 service configuration.
func WithEventBridgeV2Config(cfg EventBridgeV2Config) Option {
	return func(c *FlociContainer) { c.WithEventBridgeV2Config(cfg) }
}

// WithFisConfig applies Fis service configuration.
func WithFisConfig(cfg FisConfig) Option { return func(c *FlociContainer) { c.WithFisConfig(cfg) } }

// WithGlobalAcceleratorConfig applies GlobalAccelerator service configuration.
func WithGlobalAcceleratorConfig(cfg GlobalAcceleratorConfig) Option {
	return func(c *FlociContainer) { c.WithGlobalAcceleratorConfig(cfg) }
}

// WithGuardDutyConfig applies GuardDuty service configuration.
func WithGuardDutyConfig(cfg GuardDutyConfig) Option {
	return func(c *FlociContainer) { c.WithGuardDutyConfig(cfg) }
}

// WithInspector2Config applies Inspector2 service configuration.
func WithInspector2Config(cfg Inspector2Config) Option {
	return func(c *FlociContainer) { c.WithInspector2Config(cfg) }
}

// WithIotDataConfig applies IotData service configuration.
func WithIotDataConfig(cfg IotDataConfig) Option {
	return func(c *FlociContainer) { c.WithIotDataConfig(cfg) }
}

// WithLakeFormationConfig applies LakeFormation service configuration.
func WithLakeFormationConfig(cfg LakeFormationConfig) Option {
	return func(c *FlociContainer) { c.WithLakeFormationConfig(cfg) }
}

// WithLightsailConfig applies Lightsail service configuration.
func WithLightsailConfig(cfg LightsailConfig) Option {
	return func(c *FlociContainer) { c.WithLightsailConfig(cfg) }
}

// WithMacie2Config applies Macie2 service configuration.
func WithMacie2Config(cfg Macie2Config) Option {
	return func(c *FlociContainer) { c.WithMacie2Config(cfg) }
}

// WithMarketplaceConfig applies Marketplace service configuration.
func WithMarketplaceConfig(cfg MarketplaceConfig) Option {
	return func(c *FlociContainer) { c.WithMarketplaceConfig(cfg) }
}

// WithNetworkFirewallConfig applies NetworkFirewall service configuration.
func WithNetworkFirewallConfig(cfg NetworkFirewallConfig) Option {
	return func(c *FlociContainer) { c.WithNetworkFirewallConfig(cfg) }
}

// WithOamConfig applies Oam service configuration.
func WithOamConfig(cfg OamConfig) Option { return func(c *FlociContainer) { c.WithOamConfig(cfg) } }

// WithPaymentCryptographyConfig applies PaymentCryptography service configuration.
func WithPaymentCryptographyConfig(cfg PaymentCryptographyConfig) Option {
	return func(c *FlociContainer) { c.WithPaymentCryptographyConfig(cfg) }
}

// WithRamConfig applies Ram service configuration.
func WithRamConfig(cfg RamConfig) Option { return func(c *FlociContainer) { c.WithRamConfig(cfg) } }

// WithRekognitionConfig applies Rekognition service configuration.
func WithRekognitionConfig(cfg RekognitionConfig) Option {
	return func(c *FlociContainer) { c.WithRekognitionConfig(cfg) }
}

// WithResourceExplorer2Config applies ResourceExplorer2 service configuration.
func WithResourceExplorer2Config(cfg ResourceExplorer2Config) Option {
	return func(c *FlociContainer) { c.WithResourceExplorer2Config(cfg) }
}

// WithResourceGroupsConfig applies ResourceGroups service configuration.
func WithResourceGroupsConfig(cfg ResourceGroupsConfig) Option {
	return func(c *FlociContainer) { c.WithResourceGroupsConfig(cfg) }
}

// WithRoute53ResolverConfig applies Route53Resolver service configuration.
func WithRoute53ResolverConfig(cfg Route53ResolverConfig) Option {
	return func(c *FlociContainer) { c.WithRoute53ResolverConfig(cfg) }
}

// WithRumConfig applies Rum service configuration.
func WithRumConfig(cfg RumConfig) Option { return func(c *FlociContainer) { c.WithRumConfig(cfg) } }

// WithS3TablesConfig applies S3Tables service configuration.
func WithS3TablesConfig(cfg S3TablesConfig) Option {
	return func(c *FlociContainer) { c.WithS3TablesConfig(cfg) }
}

// WithS3VectorsConfig applies S3Vectors service configuration.
func WithS3VectorsConfig(cfg S3VectorsConfig) Option {
	return func(c *FlociContainer) { c.WithS3VectorsConfig(cfg) }
}

// WithSecurityHubConfig applies SecurityHub service configuration.
func WithSecurityHubConfig(cfg SecurityHubConfig) Option {
	return func(c *FlociContainer) { c.WithSecurityHubConfig(cfg) }
}

// WithServiceCatalogConfig applies ServiceCatalog service configuration.
func WithServiceCatalogConfig(cfg ServiceCatalogConfig) Option {
	return func(c *FlociContainer) { c.WithServiceCatalogConfig(cfg) }
}

// WithSsoAdminConfig applies SsoAdmin service configuration.
func WithSsoAdminConfig(cfg SsoAdminConfig) Option {
	return func(c *FlociContainer) { c.WithSsoAdminConfig(cfg) }
}

// WithTextractConfig applies Textract service configuration.
func WithTextractConfig(cfg TextractConfig) Option {
	return func(c *FlociContainer) { c.WithTextractConfig(cfg) }
}

// WithTranscribeConfig applies Transcribe service configuration.
func WithTranscribeConfig(cfg TranscribeConfig) Option {
	return func(c *FlociContainer) { c.WithTranscribeConfig(cfg) }
}

// WithTransferFamilyConfig applies TransferFamily service configuration.
func WithTransferFamilyConfig(cfg TransferFamilyConfig) Option {
	return func(c *FlociContainer) { c.WithTransferFamilyConfig(cfg) }
}

// WithTranslateConfig applies Translate service configuration.
func WithTranslateConfig(cfg TranslateConfig) Option {
	return func(c *FlociContainer) { c.WithTranslateConfig(cfg) }
}

// WithWafV2Config applies WafV2 service configuration.
func WithWafV2Config(cfg WafV2Config) Option {
	return func(c *FlociContainer) { c.WithWafV2Config(cfg) }
}

// WithXrayConfig applies Xray service configuration.
func WithXrayConfig(cfg XrayConfig) Option { return func(c *FlociContainer) { c.WithXrayConfig(cfg) } }
