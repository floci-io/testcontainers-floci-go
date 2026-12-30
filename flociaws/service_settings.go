package flociaws

import (
	"strings"
)

func (c ElbV2Config) applyAdditionalEnvVars(t *FlociContainer) {
	delete(t.envVars, "FLOCI_SERVICES_ELBV2_BACKEND_KEEP_ALIVE")
	if c.Enabled && optionalBool(c.BackendKeepAlive) != "" {
		t.withEnv("FLOCI_SERVICES_ELBV2_BACKEND_KEEP_ALIVE", optionalBool(c.BackendKeepAlive))
	}
	delete(t.envVars, "FLOCI_SERVICES_ELBV2_BACKEND_KEEP_ALIVE_TIMEOUT_SECONDS")
	if c.Enabled && optionalInt(c.BackendKeepAliveTimeoutSeconds) != "" {
		t.withEnv("FLOCI_SERVICES_ELBV2_BACKEND_KEEP_ALIVE_TIMEOUT_SECONDS", optionalInt(c.BackendKeepAliveTimeoutSeconds))
	}
	delete(t.envVars, "FLOCI_SERVICES_ELBV2_ALB_ZONE_RULE")
	if c.Enabled && c.AlbZoneRule != "" {
		t.withEnv("FLOCI_SERVICES_ELBV2_ALB_ZONE_RULE", c.AlbZoneRule)
	}
}

func (c ApiGatewayConfig) applyAdditionalEnvVars(t *FlociContainer) {
	delete(t.envVars, "FLOCI_SERVICES_APIGATEWAY_VTL_MAX_LOOPS")
	if c.Enabled && optionalInt(c.VtlMaxLoops) != "" {
		t.withEnv("FLOCI_SERVICES_APIGATEWAY_VTL_MAX_LOOPS", optionalInt(c.VtlMaxLoops))
	}
	delete(t.envVars, "FLOCI_SERVICES_APIGATEWAY_VTL_MAX_OUTPUT_CHARS")
	if c.Enabled && optionalInt(c.VtlMaxOutputChars) != "" {
		t.withEnv("FLOCI_SERVICES_APIGATEWAY_VTL_MAX_OUTPUT_CHARS", optionalInt(c.VtlMaxOutputChars))
	}
	delete(t.envVars, "FLOCI_SERVICES_APIGATEWAY_VTL_TIMEOUT_MILLIS")
	if c.Enabled && optionalInt64(c.VtlTimeoutMillis) != "" {
		t.withEnv("FLOCI_SERVICES_APIGATEWAY_VTL_TIMEOUT_MILLIS", optionalInt64(c.VtlTimeoutMillis))
	}
}

func (c DynamoDbConfig) applyAdditionalEnvVars(t *FlociContainer) {
	delete(t.envVars, "FLOCI_SERVICES_DYNAMODB_VECTOR_INDEX_ALLOCATION_SECONDS")
	if c.Enabled && optionalInt(c.VectorIndexAllocationSeconds) != "" {
		t.withEnv("FLOCI_SERVICES_DYNAMODB_VECTOR_INDEX_ALLOCATION_SECONDS", optionalInt(c.VectorIndexAllocationSeconds))
	}
	delete(t.envVars, "FLOCI_SERVICES_DYNAMODB_VECTOR_INDEX_BACKFILL_SECONDS")
	if c.Enabled && optionalInt(c.VectorIndexBackfillSeconds) != "" {
		t.withEnv("FLOCI_SERVICES_DYNAMODB_VECTOR_INDEX_BACKFILL_SECONDS", optionalInt(c.VectorIndexBackfillSeconds))
	}
	delete(t.envVars, "FLOCI_SERVICES_DYNAMODB_BACKEND")
	if c.Enabled && c.Backend != "" {
		t.withEnv("FLOCI_SERVICES_DYNAMODB_BACKEND", c.Backend)
	}
	delete(t.envVars, "FLOCI_SERVICES_DYNAMODB_LOCAL_ENDPOINT")
	if c.Enabled && c.LocalEndpoint != "" {
		t.withEnv("FLOCI_SERVICES_DYNAMODB_LOCAL_ENDPOINT", c.LocalEndpoint)
	}
	delete(t.envVars, "FLOCI_SERVICES_DYNAMODB_LOCAL_CONNECT_TIMEOUT_SECONDS")
	if c.Enabled && optionalInt(c.LocalConnectTimeoutSeconds) != "" {
		t.withEnv("FLOCI_SERVICES_DYNAMODB_LOCAL_CONNECT_TIMEOUT_SECONDS", optionalInt(c.LocalConnectTimeoutSeconds))
	}
	delete(t.envVars, "FLOCI_SERVICES_DYNAMODB_LOCAL_REQUEST_TIMEOUT_SECONDS")
	if c.Enabled && optionalInt(c.LocalRequestTimeoutSeconds) != "" {
		t.withEnv("FLOCI_SERVICES_DYNAMODB_LOCAL_REQUEST_TIMEOUT_SECONDS", optionalInt(c.LocalRequestTimeoutSeconds))
	}
	delete(t.envVars, "FLOCI_SERVICES_DYNAMODB_LATEST_RESTORABLE_LAG_SECONDS")
	if c.Enabled && optionalInt(c.LatestRestorableLagSeconds) != "" {
		t.withEnv("FLOCI_SERVICES_DYNAMODB_LATEST_RESTORABLE_LAG_SECONDS", optionalInt(c.LatestRestorableLagSeconds))
	}
	delete(t.envVars, "FLOCI_SERVICES_DYNAMODB_STREAM_SHARD_COUNT")
	if c.Enabled && optionalInt(c.StreamShardCount) != "" {
		t.withEnv("FLOCI_SERVICES_DYNAMODB_STREAM_SHARD_COUNT", optionalInt(c.StreamShardCount))
	}
	delete(t.envVars, "FLOCI_SERVICES_DYNAMODB_STREAM_SHARD_ROLLOVER_SECONDS")
	if c.Enabled && optionalInt64(c.StreamShardRolloverSeconds) != "" {
		t.withEnv("FLOCI_SERVICES_DYNAMODB_STREAM_SHARD_ROLLOVER_SECONDS", optionalInt64(c.StreamShardRolloverSeconds))
	}
	delete(t.envVars, "FLOCI_SERVICES_DYNAMODB_STREAM_ITERATOR_EXPIRY_ENABLED")
	if c.Enabled && optionalBool(c.StreamIteratorExpiryEnabled) != "" {
		t.withEnv("FLOCI_SERVICES_DYNAMODB_STREAM_ITERATOR_EXPIRY_ENABLED", optionalBool(c.StreamIteratorExpiryEnabled))
	}
	delete(t.envVars, "FLOCI_SERVICES_DYNAMODB_STREAM_RETENTION_ENABLED")
	if c.Enabled && optionalBool(c.StreamRetentionEnabled) != "" {
		t.withEnv("FLOCI_SERVICES_DYNAMODB_STREAM_RETENTION_ENABLED", optionalBool(c.StreamRetentionEnabled))
	}
	delete(t.envVars, "FLOCI_SERVICES_DYNAMODB_STREAM_MAX_RECORDS")
	if c.Enabled && optionalInt(c.StreamMaxRecords) != "" {
		t.withEnv("FLOCI_SERVICES_DYNAMODB_STREAM_MAX_RECORDS", optionalInt(c.StreamMaxRecords))
	}
	delete(t.envVars, "FLOCI_SERVICES_DYNAMODB_TRANSACTION_CONFLICTS_ENABLED")
	if c.Enabled && optionalBool(c.TransactionConflictsEnabled) != "" {
		t.withEnv("FLOCI_SERVICES_DYNAMODB_TRANSACTION_CONFLICTS_ENABLED", optionalBool(c.TransactionConflictsEnabled))
	}
	delete(t.envVars, "FLOCI_SERVICES_DYNAMODB_RANDOMIZE_ATTRIBUTE_ORDER")
	if c.Enabled && optionalBool(c.RandomizeAttributeOrder) != "" {
		t.withEnv("FLOCI_SERVICES_DYNAMODB_RANDOMIZE_ATTRIBUTE_ORDER", optionalBool(c.RandomizeAttributeOrder))
	}
}

