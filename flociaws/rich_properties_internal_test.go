package flociaws

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestRichServiceDefaultsMatchJavaReference(t *testing.T) {
	raw, err := os.ReadFile("testdata/java-rich-service-defaults.json")
	if err != nil {
		t.Fatal(err)
	}
	expected := map[string]string{}
	if err = json.Unmarshal(raw, &expected); err != nil {
		t.Fatal(err)
	}
	c := newBuilder()
	for key, want := range expected {
		if got := c.envVars[key]; got != want {
			t.Errorf("%s=%q want%q", key, got, want)
		}
	}
}
func TestRichServicePropertiesReachTheirExactKeys(t *testing.T) {
	type property struct{ field, key string }
	cases := []struct {
		token  string
		config any
		fields []property
	}{
		{"BATCH", DefaultBatchConfig(), []property{{"RunnerMode", "FLOCI_SERVICES_BATCH_RUNNER_MODE"}, {"DockerNetwork", "FLOCI_SERVICES_BATCH_DOCKER_NETWORK"}}},
		{"CLOUDFRONT", DefaultCloudFrontConfig(), []property{{"DomainSuffix", "FLOCI_SERVICES_CLOUDFRONT_DOMAIN_SUFFIX"}, {"AllowedPrivateOriginHosts", "FLOCI_SERVICES_CLOUDFRONT_ALLOWED_PRIVATE_ORIGIN_HOSTS"}}},
		{"AMAZONMQ", DefaultAmazonMqConfig(), []property{{"Mock", "FLOCI_SERVICES_AMAZONMQ_MOCK"}, {"DefaultImage", "FLOCI_SERVICES_AMAZONMQ_DEFAULT_IMAGE"}, {"AmqpHostPortBase", "FLOCI_SERVICES_AMAZONMQ_AMQP_HOST_PORT_BASE"}, {"ConsoleHostPortBase", "FLOCI_SERVICES_AMAZONMQ_CONSOLE_HOST_PORT_BASE"}}},
		{"KINESIS_ANALYTICS", DefaultKinesisAnalyticsConfig(), []property{{"Mock", "FLOCI_SERVICES_KINESIS_ANALYTICS_MOCK"}, {"DefaultImage", "FLOCI_SERVICES_KINESIS_ANALYTICS_DEFAULT_IMAGE"}}},
		{"REDSHIFT_SERVERLESS", DefaultRedshiftServerlessConfig(), []property{{"SnapshotExpirationEnabled", "FLOCI_SERVICES_REDSHIFT_SERVERLESS_SNAPSHOT_EXPIRATION_ENABLED"}, {"SnapshotExpirationSweepIntervalSeconds", "FLOCI_SERVICES_REDSHIFT_SERVERLESS_SNAPSHOT_EXPIRATION_SWEEP_INTERVAL_SECONDS"}, {"SnapshotCopyEnabled", "FLOCI_SERVICES_REDSHIFT_SERVERLESS_SNAPSHOT_COPY_ENABLED"}, {"SnapshotCopySweepIntervalSeconds", "FLOCI_SERVICES_REDSHIFT_SERVERLESS_SNAPSHOT_COPY_SWEEP_INTERVAL_SECONDS"}, {"ScheduledActionsEnabled", "FLOCI_SERVICES_REDSHIFT_SERVERLESS_SCHEDULED_ACTIONS_ENABLED"}, {"ScheduledActionSweepIntervalSeconds", "FLOCI_SERVICES_REDSHIFT_SERVERLESS_SCHEDULED_ACTION_SWEEP_INTERVAL_SECONDS"}}},
		{"SERVICEQUOTAS", DefaultServiceQuotasConfig(), []property{{"StandardOnDemandVcpus", "FLOCI_SERVICES_SERVICEQUOTAS_STANDARD_ON_DEMAND_VCPUS"}}},
		{"MWAA", DefaultMwaaConfig(), []property{{"Mock", "FLOCI_SERVICES_MWAA_MOCK"}, {"DefaultPostgresImage", "FLOCI_SERVICES_MWAA_DEFAULT_POSTGRES_IMAGE"}, {"SupportedVersions", "FLOCI_SERVICES_MWAA_SUPPORTED_VERSIONS"}, {"DefaultVersion", "FLOCI_SERVICES_MWAA_DEFAULT_VERSION"}, {"ProxyBasePort", "FLOCI_SERVICES_MWAA_PROXY_BASE_PORT"}, {"DataPath", "FLOCI_SERVICES_MWAA_DATA_PATH"}, {"DockerNetwork", "FLOCI_SERVICES_MWAA_DOCKER_NETWORK"}, {"DagSyncIntervalSeconds", "FLOCI_SERVICES_MWAA_DAG_SYNC_INTERVAL_SECONDS"}, {"InstallRequirements", "FLOCI_SERVICES_MWAA_INSTALL_REQUIREMENTS"}}},
		{"REDSHIFT", DefaultRedshiftConfig(), []property{{"DefaultPort", "FLOCI_SERVICES_REDSHIFT_DEFAULT_PORT"}, {"ImageVersion", "FLOCI_SERVICES_REDSHIFT_IMAGE_VERSION"}, {"DockerNetwork", "FLOCI_SERVICES_REDSHIFT_DOCKER_NETWORK"}, {"PollIntervalMs", "FLOCI_SERVICES_REDSHIFT_POLL_INTERVAL_MS"}, {"DefaultCredentialDurationSeconds", "FLOCI_SERVICES_REDSHIFT_DEFAULT_CREDENTIAL_DURATION_SECONDS"}, {"ProxyHandshakeTimeoutMillis", "FLOCI_SERVICES_REDSHIFT_PROXY_HANDSHAKE_TIMEOUT_MILLIS"}, {"ProxyBackendConnectTimeoutMillis", "FLOCI_SERVICES_REDSHIFT_PROXY_BACKEND_CONNECT_TIMEOUT_MILLIS"}, {"ProxyMaxConnections", "FLOCI_SERVICES_REDSHIFT_PROXY_MAX_CONNECTIONS"}, {"SpectrumMaxRows", "FLOCI_SERVICES_REDSHIFT_SPECTRUM_MAX_ROWS"}, {"AutomatedSnapshotsEnabled", "FLOCI_SERVICES_REDSHIFT_AUTOMATED_SNAPSHOTS_ENABLED"}, {"CloudwatchMetricsEnabled", "FLOCI_SERVICES_REDSHIFT_CLOUDWATCH_METRICS_ENABLED"}, {"SnapshotSweepIntervalSeconds", "FLOCI_SERVICES_REDSHIFT_SNAPSHOT_SWEEP_INTERVAL_SECONDS"}, {"SnapshotCopyEnabled", "FLOCI_SERVICES_REDSHIFT_SNAPSHOT_COPY_ENABLED"}, {"SnapshotCopySweepIntervalSeconds", "FLOCI_SERVICES_REDSHIFT_SNAPSHOT_COPY_SWEEP_INTERVAL_SECONDS"}, {"ScheduledActionsEnabled", "FLOCI_SERVICES_REDSHIFT_SCHEDULED_ACTIONS_ENABLED"}, {"ScheduledActionSweepIntervalSeconds", "FLOCI_SERVICES_REDSHIFT_SCHEDULED_ACTION_SWEEP_INTERVAL_SECONDS"}, {"SpectrumLakeFormationEnforcement", "FLOCI_SERVICES_REDSHIFT_SPECTRUM_LAKE_FORMATION_ENFORCEMENT"}}},
		{"REDSHIFT_DATA", DefaultRedshiftDataConfig(), []property{{"ResultTtlHours", "FLOCI_SERVICES_REDSHIFT_DATA_RESULT_TTL_HOURS"}, {"MaxConcurrentStatements", "FLOCI_SERVICES_REDSHIFT_DATA_MAX_CONCURRENT_STATEMENTS"}, {"QueueCapacity", "FLOCI_SERVICES_REDSHIFT_DATA_QUEUE_CAPACITY"}, {"ShutdownTimeoutSeconds", "FLOCI_SERVICES_REDSHIFT_DATA_SHUTDOWN_TIMEOUT_SECONDS"}}},
		{"BEDROCK_AGENT_CORE", DefaultBedrockAgentCoreConfig(), []property{{"InvokeResponse", "FLOCI_SERVICES_BEDROCK_AGENT_CORE_INVOKE_RESPONSE"}, {"ValidateRuntimeExists", "FLOCI_SERVICES_BEDROCK_AGENT_CORE_VALIDATE_RUNTIME_EXISTS"}, {"HarnessEchoPrefix", "FLOCI_SERVICES_BEDROCK_AGENT_CORE_HARNESS_ECHO_PREFIX"}, {"HarnessEmptyReply", "FLOCI_SERVICES_BEDROCK_AGENT_CORE_HARNESS_EMPTY_REPLY"}}},
		{"DOCDB", DefaultDocumentDbConfig(), []property{{"Mock", "FLOCI_SERVICES_DOCDB_MOCK"}, {"DefaultImage", "FLOCI_SERVICES_DOCDB_DEFAULT_IMAGE"}, {"DockerNetwork", "FLOCI_SERVICES_DOCDB_DOCKER_NETWORK"}}},
		{"TIMESTREAM_INFLUXDB", DefaultTimestreamInfluxDbConfig(), []property{{"Mock", "FLOCI_SERVICES_TIMESTREAM_INFLUXDB_MOCK"}, {"DefaultImage", "FLOCI_SERVICES_TIMESTREAM_INFLUXDB_DEFAULT_IMAGE"}, {"HostPortBase", "FLOCI_SERVICES_TIMESTREAM_INFLUXDB_HOST_PORT_BASE"}, {"ReadinessTimeoutSeconds", "FLOCI_SERVICES_TIMESTREAM_INFLUXDB_READINESS_TIMEOUT_SECONDS"}, {"DockerNetwork", "FLOCI_SERVICES_TIMESTREAM_INFLUXDB_DOCKER_NETWORK"}}},
		{"PRICING", DefaultPricingConfig(), []property{{"SnapshotPath", "FLOCI_SERVICES_PRICING_SNAPSHOT_PATH"}}},
		{"VERIFIEDPERMISSIONS", DefaultVerifiedPermissionsConfig(), []property{{"CedarUrl", "FLOCI_SERVICES_VERIFIEDPERMISSIONS_CEDAR_URL"}, {"CedarImage", "FLOCI_SERVICES_VERIFIEDPERMISSIONS_CEDAR_IMAGE"}}},
		{"CODEPIPELINE", DefaultCodePipelineConfig(), []property{{"SourcePollIntervalMs", "FLOCI_SERVICES_CODEPIPELINE_SOURCE_POLL_INTERVAL_MS"}, {"WorkerPollIntervalMs", "FLOCI_SERVICES_CODEPIPELINE_WORKER_POLL_INTERVAL_MS"}}},
		{"EMRSERVERLESS", DefaultEmrServerlessConfig(), []property{{"JobRunDurationSeconds", "FLOCI_SERVICES_EMRSERVERLESS_JOB_RUN_DURATION_SECONDS"}, {"RunnerMode", "FLOCI_SERVICES_EMRSERVERLESS_RUNNER_MODE"}, {"DockerNetwork", "FLOCI_SERVICES_EMRSERVERLESS_DOCKER_NETWORK"}, {"ImageTemplate", "FLOCI_SERVICES_EMRSERVERLESS_IMAGE_TEMPLATE"}, {"HiveImageTemplate", "FLOCI_SERVICES_EMRSERVERLESS_HIVE_IMAGE_TEMPLATE"}, {"ExecutorContainers", "FLOCI_SERVICES_EMRSERVERLESS_EXECUTOR_CONTAINERS"}, {"HonourArchitectures", "FLOCI_SERVICES_EMRSERVERLESS_HONOUR_ARCHITECTURES"}, {"ReconcileContainersOnStartup", "FLOCI_SERVICES_EMRSERVERLESS_RECONCILE_CONTAINERS_ON_STARTUP"}}},
		{"CE", DefaultCostExplorerConfig(), []property{{"CreditUsdMonthly", "FLOCI_SERVICES_CE_CREDIT_USD_MONTHLY"}}},
		{"CUR", DefaultCurConfig(), []property{{"EmitMode", "FLOCI_SERVICES_CUR_EMIT_MODE"}, {"StagingBucket", "FLOCI_SERVICES_CUR_STAGING_BUCKET"}}},
		{"CLOUDTRAIL", DefaultCloudTrailConfig(), []property{{"FlushIntervalSeconds", "FLOCI_SERVICES_CLOUDTRAIL_FLUSH_INTERVAL_SECONDS"}}},
		{"ORGANIZATIONS", DefaultOrganizationsConfig(), []property{{"ScpEnforcementEnabled", "FLOCI_SERVICES_ORGANIZATIONS_SCP_ENFORCEMENT_ENABLED"}, {"ManagementAccountEmail", "FLOCI_SERVICES_ORGANIZATIONS_MANAGEMENT_ACCOUNT_EMAIL"}}},
		{"IDENTITYSTORE", DefaultIdentityStoreConfig(), []property{{"ScimBearerToken", "FLOCI_SERVICES_IDENTITYSTORE_SCIM_BEARER_TOKEN"}}},
		{"CONTROLTOWER", DefaultControlTowerConfig(), []property{{"SeedLandingZone", "FLOCI_SERVICES_CONTROLTOWER_SEED_LANDING_ZONE"}}},
		{"MEMORYDB", DefaultMemoryDbConfig(), []property{{"Mock", "FLOCI_SERVICES_MEMORYDB_MOCK"}, {"ProxyBasePort", "FLOCI_SERVICES_MEMORYDB_PROXY_BASE_PORT"}, {"DefaultImage", "FLOCI_SERVICES_MEMORYDB_DEFAULT_IMAGE"}, {"DockerNetwork", "FLOCI_SERVICES_MEMORYDB_DOCKER_NETWORK"}}},
		{"SWF", DefaultSwfConfig(), []property{{"TimeoutSweepEnabled", "FLOCI_SERVICES_SWF_TIMEOUT_SWEEP_ENABLED"}, {"TimeoutSweepIntervalSeconds", "FLOCI_SERVICES_SWF_TIMEOUT_SWEEP_INTERVAL_SECONDS"}}},
		{"CODEARTIFACT", DefaultCodeArtifactConfig(), []property{{"MavenUrl", "FLOCI_SERVICES_CODEARTIFACT_MAVEN_URL"}, {"MavenToken", "FLOCI_SERVICES_CODEARTIFACT_MAVEN_TOKEN"}, {"MavenImage", "FLOCI_SERVICES_CODEARTIFACT_MAVEN_IMAGE"}, {"NpmImage", "FLOCI_SERVICES_CODEARTIFACT_NPM_IMAGE"}, {"PypiImage", "FLOCI_SERVICES_CODEARTIFACT_PYPI_IMAGE"}, {"NugetImage", "FLOCI_SERVICES_CODEARTIFACT_NUGET_IMAGE"}, {"CargoImage", "FLOCI_SERVICES_CODEARTIFACT_CARGO_IMAGE"}}},
		{"NEPTUNE", DefaultNeptuneConfig(), []property{{"ProxyBasePort", "FLOCI_SERVICES_NEPTUNE_PROXY_BASE_PORT"}, {"DbType", "FLOCI_SERVICES_NEPTUNE_DB_TYPE"}, {"DefaultImage", "FLOCI_SERVICES_NEPTUNE_DEFAULT_IMAGE"}, {"DefaultNeo4jImage", "FLOCI_SERVICES_NEPTUNE_DEFAULT_NEO4J_IMAGE"}, {"DockerNetwork", "FLOCI_SERVICES_NEPTUNE_DOCKER_NETWORK"}}},
		{"SAGEMAKER", DefaultSageMakerConfig(), []property{{"DockerNetwork", "FLOCI_SERVICES_SAGEMAKER_DOCKER_NETWORK"}, {"GpuEnabled", "FLOCI_SERVICES_SAGEMAKER_GPU_ENABLED"}, {"GpuMode", "FLOCI_SERVICES_SAGEMAKER_GPU_MODE"}, {"GpuDevices", "FLOCI_SERVICES_SAGEMAKER_GPU_DEVICES"}}},
		{"SIGNER", DefaultSignerConfig(), []property{{"MockSigningJobs", "FLOCI_SERVICES_SIGNER_MOCK_SIGNING_JOBS"}}},
		{"RDS_DATA", DefaultRdsDataConfig(), []property{{"TransactionTtlSeconds", "FLOCI_SERVICES_RDS_DATA_TRANSACTION_TTL_SECONDS"}, {"DatabaseResumingExceptionEnabled", "FLOCI_SERVICES_RDS_DATA_DATABASE_RESUMING_EXCEPTION_ENABLED"}}},
		{"EMR", DefaultEmrConfig(), []property{{"DefaultReleaseLabel", "FLOCI_SERVICES_EMR_DEFAULT_RELEASE_LABEL"}, {"ClusterStartupDelaySeconds", "FLOCI_SERVICES_EMR_CLUSTER_STARTUP_DELAY_SECONDS"}, {"StepDurationSeconds", "FLOCI_SERVICES_EMR_STEP_DURATION_SECONDS"}, {"ClusterTerminationDelaySeconds", "FLOCI_SERVICES_EMR_CLUSTER_TERMINATION_DELAY_SECONDS"}, {"RunnerMode", "FLOCI_SERVICES_EMR_RUNNER_MODE"}, {"DockerNetwork", "FLOCI_SERVICES_EMR_DOCKER_NETWORK"}, {"ImageTemplate", "FLOCI_SERVICES_EMR_IMAGE_TEMPLATE"}, {"HiveImageTemplate", "FLOCI_SERVICES_EMR_HIVE_IMAGE_TEMPLATE"}, {"YarnNodeMemoryMb", "FLOCI_SERVICES_EMR_YARN_NODE_MEMORY_MB"}, {"YarnNodeVcores", "FLOCI_SERVICES_EMR_YARN_NODE_VCORES"}, {"YarnMaxWorkerNodes", "FLOCI_SERVICES_EMR_YARN_MAX_WORKER_NODES"}, {"ReconcileContainersOnStartup", "FLOCI_SERVICES_EMR_RECONCILE_CONTAINERS_ON_STARTUP"}}},
		{"BCM_DATA_EXPORTS", DefaultBcmDataExportsConfig(), []property{{"EmitMode", "FLOCI_SERVICES_BCM_DATA_EXPORTS_EMIT_MODE"}}},
		{"QUICKSIGHT", DefaultQuickSightConfig(), []property{{"EmbedBaseUrl", "FLOCI_SERVICES_QUICKSIGHT_EMBED_BASE_URL"}}},
		{"CLOUDMAP", DefaultCloudMapConfig(), []property{{"OperationCompletionDelaySeconds", "FLOCI_SERVICES_CLOUDMAP_OPERATION_COMPLETION_DELAY_SECONDS"}}},
		{"CLOUDCONTROL", DefaultCloudControlConfig(), []property{{"CreateWorkerThreads", "FLOCI_SERVICES_CLOUDCONTROL_CREATE_WORKER_THREADS"}, {"CreateQueueCapacity", "FLOCI_SERVICES_CLOUDCONTROL_CREATE_QUEUE_CAPACITY"}}},
		{"DSQL", DefaultDsqlConfig(), []property{{"Mock", "FLOCI_SERVICES_DSQL_MOCK"}, {"Port", "FLOCI_SERVICES_DSQL_PORT"}, {"EndpointSuffix", "FLOCI_SERVICES_DSQL_ENDPOINT_SUFFIX"}, {"Image", "FLOCI_SERVICES_DSQL_IMAGE"}, {"DockerNetwork", "FLOCI_SERVICES_DSQL_DOCKER_NETWORK"}}},
		{"ELB", DefaultElbConfig(), []property{{"Mock", "FLOCI_SERVICES_ELB_MOCK"}}},
		{"IOT", DefaultIotConfig(), []property{{"MqttEnabled", "FLOCI_SERVICES_IOT_MQTT_ENABLED"}, {"MqttAutoStart", "FLOCI_SERVICES_IOT_MQTT_AUTO_START"}, {"MqttHost", "FLOCI_SERVICES_IOT_MQTT_HOST"}, {"MqttPort", "FLOCI_SERVICES_IOT_MQTT_PORT"}, {"RuleSqlStrict", "FLOCI_SERVICES_IOT_RULE_SQL_STRICT"}, {"EndpointAddress", "FLOCI_SERVICES_IOT_ENDPOINT_ADDRESS"}, {"MqttTlsPort", "FLOCI_SERVICES_IOT_MQTT_TLS_PORT"}}},
		{"SSOOIDC", DefaultSsoOidcConfig(), []property{{"LocalPrincipalId", "FLOCI_SERVICES_SSOOIDC_LOCAL_PRINCIPAL_ID"}}},
		{"BACKUP", DefaultBackupConfig(), []property{{"JobCompletionDelaySeconds", "FLOCI_SERVICES_BACKUP_JOB_COMPLETION_DELAY_SECONDS"}}},
		{"APPSYNC", DefaultAppSyncConfig(), []property{{"SchemaWorkerThreads", "FLOCI_SERVICES_APPSYNC_SCHEMA_WORKER_THREADS"}, {"SchemaWorkerShutdownTimeoutSeconds", "FLOCI_SERVICES_APPSYNC_SCHEMA_WORKER_SHUTDOWN_TIMEOUT_SECONDS"}, {"VtlMaxLoops", "FLOCI_SERVICES_APPSYNC_VTL_MAX_LOOPS"}, {"VtlMaxOutputChars", "FLOCI_SERVICES_APPSYNC_VTL_MAX_OUTPUT_CHARS"}, {"VtlTimeoutMillis", "FLOCI_SERVICES_APPSYNC_VTL_TIMEOUT_MILLIS"}, {"GraphqlUrl", "FLOCI_SERVICES_APPSYNC_GRAPHQL_URL"}, {"GraphqlImage", "FLOCI_SERVICES_APPSYNC_GRAPHQL_IMAGE"}, {"JsRuntimeEnabled", "FLOCI_SERVICES_APPSYNC_JS_RUNTIME_ENABLED"}, {"JsRuntimeUrl", "FLOCI_SERVICES_APPSYNC_JS_RUNTIME_URL"}, {"JsRuntimeImage", "FLOCI_SERVICES_APPSYNC_JS_RUNTIME_IMAGE"}, {"JsRuntimeContainerName", "FLOCI_SERVICES_APPSYNC_JS_RUNTIME_CONTAINER_NAME"}, {"JsRuntimePort", "FLOCI_SERVICES_APPSYNC_JS_RUNTIME_PORT"}, {"JsRuntimeStartTimeoutSeconds", "FLOCI_SERVICES_APPSYNC_JS_RUNTIME_START_TIMEOUT_SECONDS"}, {"JsRuntimeEvaluationTimeoutSeconds", "FLOCI_SERVICES_APPSYNC_JS_RUNTIME_EVALUATION_TIMEOUT_SECONDS"}, {"JsRuntimeEnforceAppsyncSubset", "FLOCI_SERVICES_APPSYNC_JS_RUNTIME_ENFORCE_APPSYNC_SUBSET"}, {"JsRuntimeKeepRunningOnShutdown", "FLOCI_SERVICES_APPSYNC_JS_RUNTIME_KEEP_RUNNING_ON_SHUTDOWN"}, {"JsRuntimeDockerNetwork", "FLOCI_SERVICES_APPSYNC_JS_RUNTIME_DOCKER_NETWORK"}}},
		{"ROUTE53", DefaultRoute53Config(), []property{{"DefaultNameserver1", "FLOCI_SERVICES_ROUTE53_DEFAULT_NAMESERVER_1"}, {"DefaultNameserver2", "FLOCI_SERVICES_ROUTE53_DEFAULT_NAMESERVER_2"}, {"DefaultNameserver3", "FLOCI_SERVICES_ROUTE53_DEFAULT_NAMESERVER_3"}, {"DefaultNameserver4", "FLOCI_SERVICES_ROUTE53_DEFAULT_NAMESERVER_4"}, {"VpcAssociationControlPlaneDelayMs", "FLOCI_SERVICES_ROUTE53_VPC_ASSOCIATION_CONTROL_PLANE_DELAY_MS"}}},
		{"APPLICATIONAUTOSCALING", DefaultApplicationAutoScalingConfig(), []property{{"ScheduledActionIntervalSeconds", "FLOCI_SERVICES_APPLICATIONAUTOSCALING_SCHEDULED_ACTION_INTERVAL_SECONDS"}}},
	}
	for _, tt := range cases {
		for _, property := range tt.fields {
			t.Run(tt.token+"/"+property.field, func(t *testing.T) {
				original := reflect.ValueOf(tt.config)
				ptr := reflect.New(original.Type())
				ptr.Elem().Set(original)
				field := ptr.Elem().FieldByName(property.field)
				want := ""
				switch field.Kind() {
				case reflect.String:
					field.SetString("custom-value")
					want = "custom-value"
				case reflect.Bool:
					field.SetBool(!field.Bool())
					want = fmt.Sprint(field.Bool())
				case reflect.Int, reflect.Int64:
					field.SetInt(field.Int() + 7)
					want = fmt.Sprint(field.Int())
				case reflect.Float64:
					field.SetFloat(1.25)
					want = "1.25"
				case reflect.Slice:
					field.Set(reflect.ValueOf([]string{"first", "second"}))
					want = strings.Join([]string{"first", "second"}, ",")
				default:
					t.Fatalf("unhandled configuration kind %v", field.Kind())
				}
				c := newBuilder()
				ptr.Interface().(interface{ applyEnvVars(*FlociContainer) }).applyEnvVars(c)
				if got := c.envVars[property.key]; got != want {
					t.Fatalf("%s=%q want%q", property.key, got, want)
				}
			})
		}
	}
}
