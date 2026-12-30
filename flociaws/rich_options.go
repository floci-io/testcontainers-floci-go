package flociaws

// WithBatchConfig applies BATCH configuration.
func WithBatchConfig(cfg BatchConfig) Option {
	return func(c *FlociContainer) { c.WithBatchConfig(cfg) }
}

// WithCloudFrontConfig applies CLOUDFRONT configuration.
func WithCloudFrontConfig(cfg CloudFrontConfig) Option {
	return func(c *FlociContainer) { c.WithCloudFrontConfig(cfg) }
}

// WithAmazonMqConfig applies AMAZONMQ configuration.
func WithAmazonMqConfig(cfg AmazonMqConfig) Option {
	return func(c *FlociContainer) { c.WithAmazonMqConfig(cfg) }
}

// WithKinesisAnalyticsConfig applies KINESIS_ANALYTICS configuration.
func WithKinesisAnalyticsConfig(cfg KinesisAnalyticsConfig) Option {
	return func(c *FlociContainer) { c.WithKinesisAnalyticsConfig(cfg) }
}

// WithRedshiftServerlessConfig applies REDSHIFT_SERVERLESS configuration.
func WithRedshiftServerlessConfig(cfg RedshiftServerlessConfig) Option {
	return func(c *FlociContainer) { c.WithRedshiftServerlessConfig(cfg) }
}

// WithServiceQuotasConfig applies SERVICEQUOTAS configuration.
func WithServiceQuotasConfig(cfg ServiceQuotasConfig) Option {
	return func(c *FlociContainer) { c.WithServiceQuotasConfig(cfg) }
}

// WithMwaaConfig applies MWAA configuration.
func WithMwaaConfig(cfg MwaaConfig) Option { return func(c *FlociContainer) { c.WithMwaaConfig(cfg) } }

// WithRedshiftConfig applies REDSHIFT configuration.
func WithRedshiftConfig(cfg RedshiftConfig) Option {
	return func(c *FlociContainer) { c.WithRedshiftConfig(cfg) }
}

// WithRedshiftDataConfig applies REDSHIFT_DATA configuration.
func WithRedshiftDataConfig(cfg RedshiftDataConfig) Option {
	return func(c *FlociContainer) { c.WithRedshiftDataConfig(cfg) }
}

// WithBedrockAgentCoreConfig applies BEDROCK_AGENT_CORE configuration.
func WithBedrockAgentCoreConfig(cfg BedrockAgentCoreConfig) Option {
	return func(c *FlociContainer) { c.WithBedrockAgentCoreConfig(cfg) }
}

// WithDocumentDbConfig applies DOCDB configuration.
func WithDocumentDbConfig(cfg DocumentDbConfig) Option {
	return func(c *FlociContainer) { c.WithDocumentDbConfig(cfg) }
}

// WithTimestreamInfluxDbConfig applies TIMESTREAM_INFLUXDB configuration.
func WithTimestreamInfluxDbConfig(cfg TimestreamInfluxDbConfig) Option {
	return func(c *FlociContainer) { c.WithTimestreamInfluxDbConfig(cfg) }
}

// WithPricingConfig applies PRICING configuration.
func WithPricingConfig(cfg PricingConfig) Option {
	return func(c *FlociContainer) { c.WithPricingConfig(cfg) }
}

// WithVerifiedPermissionsConfig applies VERIFIEDPERMISSIONS configuration.
func WithVerifiedPermissionsConfig(cfg VerifiedPermissionsConfig) Option {
	return func(c *FlociContainer) { c.WithVerifiedPermissionsConfig(cfg) }
}

// WithCodePipelineConfig applies CODEPIPELINE configuration.
func WithCodePipelineConfig(cfg CodePipelineConfig) Option {
	return func(c *FlociContainer) { c.WithCodePipelineConfig(cfg) }
}

// WithEmrServerlessConfig applies EMRSERVERLESS configuration.
func WithEmrServerlessConfig(cfg EmrServerlessConfig) Option {
	return func(c *FlociContainer) { c.WithEmrServerlessConfig(cfg) }
}

// WithEmrContainersConfig applies EMRCONTAINERS configuration.
func WithEmrContainersConfig(cfg EmrContainersConfig) Option {
	return func(c *FlociContainer) { c.WithEmrContainersConfig(cfg) }
}

// WithCostExplorerConfig applies CE configuration.
func WithCostExplorerConfig(cfg CostExplorerConfig) Option {
	return func(c *FlociContainer) { c.WithCostExplorerConfig(cfg) }
}

// WithCurConfig applies CUR configuration.
func WithCurConfig(cfg CurConfig) Option { return func(c *FlociContainer) { c.WithCurConfig(cfg) } }

// WithCloudTrailConfig applies CLOUDTRAIL configuration.
func WithCloudTrailConfig(cfg CloudTrailConfig) Option {
	return func(c *FlociContainer) { c.WithCloudTrailConfig(cfg) }
}