func (c CloudFormationConfig) applyAdditionalEnvVars(t *FlociContainer) {
	delete(t.envVars, "FLOCI_SERVICES_CLOUDFORMATION_DELETED_STACK_RETENTION_SECONDS")
	if c.Enabled && optionalInt64(c.DeletedStackRetentionSeconds) != "" {
		t.withEnv("FLOCI_SERVICES_CLOUDFORMATION_DELETED_STACK_RETENTION_SECONDS", optionalInt64(c.DeletedStackRetentionSeconds))
	}
	delete(t.envVars, "FLOCI_SERVICES_CLOUDFORMATION_ALLOW_STUB_LAMBDA_CODE")
	if c.Enabled && optionalBool(c.AllowStubLambdaCode) != "" {
		t.withEnv("FLOCI_SERVICES_CLOUDFORMATION_ALLOW_STUB_LAMBDA_CODE", optionalBool(c.AllowStubLambdaCode))
	}
	delete(t.envVars, "FLOCI_SERVICES_CLOUDFORMATION_ALLOW_STUB_UNSUPPORTED_RESOURCE_TYPES")
	if c.Enabled && optionalBool(c.AllowStubUnsupportedResourceTypes) != "" {
		t.withEnv("FLOCI_SERVICES_CLOUDFORMATION_ALLOW_STUB_UNSUPPORTED_RESOURCE_TYPES", optionalBool(c.AllowStubUnsupportedResourceTypes))
	}
}

func (c CloudWatchLogsConfig) applyAdditionalEnvVars(t *FlociContainer) {
	delete(t.envVars, "FLOCI_SERVICES_CLOUDWATCHLOGS_QUERY_COMPLETION_DELAY_MS")
	if c.Enabled && optionalInt64(c.QueryCompletionDelayMs) != "" {
		t.withEnv("FLOCI_SERVICES_CLOUDWATCHLOGS_QUERY_COMPLETION_DELAY_MS", optionalInt64(c.QueryCompletionDelayMs))
	}
	delete(t.envVars, "FLOCI_SERVICES_CLOUDWATCHLOGS_MAX_STORED_EVENTS")
	if c.Enabled && optionalInt(c.MaxStoredEvents) != "" {
		t.withEnv("FLOCI_SERVICES_CLOUDWATCHLOGS_MAX_STORED_EVENTS", optionalInt(c.MaxStoredEvents))
	}
}

func (c SchedulerConfig) applyAdditionalEnvVars(t *FlociContainer) {
	delete(t.envVars, "FLOCI_SERVICES_SCHEDULER_INVOCATION_ENABLED")
	if c.Enabled && optionalBool(c.InvocationEnabled) != "" {
		t.withEnv("FLOCI_SERVICES_SCHEDULER_INVOCATION_ENABLED", optionalBool(c.InvocationEnabled))
	}
	delete(t.envVars, "FLOCI_SERVICES_SCHEDULER_TICK_INTERVAL_SECONDS")
	if c.Enabled && optionalInt64(c.TickIntervalSeconds) != "" {
		t.withEnv("FLOCI_SERVICES_SCHEDULER_TICK_INTERVAL_SECONDS", optionalInt64(c.TickIntervalSeconds))
	}
}

func (c ElastiCacheConfig) applyAdditionalEnvVars(t *FlociContainer) {
	delete(t.envVars, "FLOCI_SERVICES_ELASTICACHE_DEFAULT_MEMCACHED_IMAGE")
	if c.Enabled && c.DefaultMemcachedImage != "" {
		t.withEnv("FLOCI_SERVICES_ELASTICACHE_DEFAULT_MEMCACHED_IMAGE", c.DefaultMemcachedImage)
	}
	delete(t.envVars, "FLOCI_SERVICES_ELASTICACHE_DOCKER_NETWORK")
	if c.Enabled && c.DockerNetwork != "" {
		t.withEnv("FLOCI_SERVICES_ELASTICACHE_DOCKER_NETWORK", c.DockerNetwork)
	}
	delete(t.envVars, "FLOCI_SERVICES_ELASTICACHE_CLUSTER_ANNOUNCE_HOSTNAME")
	if c.Enabled && c.ClusterAnnounceHostname != "" {
		t.withEnv("FLOCI_SERVICES_ELASTICACHE_CLUSTER_ANNOUNCE_HOSTNAME", c.ClusterAnnounceHostname)
	}
	delete(t.envVars, "FLOCI_SERVICES_ELASTICACHE_SHELL_LESS_BACKEND")
	if c.Enabled && optionalBool(c.ShellLessBackend) != "" {
		t.withEnv("FLOCI_SERVICES_ELASTICACHE_SHELL_LESS_BACKEND", optionalBool(c.ShellLessBackend))
	}
	delete(t.envVars, "FLOCI_SERVICES_ELASTICACHE_SHELL_LESS_BACKEND_DBFILENAME")
	if c.Enabled && c.ShellLessBackendDbfilename != "" {
		t.withEnv("FLOCI_SERVICES_ELASTICACHE_SHELL_LESS_BACKEND_DBFILENAME", c.ShellLessBackendDbfilename)
	}
}

func (c SesConfig) applyAdditionalEnvVars(t *FlociContainer) {
	delete(t.envVars, "FLOCI_SERVICES_SES_SMTP_HOST")
	if c.Enabled && c.SmtpHost != "" {
		t.withEnv("FLOCI_SERVICES_SES_SMTP_HOST", c.SmtpHost)
	}
	delete(t.envVars, "FLOCI_SERVICES_SES_SMTP_PORT")
	if c.Enabled && optionalInt(c.SmtpPort) != "" {
		t.withEnv("FLOCI_SERVICES_SES_SMTP_PORT", optionalInt(c.SmtpPort))
	}
	delete(t.envVars, "FLOCI_SERVICES_SES_SMTP_USER")
	if c.Enabled && c.SmtpUser != "" {
		t.withEnv("FLOCI_SERVICES_SES_SMTP_USER", c.SmtpUser)
	}
	delete(t.envVars, "FLOCI_SERVICES_SES_SMTP_PASS")
	if c.Enabled && c.SmtpPass != "" {
		t.withEnv("FLOCI_SERVICES_SES_SMTP_PASS", c.SmtpPass)
	}
	delete(t.envVars, "FLOCI_SERVICES_SES_SMTP_STARTTLS")
	if c.Enabled && c.SmtpStarttls != "" {
		t.withEnv("FLOCI_SERVICES_SES_SMTP_STARTTLS", c.SmtpStarttls)
	}
}

func (c IamConfig) applyAdditionalEnvVars(t *FlociContainer) {
	delete(t.envVars, "FLOCI_SERVICES_IAM_SEED_DEPLOYER_PRINCIPAL")
	if c.Enabled && optionalBool(c.SeedDeployerPrincipal) != "" {
		t.withEnv("FLOCI_SERVICES_IAM_SEED_DEPLOYER_PRINCIPAL", optionalBool(c.SeedDeployerPrincipal))
	}
	delete(t.envVars, "FLOCI_SERVICES_IAM_ACCOUNT_ALIAS")
	if c.Enabled && c.AccountAlias != "" {
		t.withEnv("FLOCI_SERVICES_IAM_ACCOUNT_ALIAS", c.AccountAlias)
	}
	delete(t.envVars, "FLOCI_SERVICES_IAM_SEED_DEPLOYER_ACCESS_KEY_ID")
	if c.Enabled && c.SeedDeployerAccessKeyId != "" {
		t.withEnv("FLOCI_SERVICES_IAM_SEED_DEPLOYER_ACCESS_KEY_ID", c.SeedDeployerAccessKeyId)
	}
	delete(t.envVars, "FLOCI_SERVICES_IAM_PARTNER_PERMISSION_BOUNDARIES_PATH")
	if c.Enabled && c.PartnerPermissionBoundariesPath != "" {
		t.withEnv("FLOCI_SERVICES_IAM_PARTNER_PERMISSION_BOUNDARIES_PATH", c.PartnerPermissionBoundariesPath)
	}
}

func (c FirehoseConfig) applyAdditionalEnvVars(t *FlociContainer) {
	delete(t.envVars, "FLOCI_SERVICES_FIREHOSE_TICK_INTERVAL_SECONDS")
	if c.Enabled && optionalInt64(c.TickIntervalSeconds) != "" {
		t.withEnv("FLOCI_SERVICES_FIREHOSE_TICK_INTERVAL_SECONDS", optionalInt64(c.TickIntervalSeconds))
	}
	delete(t.envVars, "FLOCI_SERVICES_FIREHOSE_FLUSH_RECORD_COUNT")
	if c.Enabled && optionalInt(c.FlushRecordCount) != "" {
		t.withEnv("FLOCI_SERVICES_FIREHOSE_FLUSH_RECORD_COUNT", optionalInt(c.FlushRecordCount))
	}
	delete(t.envVars, "FLOCI_SERVICES_FIREHOSE_STAGING_BUCKET")
	if c.Enabled && c.StagingBucket != "" {
		t.withEnv("FLOCI_SERVICES_FIREHOSE_STAGING_BUCKET", c.StagingBucket)
	}
}

