package flociaws

import "testing"

func TestAdditionalServiceConfigurationsAreRegistered(t *testing.T) {
	tests := []struct {
		name, key string
		option    Option
		stored    func(*FlociContainer) bool
	}{
		{"AccessAnalyzer", "FLOCI_SERVICES_ACCESSANALYZER_ENABLED", WithAccessAnalyzerConfig(AccessAnalyzerConfig{Enabled: false}), func(c *FlociContainer) bool { return c.accessAnalyzerConfig.Enabled }},
		{"Account", "FLOCI_SERVICES_ACCOUNT_ENABLED", WithAccountConfig(AccountConfig{Enabled: false}), func(c *FlociContainer) bool { return c.accountConfig.Enabled }},
		{"AppIntegrations", "FLOCI_SERVICES_APPINTEGRATIONS_ENABLED", WithAppIntegrationsConfig(AppIntegrationsConfig{Enabled: false}), func(c *FlociContainer) bool { return c.appIntegrationsConfig.Enabled }},
		{"Aps", "FLOCI_SERVICES_APS_ENABLED", WithApsConfig(ApsConfig{Enabled: false}), func(c *FlociContainer) bool { return c.apsConfig.Enabled }},
		{"BcmPricingCalculator", "FLOCI_SERVICES_BCM_PRICING_CALCULATOR_ENABLED", WithBcmPricingCalculatorConfig(BcmPricingCalculatorConfig{Enabled: false}), func(c *FlociContainer) bool { return c.bcmPricingCalculatorConfig.Enabled }},
		{"BedrockAgentCoreControl", "FLOCI_SERVICES_BEDROCK_AGENT_CORE_CONTROL_ENABLED", WithBedrockAgentCoreControlConfig(BedrockAgentCoreControlConfig{Enabled: false}), func(c *FlociContainer) bool { return c.bedrockAgentCoreControlConfig.Enabled }},
		{"Bedrock", "FLOCI_SERVICES_BEDROCK_ENABLED", WithBedrockConfig(BedrockConfig{Enabled: false}), func(c *FlociContainer) bool { return c.bedrockConfig.Enabled }},
		{"Budgets", "FLOCI_SERVICES_BUDGETS_ENABLED", WithBudgetsConfig(BudgetsConfig{Enabled: false}), func(c *FlociContainer) bool { return c.budgetsConfig.Enabled }},
		{"CloudHsmV2", "FLOCI_SERVICES_CLOUDHSMV2_ENABLED", WithCloudHsmV2Config(CloudHsmV2Config{Enabled: false}), func(c *FlociContainer) bool { return c.cloudHsmV2Config.Enabled }},
		{"CodeGuruReviewer", "FLOCI_SERVICES_CODEGURUREVIEWER_ENABLED", WithCodeGuruReviewerConfig(CodeGuruReviewerConfig{Enabled: false}), func(c *FlociContainer) bool { return c.codeGuruReviewerConfig.Enabled }},
		{"CognitoIdentity", "FLOCI_SERVICES_COGNITOIDENTITY_ENABLED", WithCognitoIdentityConfig(CognitoIdentityConfig{Enabled: false}), func(c *FlociContainer) bool { return c.cognitoIdentityConfig.Enabled }},
		{"Comprehend", "FLOCI_SERVICES_COMPREHEND_ENABLED", WithComprehendConfig(ComprehendConfig{Enabled: false}), func(c *FlociContainer) bool { return c.comprehendConfig.Enabled }},
		{"ConfigService", "FLOCI_SERVICES_CONFIGSERVICE_ENABLED", WithConfigServiceConfig(ConfigServiceConfig{Enabled: false}), func(c *FlociContainer) bool { return c.configServiceConfig.Enabled }},
		{"Connect", "FLOCI_SERVICES_CONNECT_ENABLED", WithConnectConfig(ConnectConfig{Enabled: false}), func(c *FlociContainer) bool { return c.connectConfig.Enabled }},
		{"ControlCatalog", "FLOCI_SERVICES_CONTROLCATALOG_ENABLED", WithControlCatalogConfig(ControlCatalogConfig{Enabled: false}), func(c *FlociContainer) bool { return c.controlCatalogConfig.Enabled }},
		{"DataSync", "FLOCI_SERVICES_DATASYNC_ENABLED", WithDataSyncConfig(DataSyncConfig{Enabled: false}), func(c *FlociContainer) bool { return c.dataSyncConfig.Enabled }},
		{"Detective", "FLOCI_SERVICES_DETECTIVE_ENABLED", WithDetectiveConfig(DetectiveConfig{Enabled: false}), func(c *FlociContainer) bool { return c.detectiveConfig.Enabled }},
		{"Dlm", "FLOCI_SERVICES_DLM_ENABLED", WithDlmConfig(DlmConfig{Enabled: false}), func(c *FlociContainer) bool { return c.dlmConfig.Enabled }},
		{"Dms", "FLOCI_SERVICES_DMS_ENABLED", WithDmsConfig(DmsConfig{Enabled: false}), func(c *FlociContainer) bool { return c.dmsConfig.Enabled }},
		{"Ec2InstanceConnect", "FLOCI_SERVICES_EC2INSTANCECONNECT_ENABLED", WithEc2InstanceConnectConfig(Ec2InstanceConnectConfig{Enabled: false}), func(c *FlociContainer) bool { return c.ec2InstanceConnectConfig.Enabled }},
		{"Efs", "FLOCI_SERVICES_EFS_ENABLED", WithEfsConfig(EfsConfig{Enabled: false}), func(c *FlociContainer) bool { return c.efsConfig.Enabled }},
		{"ElasticBeanstalk", "FLOCI_SERVICES_ELASTICBEANSTALK_ENABLED", WithElasticBeanstalkConfig(ElasticBeanstalkConfig{Enabled: false}), func(c *FlociContainer) bool { return c.elasticBeanstalkConfig.Enabled }},
		{"EventBridgeV2", "FLOCI_SERVICES_EVENTBRIDGEV2_ENABLED", WithEventBridgeV2Config(EventBridgeV2Config{Enabled: false}), func(c *FlociContainer) bool { return c.eventBridgeV2Config.Enabled }},
		{"Fis", "FLOCI_SERVICES_FIS_ENABLED", WithFisConfig(FisConfig{Enabled: false}), func(c *FlociContainer) bool { return c.fisConfig.Enabled }},
		{"GlobalAccelerator", "FLOCI_SERVICES_GLOBALACCELERATOR_ENABLED", WithGlobalAcceleratorConfig(GlobalAcceleratorConfig{Enabled: false}), func(c *FlociContainer) bool { return c.globalAcceleratorConfig.Enabled }},
		{"GuardDuty", "FLOCI_SERVICES_GUARDDUTY_ENABLED", WithGuardDutyConfig(GuardDutyConfig{Enabled: false}), func(c *FlociContainer) bool { return c.guardDutyConfig.Enabled }},
		{"Inspector2", "FLOCI_SERVICES_INSPECTOR2_ENABLED", WithInspector2Config(Inspector2Config{Enabled: false}), func(c *FlociContainer) bool { return c.inspector2Config.Enabled }},
		{"IotData", "FLOCI_SERVICES_IOTDATA_ENABLED", WithIotDataConfig(IotDataConfig{Enabled: false}), func(c *FlociContainer) bool { return c.iotDataConfig.Enabled }},
		{"LakeFormation", "FLOCI_SERVICES_LAKEFORMATION_ENABLED", WithLakeFormationConfig(LakeFormationConfig{Enabled: false}), func(c *FlociContainer) bool { return c.lakeFormationConfig.Enabled }},
		{"Lightsail", "FLOCI_SERVICES_LIGHTSAIL_ENABLED", WithLightsailConfig(LightsailConfig{Enabled: false}), func(c *FlociContainer) bool { return c.lightsailConfig.Enabled }},
		{"Macie2", "FLOCI_SERVICES_MACIE2_ENABLED", WithMacie2Config(Macie2Config{Enabled: false}), func(c *FlociContainer) bool { return c.macie2Config.Enabled }},
		{"Marketplace", "FLOCI_SERVICES_MARKETPLACE_ENABLED", WithMarketplaceConfig(MarketplaceConfig{Enabled: false}), func(c *FlociContainer) bool { return c.marketplaceConfig.Enabled }},
		{"NetworkFirewall", "FLOCI_SERVICES_NETWORKFIREWALL_ENABLED", WithNetworkFirewallConfig(NetworkFirewallConfig{Enabled: false}), func(c *FlociContainer) bool { return c.networkFirewallConfig.Enabled }},
		{"Oam", "FLOCI_SERVICES_OAM_ENABLED", WithOamConfig(OamConfig{Enabled: false}), func(c *FlociContainer) bool { return c.oamConfig.Enabled }},
		{"PaymentCryptography", "FLOCI_SERVICES_PAYMENTCRYPTOGRAPHY_ENABLED", WithPaymentCryptographyConfig(PaymentCryptographyConfig{Enabled: false}), func(c *FlociContainer) bool { return c.paymentCryptographyConfig.Enabled }},
		{"Ram", "FLOCI_SERVICES_RAM_ENABLED", WithRamConfig(RamConfig{Enabled: false}), func(c *FlociContainer) bool { return c.ramConfig.Enabled }},
		{"Rekognition", "FLOCI_SERVICES_REKOGNITION_ENABLED", WithRekognitionConfig(RekognitionConfig{Enabled: false}), func(c *FlociContainer) bool { return c.rekognitionConfig.Enabled }},
		{"ResourceExplorer2", "FLOCI_SERVICES_RESOURCEEXPLORER2_ENABLED", WithResourceExplorer2Config(ResourceExplorer2Config{Enabled: false}), func(c *FlociContainer) bool { return c.resourceExplorer2Config.Enabled }},
		{"ResourceGroups", "FLOCI_SERVICES_RESOURCE_GROUPS_ENABLED", WithResourceGroupsConfig(ResourceGroupsConfig{Enabled: false}), func(c *FlociContainer) bool { return c.resourceGroupsConfig.Enabled }},
		{"Route53Resolver", "FLOCI_SERVICES_ROUTE53RESOLVER_ENABLED", WithRoute53ResolverConfig(Route53ResolverConfig{Enabled: false}), func(c *FlociContainer) bool { return c.route53ResolverConfig.Enabled }},
		{"Rum", "FLOCI_SERVICES_RUM_ENABLED", WithRumConfig(RumConfig{Enabled: false}), func(c *FlociContainer) bool { return c.rumConfig.Enabled }},
		{"S3Tables", "FLOCI_SERVICES_S3TABLES_ENABLED", WithS3TablesConfig(S3TablesConfig{Enabled: false}), func(c *FlociContainer) bool { return c.s3TablesConfig.Enabled }},
		{"S3Vectors", "FLOCI_SERVICES_S3VECTORS_ENABLED", WithS3VectorsConfig(S3VectorsConfig{Enabled: false}), func(c *FlociContainer) bool { return c.s3VectorsConfig.Enabled }},
		{"SecurityHub", "FLOCI_SERVICES_SECURITYHUB_ENABLED", WithSecurityHubConfig(SecurityHubConfig{Enabled: false}), func(c *FlociContainer) bool { return c.securityHubConfig.Enabled }},
		{"ServiceCatalog", "FLOCI_SERVICES_SERVICECATALOG_ENABLED", WithServiceCatalogConfig(ServiceCatalogConfig{Enabled: false}), func(c *FlociContainer) bool { return c.serviceCatalogConfig.Enabled }},
		{"SsoAdmin", "FLOCI_SERVICES_SSOADMIN_ENABLED", WithSsoAdminConfig(SsoAdminConfig{Enabled: false}), func(c *FlociContainer) bool { return c.ssoAdminConfig.Enabled }},
		{"Textract", "FLOCI_SERVICES_TEXTRACT_ENABLED", WithTextractConfig(TextractConfig{Enabled: false}), func(c *FlociContainer) bool { return c.textractConfig.Enabled }},
		{"Transcribe", "FLOCI_SERVICES_TRANSCRIBE_ENABLED", WithTranscribeConfig(TranscribeConfig{Enabled: false}), func(c *FlociContainer) bool { return c.transcribeConfig.Enabled }},
		{"TransferFamily", "FLOCI_SERVICES_TRANSFER_ENABLED", WithTransferFamilyConfig(TransferFamilyConfig{Enabled: false}), func(c *FlociContainer) bool { return c.transferFamilyConfig.Enabled }},
		{"Translate", "FLOCI_SERVICES_TRANSLATE_ENABLED", WithTranslateConfig(TranslateConfig{Enabled: false}), func(c *FlociContainer) bool { return c.translateConfig.Enabled }},
		{"WafV2", "FLOCI_SERVICES_WAFV2_ENABLED", WithWafV2Config(WafV2Config{Enabled: false}), func(c *FlociContainer) bool { return c.wafV2Config.Enabled }},
		{"Xray", "FLOCI_SERVICES_XRAY_ENABLED", WithXrayConfig(XrayConfig{Enabled: false}), func(c *FlociContainer) bool { return c.xrayConfig.Enabled }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := newBuilder()
			if c.envVars[tt.key] != "true" || !tt.stored(c) {
				t.Fatal("default configuration not registered")
			}
			tt.option(c)
			if c.envVars[tt.key] != "false" || tt.stored(c) {
				t.Fatal("option did not update stored/emitted configuration")
			}
			c.applyAllConfigs()
			if c.envVars[tt.key] != "false" {
				t.Fatal("later configuration application lost the caller's switch")
			}
		})
	}
}