// WithOrganizationsConfig applies ORGANIZATIONS configuration.
func WithOrganizationsConfig(cfg OrganizationsConfig) Option {
	return func(c *FlociContainer) { c.WithOrganizationsConfig(cfg) }
}

// WithIdentityStoreConfig applies IDENTITYSTORE configuration.
func WithIdentityStoreConfig(cfg IdentityStoreConfig) Option {
	return func(c *FlociContainer) { c.WithIdentityStoreConfig(cfg) }
}

// WithControlTowerConfig applies CONTROLTOWER configuration.
func WithControlTowerConfig(cfg ControlTowerConfig) Option {
	return func(c *FlociContainer) { c.WithControlTowerConfig(cfg) }
}

// WithMemoryDbConfig applies MEMORYDB configuration.
func WithMemoryDbConfig(cfg MemoryDbConfig) Option {
	return func(c *FlociContainer) { c.WithMemoryDbConfig(cfg) }
}

// WithSwfConfig applies SWF configuration.
func WithSwfConfig(cfg SwfConfig) Option { return func(c *FlociContainer) { c.WithSwfConfig(cfg) } }

// WithCodeArtifactConfig applies CODEARTIFACT configuration.
func WithCodeArtifactConfig(cfg CodeArtifactConfig) Option {
	return func(c *FlociContainer) { c.WithCodeArtifactConfig(cfg) }
}

// WithNeptuneConfig applies NEPTUNE configuration.
func WithNeptuneConfig(cfg NeptuneConfig) Option {
	return func(c *FlociContainer) { c.WithNeptuneConfig(cfg) }
}

// WithSageMakerConfig applies SAGEMAKER configuration.
func WithSageMakerConfig(cfg SageMakerConfig) Option {
	return func(c *FlociContainer) { c.WithSageMakerConfig(cfg) }
}

// WithSignerConfig applies SIGNER configuration.
func WithSignerConfig(cfg SignerConfig) Option {
	return func(c *FlociContainer) { c.WithSignerConfig(cfg) }
}

// WithRdsDataConfig applies RDS_DATA configuration.
func WithRdsDataConfig(cfg RdsDataConfig) Option {
	return func(c *FlociContainer) { c.WithRdsDataConfig(cfg) }
}

// WithEmrConfig applies EMR configuration.
func WithEmrConfig(cfg EmrConfig) Option { return func(c *FlociContainer) { c.WithEmrConfig(cfg) } }

// WithBcmDataExportsConfig applies BCM_DATA_EXPORTS configuration.
func WithBcmDataExportsConfig(cfg BcmDataExportsConfig) Option {
	return func(c *FlociContainer) { c.WithBcmDataExportsConfig(cfg) }
}

// WithQuickSightConfig applies QUICKSIGHT configuration.
func WithQuickSightConfig(cfg QuickSightConfig) Option {
	return func(c *FlociContainer) { c.WithQuickSightConfig(cfg) }
}

// WithCloudMapConfig applies CLOUDMAP configuration.
func WithCloudMapConfig(cfg CloudMapConfig) Option {
	return func(c *FlociContainer) { c.WithCloudMapConfig(cfg) }
}

// WithCloudControlConfig applies CLOUDCONTROL configuration.
func WithCloudControlConfig(cfg CloudControlConfig) Option {
	return func(c *FlociContainer) { c.WithCloudControlConfig(cfg) }
}

// WithDsqlConfig applies DSQL configuration.
func WithDsqlConfig(cfg DsqlConfig) Option { return func(c *FlociContainer) { c.WithDsqlConfig(cfg) } }

// WithElbConfig applies ELB configuration.
func WithElbConfig(cfg ElbConfig) Option { return func(c *FlociContainer) { c.WithElbConfig(cfg) } }

// WithIotConfig applies IOT configuration.
func WithIotConfig(cfg IotConfig) Option { return func(c *FlociContainer) { c.WithIotConfig(cfg) } }

// WithSsoOidcConfig applies SSOOIDC configuration.
func WithSsoOidcConfig(cfg SsoOidcConfig) Option {
	return func(c *FlociContainer) { c.WithSsoOidcConfig(cfg) }
}

// WithBackupConfig applies BACKUP configuration.
func WithBackupConfig(cfg BackupConfig) Option {
	return func(c *FlociContainer) { c.WithBackupConfig(cfg) }
}

// WithAppSyncConfig applies APPSYNC configuration.
func WithAppSyncConfig(cfg AppSyncConfig) Option {
	return func(c *FlociContainer) { c.WithAppSyncConfig(cfg) }
}

// WithRoute53Config applies ROUTE53 configuration.
func WithRoute53Config(cfg Route53Config) Option {
	return func(c *FlociContainer) { c.WithRoute53Config(cfg) }
}

// WithApplicationAutoScalingConfig applies APPLICATIONAUTOSCALING configuration.
func WithApplicationAutoScalingConfig(cfg ApplicationAutoScalingConfig) Option {
	return func(c *FlociContainer) { c.WithApplicationAutoScalingConfig(cfg) }
}