func (c BedrockRuntimeConfig) applyAdditionalEnvVars(t *FlociContainer) {
	delete(t.envVars, "FLOCI_SERVICES_BEDROCK_RUNTIME_BACKEND")
	if c.Enabled && c.Backend != "" {
		t.withEnv("FLOCI_SERVICES_BEDROCK_RUNTIME_BACKEND", c.Backend)
	}
	delete(t.envVars, "FLOCI_SERVICES_BEDROCK_RUNTIME_PROXY_URL")
	if c.Enabled && c.ProxyUrl != "" {
		t.withEnv("FLOCI_SERVICES_BEDROCK_RUNTIME_PROXY_URL", c.ProxyUrl)
	}
	delete(t.envVars, "FLOCI_SERVICES_BEDROCK_RUNTIME_PROXY_API_KEY")
	if c.Enabled && c.ProxyApiKey != "" {
		t.withEnv("FLOCI_SERVICES_BEDROCK_RUNTIME_PROXY_API_KEY", c.ProxyApiKey)
	}
	delete(t.envVars, "FLOCI_SERVICES_BEDROCK_RUNTIME_PROXY_DEFAULT_MODEL")
	if c.Enabled && c.ProxyDefaultModel != "" {
		t.withEnv("FLOCI_SERVICES_BEDROCK_RUNTIME_PROXY_DEFAULT_MODEL", c.ProxyDefaultModel)
	}
	delete(t.envVars, "FLOCI_SERVICES_BEDROCK_RUNTIME_PROXY_MODEL_MAPPING")
	if c.Enabled && c.ProxyModelMapping != "" {
		t.withEnv("FLOCI_SERVICES_BEDROCK_RUNTIME_PROXY_MODEL_MAPPING", c.ProxyModelMapping)
	}
	delete(t.envVars, "FLOCI_SERVICES_BEDROCK_RUNTIME_PROXY_PASSTHROUGH")
	if c.Enabled && optionalBool(c.ProxyPassthrough) != "" {
		t.withEnv("FLOCI_SERVICES_BEDROCK_RUNTIME_PROXY_PASSTHROUGH", optionalBool(c.ProxyPassthrough))
	}
	delete(t.envVars, "FLOCI_SERVICES_BEDROCK_RUNTIME_PROXY_REQUEST_TIMEOUT_SECONDS")
	if c.Enabled && optionalInt(c.ProxyRequestTimeoutSeconds) != "" {
		t.withEnv("FLOCI_SERVICES_BEDROCK_RUNTIME_PROXY_REQUEST_TIMEOUT_SECONDS", optionalInt(c.ProxyRequestTimeoutSeconds))
	}
	delete(t.envVars, "FLOCI_SERVICES_BEDROCK_RUNTIME_PROXY_ERROR_BODY_TIMEOUT_MILLIS")
	if c.Enabled && optionalInt(c.ProxyErrorBodyTimeoutMillis) != "" {
		t.withEnv("FLOCI_SERVICES_BEDROCK_RUNTIME_PROXY_ERROR_BODY_TIMEOUT_MILLIS", optionalInt(c.ProxyErrorBodyTimeoutMillis))
	}
}

func (c CodeBuildConfig) applyAdditionalEnvVars(t *FlociContainer) {
	delete(t.envVars, "FLOCI_SERVICES_CODEBUILD_DOCKER_NETWORK")
	if c.Enabled && c.DockerNetwork != "" {
		t.withEnv("FLOCI_SERVICES_CODEBUILD_DOCKER_NETWORK", c.DockerNetwork)
	}
}

func (c SecretsManagerConfig) applyAdditionalEnvVars(t *FlociContainer) {
	delete(t.envVars, "FLOCI_SERVICES_SECRETSMANAGER_SCHEDULED_ROTATION_ENABLED")
	if c.Enabled && optionalBool(c.ScheduledRotationEnabled) != "" {
		t.withEnv("FLOCI_SERVICES_SECRETSMANAGER_SCHEDULED_ROTATION_ENABLED", optionalBool(c.ScheduledRotationEnabled))
	}
	delete(t.envVars, "FLOCI_SERVICES_SECRETSMANAGER_ROTATION_TICK_SECONDS")
	if c.Enabled && optionalInt64(c.RotationTickSeconds) != "" {
		t.withEnv("FLOCI_SERVICES_SECRETSMANAGER_ROTATION_TICK_SECONDS", optionalInt64(c.RotationTickSeconds))
	}
}

func (c EcrConfig) applyAdditionalEnvVars(t *FlociContainer) {
	delete(t.envVars, "FLOCI_SERVICES_ECR_REGISTRY_CONTAINER_NAME")
	if c.Enabled && c.RegistryContainerName != "" {
		t.withEnv("FLOCI_SERVICES_ECR_REGISTRY_CONTAINER_NAME", c.RegistryContainerName)
	}
	delete(t.envVars, "FLOCI_SERVICES_ECR_TLS_ENABLED")
	if c.Enabled && optionalBool(c.TlsEnabled) != "" {
		t.withEnv("FLOCI_SERVICES_ECR_TLS_ENABLED", optionalBool(c.TlsEnabled))
	}
	delete(t.envVars, "FLOCI_SERVICES_ECR_URI_STYLE")
	if c.Enabled && c.UriStyle != "" {
		t.withEnv("FLOCI_SERVICES_ECR_URI_STYLE", c.UriStyle)
	}
	delete(t.envVars, "FLOCI_SERVICES_ECR_DOCKER_NETWORK")
	if c.Enabled && c.DockerNetwork != "" {
		t.withEnv("FLOCI_SERVICES_ECR_DOCKER_NETWORK", c.DockerNetwork)
	}
	delete(t.envVars, "FLOCI_SERVICES_ECR_TLS_URI")
	if c.Enabled && optionalBool(c.TlsUri) != "" {
		t.withEnv("FLOCI_SERVICES_ECR_TLS_URI", optionalBool(c.TlsUri))
	}
	delete(t.envVars, "FLOCI_SERVICES_ECR_PREFER_LOCAL_IMAGES")
	if c.Enabled && optionalBool(c.PreferLocalImages) != "" {
		t.withEnv("FLOCI_SERVICES_ECR_PREFER_LOCAL_IMAGES", optionalBool(c.PreferLocalImages))
	}
	delete(t.envVars, "FLOCI_SERVICES_ECR_LIFECYCLE_SWEEP_ENABLED")
	if c.Enabled && optionalBool(c.LifecycleSweepEnabled) != "" {
		t.withEnv("FLOCI_SERVICES_ECR_LIFECYCLE_SWEEP_ENABLED", optionalBool(c.LifecycleSweepEnabled))
	}
	delete(t.envVars, "FLOCI_SERVICES_ECR_LIFECYCLE_SWEEP_INTERVAL_SECONDS")
	if c.Enabled && optionalInt64(c.LifecycleSweepIntervalSeconds) != "" {
		t.withEnv("FLOCI_SERVICES_ECR_LIFECYCLE_SWEEP_INTERVAL_SECONDS", optionalInt64(c.LifecycleSweepIntervalSeconds))
	}
}

func (c EksConfig) applyAdditionalEnvVars(t *FlociContainer) {
	delete(t.envVars, "FLOCI_SERVICES_EKS_DOCKER_NETWORK")
	if c.Enabled && c.DockerNetwork != "" {
		t.withEnv("FLOCI_SERVICES_EKS_DOCKER_NETWORK", c.DockerNetwork)
	}
	delete(t.envVars, "FLOCI_SERVICES_EKS_ENDPOINT_MODE")
	if c.Enabled && c.EndpointMode != "" {
		t.withEnv("FLOCI_SERVICES_EKS_ENDPOINT_MODE", c.EndpointMode)
	}
	delete(t.envVars, "FLOCI_SERVICES_EKS_IAM_AUTH_WEBHOOK")
	if c.Enabled && optionalBool(c.IamAuthWebhook) != "" {
		t.withEnv("FLOCI_SERVICES_EKS_IAM_AUTH_WEBHOOK", optionalBool(c.IamAuthWebhook))
	}
	delete(t.envVars, "FLOCI_SERVICES_EKS_ECR_REGISTRY_MIRROR")
	if c.Enabled && optionalBool(c.EcrRegistryMirror) != "" {
		t.withEnv("FLOCI_SERVICES_EKS_ECR_REGISTRY_MIRROR", optionalBool(c.EcrRegistryMirror))
	}
	delete(t.envVars, "FLOCI_SERVICES_EKS_DISABLE_CNI")
	if c.Enabled && optionalBool(c.DisableCni) != "" {
		t.withEnv("FLOCI_SERVICES_EKS_DISABLE_CNI", optionalBool(c.DisableCni))
	}
	delete(t.envVars, "FLOCI_SERVICES_EKS_DEFAULT_STORAGE_CLASS")
	if c.Enabled && optionalBool(c.DefaultStorageClass) != "" {
		t.withEnv("FLOCI_SERVICES_EKS_DEFAULT_STORAGE_CLASS", optionalBool(c.DefaultStorageClass))
	}
	delete(t.envVars, "FLOCI_SERVICES_EKS_MAX_MEMORY_MIB")
	if c.Enabled && optionalInt(c.MaxMemoryMib) != "" {
		t.withEnv("FLOCI_SERVICES_EKS_MAX_MEMORY_MIB", optionalInt(c.MaxMemoryMib))
	}
	delete(t.envVars, "FLOCI_SERVICES_EKS_MAX_VCPUS")
	if c.Enabled && optionalInt(c.MaxVcpus) != "" {
		t.withEnv("FLOCI_SERVICES_EKS_MAX_VCPUS", optionalInt(c.MaxVcpus))
	}
	delete(t.envVars, "FLOCI_SERVICES_EKS_IMAGE_TEMPLATE")
	if c.Enabled && c.ImageTemplate != "" {
		t.withEnv("FLOCI_SERVICES_EKS_IMAGE_TEMPLATE", c.ImageTemplate)
	}
	delete(t.envVars, "FLOCI_SERVICES_EKS_IMDS")
	if c.Enabled && optionalBool(c.Imds) != "" {
		t.withEnv("FLOCI_SERVICES_EKS_IMDS", optionalBool(c.Imds))
	}
	delete(t.envVars, "FLOCI_SERVICES_EKS_IMDS_POD_NETWORK")
	if c.Enabled && optionalBool(c.ImdsPodNetwork) != "" {
		t.withEnv("FLOCI_SERVICES_EKS_IMDS_POD_NETWORK", optionalBool(c.ImdsPodNetwork))
	}
	delete(t.envVars, "FLOCI_SERVICES_EKS_IRSA_SIGNING_KEY")
	if c.Enabled && optionalBool(c.IrsaSigningKey) != "" {
		t.withEnv("FLOCI_SERVICES_EKS_IRSA_SIGNING_KEY", optionalBool(c.IrsaSigningKey))
	}
	delete(t.envVars, "FLOCI_SERVICES_EKS_POD_IDENTITY_WEBHOOK")
	if c.Enabled && optionalBool(c.PodIdentityWebhook) != "" {
		t.withEnv("FLOCI_SERVICES_EKS_POD_IDENTITY_WEBHOOK", optionalBool(c.PodIdentityWebhook))
	}
	delete(t.envVars, "FLOCI_SERVICES_EKS_EMBEDDED_DNS")
	if c.Enabled && optionalBool(c.EmbeddedDns) != "" {
		t.withEnv("FLOCI_SERVICES_EKS_EMBEDDED_DNS", optionalBool(c.EmbeddedDns))
	}
	delete(t.envVars, "FLOCI_SERVICES_EKS_VPC_ROUTE_PROGRAMMING")
	if c.Enabled && optionalBool(c.VpcRouteProgramming) != "" {
		t.withEnv("FLOCI_SERVICES_EKS_VPC_ROUTE_PROGRAMMING", optionalBool(c.VpcRouteProgramming))
	}
	delete(t.envVars, "FLOCI_SERVICES_EKS_NODE_INSTANCE_TYPE")
	if c.Enabled && c.NodeInstanceType != "" {
		t.withEnv("FLOCI_SERVICES_EKS_NODE_INSTANCE_TYPE", c.NodeInstanceType)
	}
	delete(t.envVars, "FLOCI_SERVICES_EKS_ENDPOINT_HOST")
	if c.Enabled && c.EndpointHost != "" {
		t.withEnv("FLOCI_SERVICES_EKS_ENDPOINT_HOST", c.EndpointHost)
	}
	delete(t.envVars, "FLOCI_SERVICES_EKS_BLOCK_STORAGE_PROVISIONER_IMAGE")
	if c.Enabled && c.BlockStorageProvisionerImage != "" {
		t.withEnv("FLOCI_SERVICES_EKS_BLOCK_STORAGE_PROVISIONER_IMAGE", c.BlockStorageProvisionerImage)
	}
	delete(t.envVars, "FLOCI_SERVICES_EKS_BLOCK_STORAGE_HELPER_IMAGE")
	if c.Enabled && c.BlockStorageHelperImage != "" {
		t.withEnv("FLOCI_SERVICES_EKS_BLOCK_STORAGE_HELPER_IMAGE", c.BlockStorageHelperImage)
	}
	delete(t.envVars, "FLOCI_SERVICES_EKS_VPC_POD_NETWORK")
	if c.Enabled && optionalBool(c.VpcPodNetwork) != "" {
		t.withEnv("FLOCI_SERVICES_EKS_VPC_POD_NETWORK", optionalBool(c.VpcPodNetwork))
	}
	delete(t.envVars, "FLOCI_SERVICES_EKS_VPC_POD_PREFIXES")
	if c.Enabled && optionalInt(c.VpcPodPrefixes) != "" {
		t.withEnv("FLOCI_SERVICES_EKS_VPC_POD_PREFIXES", optionalInt(c.VpcPodPrefixes))
	}
}

func (c Ec2Config) applyAdditionalEnvVars(t *FlociContainer) {
	delete(t.envVars, "FLOCI_SERVICES_EC2_SSH_PORT_RANGE_START")
	if c.Enabled && optionalInt(c.SshPortRangeStart) != "" {
		t.withEnv("FLOCI_SERVICES_EC2_SSH_PORT_RANGE_START", optionalInt(c.SshPortRangeStart))
	}
	delete(t.envVars, "FLOCI_SERVICES_EC2_SSH_PORT_RANGE_END")
	if c.Enabled && optionalInt(c.SshPortRangeEnd) != "" {
		t.withEnv("FLOCI_SERVICES_EC2_SSH_PORT_RANGE_END", optionalInt(c.SshPortRangeEnd))
	}
	delete(t.envVars, "FLOCI_SERVICES_EC2_PUBLISH_SECURITY_GROUP_PORTS")
	if c.Enabled && optionalBool(c.PublishSecurityGroupPorts) != "" {
		t.withEnv("FLOCI_SERVICES_EC2_PUBLISH_SECURITY_GROUP_PORTS", optionalBool(c.PublishSecurityGroupPorts))
	}
	delete(t.envVars, "FLOCI_SERVICES_EC2_APP_PORT_RANGE_START")
	if c.Enabled && optionalInt(c.AppPortRangeStart) != "" {
		t.withEnv("FLOCI_SERVICES_EC2_APP_PORT_RANGE_START", optionalInt(c.AppPortRangeStart))
	}
	delete(t.envVars, "FLOCI_SERVICES_EC2_MAX_PUBLISHED_PORTS_PER_INSTANCE")
	if c.Enabled && optionalInt(c.MaxPublishedPortsPerInstance) != "" {
		t.withEnv("FLOCI_SERVICES_EC2_MAX_PUBLISHED_PORTS_PER_INSTANCE", optionalInt(c.MaxPublishedPortsPerInstance))
	}
	delete(t.envVars, "FLOCI_SERVICES_EC2_SOCAT_IMAGE")
	if c.Enabled && c.SocatImage != "" {
		t.withEnv("FLOCI_SERVICES_EC2_SOCAT_IMAGE", c.SocatImage)
	}
	delete(t.envVars, "FLOCI_SERVICES_EC2_AWS_FAITHFUL_PRIVATE_IP")
	if c.Enabled && optionalBool(c.AwsFaithfulPrivateIp) != "" {
		t.withEnv("FLOCI_SERVICES_EC2_AWS_FAITHFUL_PRIVATE_IP", optionalBool(c.AwsFaithfulPrivateIp))
	}
	delete(t.envVars, "FLOCI_SERVICES_EC2_CONTAINER_IPS_ROUTABLE")
	if c.Enabled && optionalBool(c.ContainerIpsRoutable) != "" {
		t.withEnv("FLOCI_SERVICES_EC2_CONTAINER_IPS_ROUTABLE", optionalBool(c.ContainerIpsRoutable))
	}
	delete(t.envVars, "FLOCI_SERVICES_EC2_IMAGE_CATALOG_PATH")
	if c.Enabled && c.ImageCatalogFile != "" {
		t.withEnv("FLOCI_SERVICES_EC2_IMAGE_CATALOG_PATH", c.ImageCatalogFile)
	}
	delete(t.envVars, "FLOCI_SERVICES_EC2_RECONCILE_CONTAINERS_ON_STARTUP")
	if c.Enabled && optionalBool(c.ReconcileContainersOnStartup) != "" {
		t.withEnv("FLOCI_SERVICES_EC2_RECONCILE_CONTAINERS_ON_STARTUP", optionalBool(c.ReconcileContainersOnStartup))
	}
	delete(t.envVars, "FLOCI_SERVICES_EC2_VOLUME_BLOCK_DEVICES")
	if c.Enabled && optionalBool(c.VolumeBlockDevices) != "" {
		t.withEnv("FLOCI_SERVICES_EC2_VOLUME_BLOCK_DEVICES", optionalBool(c.VolumeBlockDevices))
	}
	delete(t.envVars, "FLOCI_SERVICES_EC2_VOLUME_HELPER_IMAGE")
	if c.Enabled && c.VolumeHelperImage != "" {
		t.withEnv("FLOCI_SERVICES_EC2_VOLUME_HELPER_IMAGE", c.VolumeHelperImage)
	}
	delete(t.envVars, "FLOCI_SERVICES_EC2_INSTANCE_RESOURCE_LIMITS")
	if c.Enabled && optionalBool(c.InstanceResourceLimits) != "" {
		t.withEnv("FLOCI_SERVICES_EC2_INSTANCE_RESOURCE_LIMITS", optionalBool(c.InstanceResourceLimits))
	}
	delete(t.envVars, "FLOCI_SERVICES_EC2_VPC_NETWORKS_ENABLED")
	if c.Enabled && optionalBool(c.VpcNetworksEnabled) != "" {
		t.withEnv("FLOCI_SERVICES_EC2_VPC_NETWORKS_ENABLED", optionalBool(c.VpcNetworksEnabled))
	}
	delete(t.envVars, "FLOCI_SERVICES_EC2_VPC_NETWORKS_FALLBACK_POOL")
	if c.Enabled && c.VpcNetworksFallbackPool != "" {
		t.withEnv("FLOCI_SERVICES_EC2_VPC_NETWORKS_FALLBACK_POOL", c.VpcNetworksFallbackPool)
	}
	delete(t.envVars, "FLOCI_SERVICES_EC2_VPC_NETWORKS_FALLBACK_PREFIX_LENGTH")
	if c.Enabled && optionalInt(c.VpcNetworksFallbackPrefixLength) != "" {
		t.withEnv("FLOCI_SERVICES_EC2_VPC_NETWORKS_FALLBACK_PREFIX_LENGTH", optionalInt(c.VpcNetworksFallbackPrefixLength))
	}
	delete(t.envVars, "FLOCI_SERVICES_EC2_VPC_NETWORKS_RECONCILE_ON_STARTUP")
	if c.Enabled && optionalBool(c.VpcNetworksReconcileOnStartup) != "" {
		t.withEnv("FLOCI_SERVICES_EC2_VPC_NETWORKS_RECONCILE_ON_STARTUP", optionalBool(c.VpcNetworksReconcileOnStartup))
	}
	delete(t.envVars, "FLOCI_SERVICES_EC2_VPC_NETWORKS_DRIVER")
	if c.Enabled && c.VpcNetworksDriver != "" {
		t.withEnv("FLOCI_SERVICES_EC2_VPC_NETWORKS_DRIVER", c.VpcNetworksDriver)
	}
	delete(t.envVars, "FLOCI_SERVICES_EC2_MANAGED_PREFIX_LIST_CATALOG_PATH")
	if c.Enabled && c.ManagedPrefixListCatalogPath != "" {
		t.withEnv("FLOCI_SERVICES_EC2_MANAGED_PREFIX_LIST_CATALOG_PATH", c.ManagedPrefixListCatalogPath)
	}
	delete(t.envVars, "FLOCI_SERVICES_EC2_ENFORCE_VCPU_QUOTAS")
	if c.Enabled && optionalBool(c.EnforceVcpuQuotas) != "" {
		t.withEnv("FLOCI_SERVICES_EC2_ENFORCE_VCPU_QUOTAS", optionalBool(c.EnforceVcpuQuotas))
	}
	delete(t.envVars, "FLOCI_SERVICES_EC2_PUBLIC_IP_FROM_SERVICE_NETWORK")
	if c.Enabled && optionalBool(c.PublicIpFromServiceNetwork) != "" {
		t.withEnv("FLOCI_SERVICES_EC2_PUBLIC_IP_FROM_SERVICE_NETWORK", optionalBool(c.PublicIpFromServiceNetwork))
	}
	delete(t.envVars, "FLOCI_SERVICES_EC2_MOCK_PUBLIC_ADDRESS")
	if c.Enabled && c.MockPublicAddress != "" {
		t.withEnv("FLOCI_SERVICES_EC2_MOCK_PUBLIC_ADDRESS", c.MockPublicAddress)
	}
}

func (c CognitoConfig) applyAdditionalEnvVars(t *FlociContainer) {
	delete(t.envVars, "FLOCI_SERVICES_COGNITO_ENFORCE_TOKEN_VALIDITY_LIMITS")
	if c.Enabled && optionalBool(c.EnforceTokenValidityLimits) != "" {
		t.withEnv("FLOCI_SERVICES_COGNITO_ENFORCE_TOKEN_VALIDITY_LIMITS", optionalBool(c.EnforceTokenValidityLimits))
	}
	delete(t.envVars, "FLOCI_SERVICES_COGNITO_GOOGLE_ISSUER")
	if c.Enabled && c.GoogleIssuer != "" {
		t.withEnv("FLOCI_SERVICES_COGNITO_GOOGLE_ISSUER", c.GoogleIssuer)
	}
}

func (c StepFunctionsConfig) applyAdditionalEnvVars(t *FlociContainer) {
	delete(t.envVars, "FLOCI_SERVICES_STEPFUNCTIONS_ALLOW_PLAINTEXT_HTTP")
	if c.Enabled && optionalBool(c.AllowPlaintextHttp) != "" {
		t.withEnv("FLOCI_SERVICES_STEPFUNCTIONS_ALLOW_PLAINTEXT_HTTP", optionalBool(c.AllowPlaintextHttp))
	}
	delete(t.envVars, "FLOCI_SERVICES_STEPFUNCTIONS_MOCK_CONFIG_FILE")
	if c.Enabled && c.MockConfigFile != "" {
		t.withEnv("FLOCI_SERVICES_STEPFUNCTIONS_MOCK_CONFIG_FILE", c.MockConfigFile)
	}
	delete(t.envVars, "FLOCI_SERVICES_STEPFUNCTIONS_MAX_WAIT_SECONDS")
	if c.Enabled && optionalInt(c.MaxWaitSeconds) != "" {
		t.withEnv("FLOCI_SERVICES_STEPFUNCTIONS_MAX_WAIT_SECONDS", optionalInt(c.MaxWaitSeconds))
	}
}

func (c RdsConfig) applyAdditionalEnvVars(t *FlociContainer) {
	delete(t.envVars, "FLOCI_SERVICES_RDS_MOCK")
	if c.Enabled && optionalBool(c.Mock) != "" {
		t.withEnv("FLOCI_SERVICES_RDS_MOCK", optionalBool(c.Mock))
	}
	delete(t.envVars, "FLOCI_SERVICES_RDS_DOCKER_NETWORK")
	if c.Enabled && c.DockerNetwork != "" {
		t.withEnv("FLOCI_SERVICES_RDS_DOCKER_NETWORK", c.DockerNetwork)
	}
	delete(t.envVars, "FLOCI_SERVICES_RDS_DEFAULT_SQL_SERVER_IMAGE")
	if c.Enabled && c.DefaultSqlServerImage != "" {
		t.withEnv("FLOCI_SERVICES_RDS_DEFAULT_SQL_SERVER_IMAGE", c.DefaultSqlServerImage)
	}
	delete(t.envVars, "FLOCI_SERVICES_RDS_IAM_TOKEN_ENDPOINT_BINDING")
	if c.Enabled && optionalBool(c.IamTokenEndpointBinding) != "" {
		t.withEnv("FLOCI_SERVICES_RDS_IAM_TOKEN_ENDPOINT_BINDING", optionalBool(c.IamTokenEndpointBinding))
	}
	delete(t.envVars, "FLOCI_SERVICES_RDS_PROXY_HANDSHAKE_TIMEOUT_MILLIS")
	if c.Enabled && optionalInt(c.ProxyHandshakeTimeoutMillis) != "" {
		t.withEnv("FLOCI_SERVICES_RDS_PROXY_HANDSHAKE_TIMEOUT_MILLIS", optionalInt(c.ProxyHandshakeTimeoutMillis))
	}
	delete(t.envVars, "FLOCI_SERVICES_RDS_PROXY_BACKEND_CONNECT_TIMEOUT_MILLIS")
	if c.Enabled && optionalInt(c.ProxyBackendConnectTimeoutMillis) != "" {
		t.withEnv("FLOCI_SERVICES_RDS_PROXY_BACKEND_CONNECT_TIMEOUT_MILLIS", optionalInt(c.ProxyBackendConnectTimeoutMillis))
	}
	delete(t.envVars, "FLOCI_SERVICES_RDS_PROXY_MAX_CONNECTIONS")
	if c.Enabled && optionalInt(c.ProxyMaxConnections) != "" {
		t.withEnv("FLOCI_SERVICES_RDS_PROXY_MAX_CONNECTIONS", optionalInt(c.ProxyMaxConnections))
	}
	delete(t.envVars, "FLOCI_SERVICES_RDS_AURORA_AUTO_PAUSE_ENABLED")
	if c.Enabled && optionalBool(c.AuroraAutoPauseEnabled) != "" {
		t.withEnv("FLOCI_SERVICES_RDS_AURORA_AUTO_PAUSE_ENABLED", optionalBool(c.AuroraAutoPauseEnabled))
	}
	delete(t.envVars, "FLOCI_SERVICES_RDS_AURORA_RESUME_DELAY_MILLIS")
	if c.Enabled && optionalInt(c.AuroraResumeDelayMillis) != "" {
		t.withEnv("FLOCI_SERVICES_RDS_AURORA_RESUME_DELAY_MILLIS", optionalInt(c.AuroraResumeDelayMillis))
	}
	delete(t.envVars, "FLOCI_SERVICES_RDS_EXPORT_STAGING_BUCKET")
	if c.Enabled && c.ExportStagingBucket != "" {
		t.withEnv("FLOCI_SERVICES_RDS_EXPORT_STAGING_BUCKET", c.ExportStagingBucket)
	}
	delete(t.envVars, "FLOCI_SERVICES_RDS_ADVERTISE_REQUESTED_PORT")
	if c.Enabled && optionalBool(c.AdvertiseRequestedPort) != "" {
		t.withEnv("FLOCI_SERVICES_RDS_ADVERTISE_REQUESTED_PORT", optionalBool(c.AdvertiseRequestedPort))
	}
	delete(t.envVars, "FLOCI_SERVICES_RDS_ENDPOINTS_IN_VPC")
	if c.Enabled && optionalBool(c.EndpointsInVpc) != "" {
		t.withEnv("FLOCI_SERVICES_RDS_ENDPOINTS_IN_VPC", optionalBool(c.EndpointsInVpc))
	}
}

func (c S3Config) applyAdditionalEnvVars(t *FlociContainer) {
	delete(t.envVars, "FLOCI_SERVICES_S3_ENFORCE_AUTH")
	if c.Enabled && optionalBool(c.EnforceAuth) != "" {
		t.withEnv("FLOCI_SERVICES_S3_ENFORCE_AUTH", optionalBool(c.EnforceAuth))
	}
	delete(t.envVars, "FLOCI_SERVICES_S3_GLOBAL_BUCKET_NAMESPACE")
	if c.Enabled && optionalBool(c.GlobalBucketNamespace) != "" {
		t.withEnv("FLOCI_SERVICES_S3_GLOBAL_BUCKET_NAMESPACE", optionalBool(c.GlobalBucketNamespace))
	}
	delete(t.envVars, "FLOCI_SERVICES_S3_LIFECYCLE_SWEEP_ENABLED")
	if c.Enabled && optionalBool(c.LifecycleSweepEnabled) != "" {
		t.withEnv("FLOCI_SERVICES_S3_LIFECYCLE_SWEEP_ENABLED", optionalBool(c.LifecycleSweepEnabled))
	}
	delete(t.envVars, "FLOCI_SERVICES_S3_LIFECYCLE_SWEEP_INTERVAL_SECONDS")
	if c.Enabled && optionalInt64(c.LifecycleSweepIntervalSeconds) != "" {
		t.withEnv("FLOCI_SERVICES_S3_LIFECYCLE_SWEEP_INTERVAL_SECONDS", optionalInt64(c.LifecycleSweepIntervalSeconds))
	}
	delete(t.envVars, "FLOCI_SERVICES_S3_RESTORE_COMPLETION_DELAY_SECONDS")
	if c.Enabled && optionalInt64(c.RestoreCompletionDelaySeconds) != "" {
		t.withEnv("FLOCI_SERVICES_S3_RESTORE_COMPLETION_DELAY_SECONDS", optionalInt64(c.RestoreCompletionDelaySeconds))
	}
	delete(t.envVars, "FLOCI_SERVICES_S3_REGION_REDIRECT")
	if c.Enabled && optionalBool(c.RegionRedirect) != "" {
		t.withEnv("FLOCI_SERVICES_S3_REGION_REDIRECT", optionalBool(c.RegionRedirect))
	}
}

func (c PipesConfig) applyAdditionalEnvVars(t *FlociContainer) {
	delete(t.envVars, "FLOCI_SERVICES_PIPES_KAFKA_REST_BRIDGE_DEFAULT_IMAGE")
	if c.Enabled && c.KafkaRestBridgeDefaultImage != "" {
		t.withEnv("FLOCI_SERVICES_PIPES_KAFKA_REST_BRIDGE_DEFAULT_IMAGE", c.KafkaRestBridgeDefaultImage)
	}
	delete(t.envVars, "FLOCI_SERVICES_PIPES_KAFKA_REST_BRIDGE_HOST_PORT_BASE")
	if c.Enabled && optionalInt(c.KafkaRestBridgeHostPortBase) != "" {
		t.withEnv("FLOCI_SERVICES_PIPES_KAFKA_REST_BRIDGE_HOST_PORT_BASE", optionalInt(c.KafkaRestBridgeHostPortBase))
	}
}

func (c MskConfig) applyAdditionalEnvVars(t *FlociContainer) {
	delete(t.envVars, "FLOCI_SERVICES_MSK_KAFKA_HOST_PORT_BASE")
	if c.Enabled && optionalInt(c.KafkaHostPortBase) != "" {
		t.withEnv("FLOCI_SERVICES_MSK_KAFKA_HOST_PORT_BASE", optionalInt(c.KafkaHostPortBase))
	}
	delete(t.envVars, "FLOCI_SERVICES_MSK_BOOTSTRAP_HOSTNAME")
	if c.Enabled && c.BootstrapHostname != "" {
		t.withEnv("FLOCI_SERVICES_MSK_BOOTSTRAP_HOSTNAME", c.BootstrapHostname)
	}
	delete(t.envVars, "FLOCI_SERVICES_MSK_SCRAM_RECONCILIATION_INTERVAL_MS")
	if c.Enabled && optionalInt64(c.ScramReconciliationIntervalMs) != "" {
		t.withEnv("FLOCI_SERVICES_MSK_SCRAM_RECONCILIATION_INTERVAL_MS", optionalInt64(c.ScramReconciliationIntervalMs))
	}
}

func (c EcsConfig) applyAdditionalEnvVars(t *FlociContainer) {
	delete(t.envVars, "FLOCI_SERVICES_ECS_DOCKER_NETWORK")
	if c.Enabled && c.DockerNetwork != "" {
		t.withEnv("FLOCI_SERVICES_ECS_DOCKER_NETWORK", c.DockerNetwork)
	}
	delete(t.envVars, "FLOCI_SERVICES_ECS_DEFAULT_MEMORY_MB")
	if c.Enabled && optionalInt(c.DefaultMemoryMb) != "" {
		t.withEnv("FLOCI_SERVICES_ECS_DEFAULT_MEMORY_MB", optionalInt(c.DefaultMemoryMb))
	}
	delete(t.envVars, "FLOCI_SERVICES_ECS_DEFAULT_CPU_UNITS")
	if c.Enabled && optionalInt(c.DefaultCpuUnits) != "" {
		t.withEnv("FLOCI_SERVICES_ECS_DEFAULT_CPU_UNITS", optionalInt(c.DefaultCpuUnits))
	}
	delete(t.envVars, "FLOCI_SERVICES_ECS_PUBLISH_AWSVPC_PORTS_TO_HOST")
	if c.Enabled && optionalBool(c.PublishAwsvpcPortsToHost) != "" {
		t.withEnv("FLOCI_SERVICES_ECS_PUBLISH_AWSVPC_PORTS_TO_HOST", optionalBool(c.PublishAwsvpcPortsToHost))
	}
	delete(t.envVars, "FLOCI_SERVICES_ECS_HOST_VOLUME_ROOTS")
	if c.Enabled && strings.Join(c.HostVolumeRoots, ",") != "" {
		t.withEnv("FLOCI_SERVICES_ECS_HOST_VOLUME_ROOTS", strings.Join(c.HostVolumeRoots, ","))
	}
	if c.Enabled && c.HostVolumeRoots != nil {
		t.withEnv("FLOCI_SERVICES_ECS_HOST_VOLUME_ROOTS", strings.Join(c.HostVolumeRoots, ","))
	}
	delete(t.envVars, "FLOCI_SERVICES_ECS_ALLOW_UNSAFE_HOST_VOLUMES")
	if c.Enabled && optionalBool(c.AllowUnsafeHostVolumes) != "" {
		t.withEnv("FLOCI_SERVICES_ECS_ALLOW_UNSAFE_HOST_VOLUMES", optionalBool(c.AllowUnsafeHostVolumes))
	}
	delete(t.envVars, "FLOCI_SERVICES_ECS_RECONCILE_CONTAINERS_ON_STARTUP")
	if c.Enabled && optionalBool(c.ReconcileContainersOnStartup) != "" {
		t.withEnv("FLOCI_SERVICES_ECS_RECONCILE_CONTAINERS_ON_STARTUP", optionalBool(c.ReconcileContainersOnStartup))
	}
	delete(t.envVars, "FLOCI_SERVICES_ECS_IMAGE_PULL_BEHAVIOR")
	if c.Enabled && c.ImagePullBehavior != "" {
		t.withEnv("FLOCI_SERVICES_ECS_IMAGE_PULL_BEHAVIOR", c.ImagePullBehavior)
	}
	delete(t.envVars, "FLOCI_SERVICES_ECS_TASK_ROLE_CREDENTIALS_ENABLED")
	if c.Enabled && optionalBool(c.TaskRoleCredentialsEnabled) != "" {
		t.withEnv("FLOCI_SERVICES_ECS_TASK_ROLE_CREDENTIALS_ENABLED", optionalBool(c.TaskRoleCredentialsEnabled))
	}
	delete(t.envVars, "FLOCI_SERVICES_ECS_TASK_ROLE_CREDENTIALS_TTL_SECONDS")
	if c.Enabled && optionalInt64(c.TaskRoleCredentialsTtlSeconds) != "" {
		t.withEnv("FLOCI_SERVICES_ECS_TASK_ROLE_CREDENTIALS_TTL_SECONDS", optionalInt64(c.TaskRoleCredentialsTtlSeconds))
	}
	delete(t.envVars, "FLOCI_SERVICES_ECS_TASK_ROLE_CREDENTIALS_PORT")
	if c.Enabled && optionalInt(c.TaskRoleCredentialsPort) != "" {
		t.withEnv("FLOCI_SERVICES_ECS_TASK_ROLE_CREDENTIALS_PORT", optionalInt(c.TaskRoleCredentialsPort))
	}
	delete(t.envVars, "FLOCI_SERVICES_ECS_TASK_ROLE_CREDENTIALS_PROXY_IMAGE")
	if c.Enabled && c.TaskRoleCredentialsProxyImage != "" {
		t.withEnv("FLOCI_SERVICES_ECS_TASK_ROLE_CREDENTIALS_PROXY_IMAGE", c.TaskRoleCredentialsProxyImage)
	}
	delete(t.envVars, "FLOCI_SERVICES_ECS_DYNAMIC_AWSVPC_HOST_PORTS")
	if c.Enabled && optionalBool(c.DynamicAwsvpcHostPorts) != "" {
		t.withEnv("FLOCI_SERVICES_ECS_DYNAMIC_AWSVPC_HOST_PORTS", optionalBool(c.DynamicAwsvpcHostPorts))
	}
	delete(t.envVars, "FLOCI_SERVICES_ECS_HOST_PORT_BIND_ADDRESS")
	if c.Enabled && c.HostPortBindAddress != "" {
		t.withEnv("FLOCI_SERVICES_ECS_HOST_PORT_BIND_ADDRESS", c.HostPortBindAddress)
	}
	delete(t.envVars, "FLOCI_SERVICES_ECS_ALLOW_PRIVILEGED_CONTAINERS")
	if c.Enabled && optionalBool(c.AllowPrivilegedContainers) != "" {
		t.withEnv("FLOCI_SERVICES_ECS_ALLOW_PRIVILEGED_CONTAINERS", optionalBool(c.AllowPrivilegedContainers))
	}
	delete(t.envVars, "FLOCI_SERVICES_ECS_SHARED_TASK_NETWORK")
	if c.Enabled && optionalBool(c.SharedTaskNetwork) != "" {
		t.withEnv("FLOCI_SERVICES_ECS_SHARED_TASK_NETWORK", optionalBool(c.SharedTaskNetwork))
	}
}

func (c KinesisConfig) applyAdditionalEnvVars(t *FlociContainer) {
	delete(t.envVars, "FLOCI_SERVICES_KINESIS_LIST_SHARDS_NEXT_TOKEN_TTL_MILLIS")
	if c.Enabled && optionalInt64(c.ListShardsNextTokenTtlMillis) != "" {
		t.withEnv("FLOCI_SERVICES_KINESIS_LIST_SHARDS_NEXT_TOKEN_TTL_MILLIS", optionalInt64(c.ListShardsNextTokenTtlMillis))
	}
	delete(t.envVars, "FLOCI_SERVICES_KINESIS_CREATING_DELAY_MILLIS")
	if c.Enabled && optionalInt64(c.CreatingDelayMillis) != "" {
		t.withEnv("FLOCI_SERVICES_KINESIS_CREATING_DELAY_MILLIS", optionalInt64(c.CreatingDelayMillis))
	}
	delete(t.envVars, "FLOCI_SERVICES_KINESIS_UPDATING_DELAY_MILLIS")
	if c.Enabled && optionalInt64(c.UpdatingDelayMillis) != "" {
		t.withEnv("FLOCI_SERVICES_KINESIS_UPDATING_DELAY_MILLIS", optionalInt64(c.UpdatingDelayMillis))
	}
}

func (c OpenSearchConfig) applyAdditionalEnvVars(t *FlociContainer) {
	delete(t.envVars, "FLOCI_SERVICES_OPENSEARCH_DATA_VOLUME")
	if c.Enabled && c.DataVolume != "" {
		t.withEnv("FLOCI_SERVICES_OPENSEARCH_DATA_VOLUME", c.DataVolume)
	}
	delete(t.envVars, "FLOCI_SERVICES_OPENSEARCH_DOCKER_NETWORK")
	if c.Enabled && c.DockerNetwork != "" {
		t.withEnv("FLOCI_SERVICES_OPENSEARCH_DOCKER_NETWORK", c.DockerNetwork)
	}
}

func (c GlueConfig) applyAdditionalEnvVars(t *FlociContainer) {
	delete(t.envVars, "FLOCI_SERVICES_GLUE_JOB_RUN_DURATION_SECONDS")
	if c.Enabled && optionalInt(c.JobRunDurationSeconds) != "" {
		t.withEnv("FLOCI_SERVICES_GLUE_JOB_RUN_DURATION_SECONDS", optionalInt(c.JobRunDurationSeconds))
	}
	delete(t.envVars, "FLOCI_SERVICES_GLUE_CRAWLER_RUN_DURATION_SECONDS")
	if c.Enabled && optionalInt(c.CrawlerRunDurationSeconds) != "" {
		t.withEnv("FLOCI_SERVICES_GLUE_CRAWLER_RUN_DURATION_SECONDS", optionalInt(c.CrawlerRunDurationSeconds))
	}
	delete(t.envVars, "FLOCI_SERVICES_GLUE_RUNNER_MODE")
	if c.Enabled && c.RunnerMode != "" {
		t.withEnv("FLOCI_SERVICES_GLUE_RUNNER_MODE", c.RunnerMode)
	}
	delete(t.envVars, "FLOCI_SERVICES_GLUE_IMAGE")
	if c.Enabled && c.Image != "" {
		t.withEnv("FLOCI_SERVICES_GLUE_IMAGE", c.Image)
	}
	delete(t.envVars, "FLOCI_SERVICES_GLUE_DOCKER_NETWORK")
	if c.Enabled && c.DockerNetwork != "" {
		t.withEnv("FLOCI_SERVICES_GLUE_DOCKER_NETWORK", c.DockerNetwork)
	}
}

func (c SqsConfig) applyAdditionalEnvVars(t *FlociContainer) {
	delete(t.envVars, "FLOCI_SERVICES_SQS_CLEAR_FIFO_DEDUPLICATION_CACHE_ON_PURGE")
	if c.Enabled && optionalBool(c.ClearFifoDeduplicationCacheOnPurge) != "" {
		t.withEnv("FLOCI_SERVICES_SQS_CLEAR_FIFO_DEDUPLICATION_CACHE_ON_PURGE", optionalBool(c.ClearFifoDeduplicationCacheOnPurge))
	}
	delete(t.envVars, "FLOCI_SERVICES_SQS_RECEIPT_HANDLE_SECRET")
	if c.Enabled && c.ReceiptHandleSecret != "" {
		t.withEnv("FLOCI_SERVICES_SQS_RECEIPT_HANDLE_SECRET", c.ReceiptHandleSecret)
	}
	delete(t.envVars, "FLOCI_SERVICES_SQS_CLOUDWATCH_METRICS_ENABLED")
	if c.Enabled && optionalBool(c.CloudwatchMetricsEnabled) != "" {
		t.withEnv("FLOCI_SERVICES_SQS_CLOUDWATCH_METRICS_ENABLED", optionalBool(c.CloudwatchMetricsEnabled))
	}
}

func (c LambdaConfig) applyAdditionalEnvVars(t *FlociContainer) {
	delete(t.envVars, "FLOCI_SERVICES_LAMBDA_DURABLE_SWEEP_ENABLED")
	if c.Enabled && optionalBool(c.DurableSweepEnabled) != "" {
		t.withEnv("FLOCI_SERVICES_LAMBDA_DURABLE_SWEEP_ENABLED", optionalBool(c.DurableSweepEnabled))
	}
	delete(t.envVars, "FLOCI_SERVICES_LAMBDA_DURABLE_SWEEP_INTERVAL_SECONDS")
	if c.Enabled && optionalInt64(c.DurableSweepIntervalSeconds) != "" {
		t.withEnv("FLOCI_SERVICES_LAMBDA_DURABLE_SWEEP_INTERVAL_SECONDS", optionalInt64(c.DurableSweepIntervalSeconds))
	}
	delete(t.envVars, "FLOCI_SERVICES_LAMBDA_POLL_INTERVAL_MS")
	if c.Enabled && optionalInt(c.PollIntervalMs) != "" {
		t.withEnv("FLOCI_SERVICES_LAMBDA_POLL_INTERVAL_MS", optionalInt(c.PollIntervalMs))
	}
	delete(t.envVars, "FLOCI_SERVICES_LAMBDA_CONTAINER_IDLE_TIMEOUT_SECONDS")
	if c.Enabled && optionalInt(c.ContainerIdleTimeoutSeconds) != "" {
		t.withEnv("FLOCI_SERVICES_LAMBDA_CONTAINER_IDLE_TIMEOUT_SECONDS", optionalInt(c.ContainerIdleTimeoutSeconds))
	}
	delete(t.envVars, "FLOCI_SERVICES_LAMBDA_REGION_CONCURRENCY_LIMIT")
	if c.Enabled && optionalInt(c.RegionConcurrencyLimit) != "" {
		t.withEnv("FLOCI_SERVICES_LAMBDA_REGION_CONCURRENCY_LIMIT", optionalInt(c.RegionConcurrencyLimit))
	}
	delete(t.envVars, "FLOCI_SERVICES_LAMBDA_UNRESERVED_CONCURRENCY_MIN")
	if c.Enabled && optionalInt(c.UnreservedConcurrencyMin) != "" {
		t.withEnv("FLOCI_SERVICES_LAMBDA_UNRESERVED_CONCURRENCY_MIN", optionalInt(c.UnreservedConcurrencyMin))
	}
	delete(t.envVars, "FLOCI_SERVICES_LAMBDA_AWS_CONFIG_PATH")
	if c.Enabled && c.AwsConfigPath != "" {
		t.withEnv("FLOCI_SERVICES_LAMBDA_AWS_CONFIG_PATH", c.AwsConfigPath)
	}
	delete(t.envVars, "FLOCI_SERVICES_LAMBDA_EXTRA_HOSTS")
	if c.Enabled && strings.Join(c.ExtraHosts, ",") != "" {
		t.withEnv("FLOCI_SERVICES_LAMBDA_EXTRA_HOSTS", strings.Join(c.ExtraHosts, ","))
	}
	if c.Enabled && c.ExtraHosts != nil {
		t.withEnv("FLOCI_SERVICES_LAMBDA_EXTRA_HOSTS", strings.Join(c.ExtraHosts, ","))
	}
	delete(t.envVars, "FLOCI_SERVICES_LAMBDA_ECR_BASE_URI")
	if c.Enabled && c.EcrBaseUri != "" {
		t.withEnv("FLOCI_SERVICES_LAMBDA_ECR_BASE_URI", c.EcrBaseUri)
	}
	delete(t.envVars, "FLOCI_SERVICES_LAMBDA_CONTAINER_NAME_PREFIX")
	if c.Enabled && c.ContainerNamePrefix != "" {
		t.withEnv("FLOCI_SERVICES_LAMBDA_CONTAINER_NAME_PREFIX", c.ContainerNamePrefix)
	}
	delete(t.envVars, "FLOCI_SERVICES_LAMBDA_CODE_VOLUME_POPULATE_CONCURRENCY")
	if c.Enabled && optionalInt(c.CodeVolumePopulateConcurrency) != "" {
		t.withEnv("FLOCI_SERVICES_LAMBDA_CODE_VOLUME_POPULATE_CONCURRENCY", optionalInt(c.CodeVolumePopulateConcurrency))
	}
	delete(t.envVars, "FLOCI_SERVICES_LAMBDA_ZIP_MAX_ENTRIES")
	if c.Enabled && optionalInt(c.ZipMaxEntries) != "" {
		t.withEnv("FLOCI_SERVICES_LAMBDA_ZIP_MAX_ENTRIES", optionalInt(c.ZipMaxEntries))
	}
	delete(t.envVars, "FLOCI_SERVICES_LAMBDA_ASYNC_RETRY_DELAY_SECONDS")
	if c.Enabled && optionalInt(c.AsyncRetryDelaySeconds) != "" {
		t.withEnv("FLOCI_SERVICES_LAMBDA_ASYNC_RETRY_DELAY_SECONDS", optionalInt(c.AsyncRetryDelaySeconds))
	}
	delete(t.envVars, "FLOCI_SERVICES_LAMBDA_HONOUR_ARCHITECTURES")
	if c.Enabled && optionalBool(c.HonourArchitectures) != "" {
		t.withEnv("FLOCI_SERVICES_LAMBDA_HONOUR_ARCHITECTURES", optionalBool(c.HonourArchitectures))
	}
	delete(t.envVars, "FLOCI_SERVICES_LAMBDA_WARM_POOL_MAX_PER_FUNCTION")
	if c.Enabled && optionalInt(c.WarmPoolMaxPerFunction) != "" {
		t.withEnv("FLOCI_SERVICES_LAMBDA_WARM_POOL_MAX_PER_FUNCTION", optionalInt(c.WarmPoolMaxPerFunction))
	}
	delete(t.envVars, "FLOCI_SERVICES_LAMBDA_WARM_POOL_MAX_TOTAL")
	if c.Enabled && optionalInt(c.WarmPoolMaxTotal) != "" {
		t.withEnv("FLOCI_SERVICES_LAMBDA_WARM_POOL_MAX_TOTAL", optionalInt(c.WarmPoolMaxTotal))
	}
	delete(t.envVars, "FLOCI_SERVICES_LAMBDA_DOCKER_FLAGS")
	if c.Enabled && c.DockerFlags != "" {
		t.withEnv("FLOCI_SERVICES_LAMBDA_DOCKER_FLAGS", c.DockerFlags)
	}
	delete(t.envVars, "FLOCI_SERVICES_LAMBDA_ACCEPT_EXTERNAL_LAYER_ARNS")
	if c.Enabled && optionalBool(c.AcceptExternalLayerArns) != "" {
		t.withEnv("FLOCI_SERVICES_LAMBDA_ACCEPT_EXTERNAL_LAYER_ARNS", optionalBool(c.AcceptExternalLayerArns))
	}
	delete(t.envVars, "FLOCI_SERVICES_LAMBDA_RECONCILE_CONTAINERS_ON_STARTUP")
	if c.Enabled && optionalBool(c.ReconcileContainersOnStartup) != "" {
		t.withEnv("FLOCI_SERVICES_LAMBDA_RECONCILE_CONTAINERS_ON_STARTUP", optionalBool(c.ReconcileContainersOnStartup))
	}
	delete(t.envVars, "FLOCI_SERVICES_LAMBDA_INIT_TIMEOUT_SECONDS")
	if c.Enabled && optionalInt(c.InitTimeoutSeconds) != "" {
		t.withEnv("FLOCI_SERVICES_LAMBDA_INIT_TIMEOUT_SECONDS", optionalInt(c.InitTimeoutSeconds))
	}
	delete(t.envVars, "FLOCI_SERVICES_LAMBDA_CONTAINER_DRAIN_TIMEOUT_SECONDS")
	if c.Enabled && optionalInt(c.ContainerDrainTimeoutSeconds) != "" {
		t.withEnv("FLOCI_SERVICES_LAMBDA_CONTAINER_DRAIN_TIMEOUT_SECONDS", optionalInt(c.ContainerDrainTimeoutSeconds))
	}
}

func (c CloudWatchMetricsConfig) applyAdditionalEnvVars(t *FlociContainer) {
	delete(t.envVars, "FLOCI_SERVICES_CLOUDWATCHMETRICS_MAX_STORED_DATAPOINTS")
	if c.Enabled && optionalInt(c.MaxStoredDatapoints) != "" {
		t.withEnv("FLOCI_SERVICES_CLOUDWATCHMETRICS_MAX_STORED_DATAPOINTS", optionalInt(c.MaxStoredDatapoints))
	}
}
