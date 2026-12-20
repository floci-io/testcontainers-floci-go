package flociaws

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestAdditiveAWSDefaultsMatchJava(t *testing.T) {
	data, err := os.ReadFile("testdata/java-existing-service-defaults.json")
	if err != nil {
		t.Fatal(err)
	}
	expected := map[string]string{}
	if err = json.Unmarshal(data, &expected); err != nil {
		t.Fatal(err)
	}
	c := newBuilder()
	for key, want := range expected {
		if key == "FLOCI_SERVICES_EC2_MAX_PUBLISHED_PORTS_PER_INSTANCE" {
			// Pinned Java chooses2; Go deliberately leaves the new setting absent
			// to retain the emulator default20 for existing callers.
			if _, present := c.envVars[key]; present {
				t.Fatal("default EC2 should retain emulator capacity")
			}
			continue
		}
		if got := c.envVars[key]; got != want {
			t.Errorf("%s=%q want%q", key, got, want)
		}
	}
}
func TestAdditiveAWSFieldsReachExactKeys(t *testing.T) {
	type property struct{ field, key string }
	cases := []struct {
		name   string
		config any
		fields []property
	}{
		{"ELBV2", DefaultElbV2Config(), []property{{"BackendKeepAlive", "FLOCI_SERVICES_ELBV2_BACKEND_KEEP_ALIVE"}, {"BackendKeepAliveTimeoutSeconds", "FLOCI_SERVICES_ELBV2_BACKEND_KEEP_ALIVE_TIMEOUT_SECONDS"}}},
		{"APIGATEWAY", DefaultApiGatewayConfig(), []property{{"VtlMaxLoops", "FLOCI_SERVICES_APIGATEWAY_VTL_MAX_LOOPS"}, {"VtlMaxOutputChars", "FLOCI_SERVICES_APIGATEWAY_VTL_MAX_OUTPUT_CHARS"}, {"VtlTimeoutMillis", "FLOCI_SERVICES_APIGATEWAY_VTL_TIMEOUT_MILLIS"}}},
		{"DYNAMODB", DefaultDynamoDbConfig(), []property{{"VectorIndexAllocationSeconds", "FLOCI_SERVICES_DYNAMODB_VECTOR_INDEX_ALLOCATION_SECONDS"}, {"VectorIndexBackfillSeconds", "FLOCI_SERVICES_DYNAMODB_VECTOR_INDEX_BACKFILL_SECONDS"}, {"Backend", "FLOCI_SERVICES_DYNAMODB_BACKEND"}, {"LocalEndpoint", "FLOCI_SERVICES_DYNAMODB_LOCAL_ENDPOINT"}, {"LocalConnectTimeoutSeconds", "FLOCI_SERVICES_DYNAMODB_LOCAL_CONNECT_TIMEOUT_SECONDS"}, {"LocalRequestTimeoutSeconds", "FLOCI_SERVICES_DYNAMODB_LOCAL_REQUEST_TIMEOUT_SECONDS"}, {"LatestRestorableLagSeconds", "FLOCI_SERVICES_DYNAMODB_LATEST_RESTORABLE_LAG_SECONDS"}}},
		{"CLOUDFORMATION", DefaultCloudFormationConfig(), []property{{"DeletedStackRetentionSeconds", "FLOCI_SERVICES_CLOUDFORMATION_DELETED_STACK_RETENTION_SECONDS"}, {"AllowStubLambdaCode", "FLOCI_SERVICES_CLOUDFORMATION_ALLOW_STUB_LAMBDA_CODE"}, {"AllowStubUnsupportedResourceTypes", "FLOCI_SERVICES_CLOUDFORMATION_ALLOW_STUB_UNSUPPORTED_RESOURCE_TYPES"}}},
		{"CLOUDWATCHLOGS", DefaultCloudWatchLogsConfig(), []property{{"QueryCompletionDelayMs", "FLOCI_SERVICES_CLOUDWATCHLOGS_QUERY_COMPLETION_DELAY_MS"}, {"MaxStoredEvents", "FLOCI_SERVICES_CLOUDWATCHLOGS_MAX_STORED_EVENTS"}}},
		{"SCHEDULER", DefaultSchedulerConfig(), []property{{"InvocationEnabled", "FLOCI_SERVICES_SCHEDULER_INVOCATION_ENABLED"}, {"TickIntervalSeconds", "FLOCI_SERVICES_SCHEDULER_TICK_INTERVAL_SECONDS"}}},
		{"ELASTICACHE", DefaultElastiCacheConfig(), []property{{"DefaultMemcachedImage", "FLOCI_SERVICES_ELASTICACHE_DEFAULT_MEMCACHED_IMAGE"}, {"DockerNetwork", "FLOCI_SERVICES_ELASTICACHE_DOCKER_NETWORK"}, {"ClusterAnnounceHostname", "FLOCI_SERVICES_ELASTICACHE_CLUSTER_ANNOUNCE_HOSTNAME"}}},
		{"SES", DefaultSesConfig(), []property{{"SmtpHost", "FLOCI_SERVICES_SES_SMTP_HOST"}, {"SmtpPort", "FLOCI_SERVICES_SES_SMTP_PORT"}, {"SmtpUser", "FLOCI_SERVICES_SES_SMTP_USER"}, {"SmtpPass", "FLOCI_SERVICES_SES_SMTP_PASS"}, {"SmtpStarttls", "FLOCI_SERVICES_SES_SMTP_STARTTLS"}}},
		{"IAM", DefaultIamConfig(), []property{{"SeedDeployerPrincipal", "FLOCI_SERVICES_IAM_SEED_DEPLOYER_PRINCIPAL"}, {"AccountAlias", "FLOCI_SERVICES_IAM_ACCOUNT_ALIAS"}}},
		{"FIREHOSE", DefaultFirehoseConfig(), []property{{"TickIntervalSeconds", "FLOCI_SERVICES_FIREHOSE_TICK_INTERVAL_SECONDS"}, {"FlushRecordCount", "FLOCI_SERVICES_FIREHOSE_FLUSH_RECORD_COUNT"}, {"StagingBucket", "FLOCI_SERVICES_FIREHOSE_STAGING_BUCKET"}}},
		{"BEDROCK_RUNTIME", DefaultBedrockRuntimeConfig(), []property{{"Backend", "FLOCI_SERVICES_BEDROCK_RUNTIME_BACKEND"}, {"ProxyUrl", "FLOCI_SERVICES_BEDROCK_RUNTIME_PROXY_URL"}, {"ProxyApiKey", "FLOCI_SERVICES_BEDROCK_RUNTIME_PROXY_API_KEY"}, {"ProxyDefaultModel", "FLOCI_SERVICES_BEDROCK_RUNTIME_PROXY_DEFAULT_MODEL"}, {"ProxyModelMapping", "FLOCI_SERVICES_BEDROCK_RUNTIME_PROXY_MODEL_MAPPING"}, {"ProxyPassthrough", "FLOCI_SERVICES_BEDROCK_RUNTIME_PROXY_PASSTHROUGH"}, {"ProxyRequestTimeoutSeconds", "FLOCI_SERVICES_BEDROCK_RUNTIME_PROXY_REQUEST_TIMEOUT_SECONDS"}, {"ProxyErrorBodyTimeoutMillis", "FLOCI_SERVICES_BEDROCK_RUNTIME_PROXY_ERROR_BODY_TIMEOUT_MILLIS"}}},
		{"CODEBUILD", DefaultCodeBuildConfig(), []property{{"DockerNetwork", "FLOCI_SERVICES_CODEBUILD_DOCKER_NETWORK"}}},
		{"SECRETSMANAGER", DefaultSecretsManagerConfig(), []property{{"ScheduledRotationEnabled", "FLOCI_SERVICES_SECRETSMANAGER_SCHEDULED_ROTATION_ENABLED"}, {"RotationTickSeconds", "FLOCI_SERVICES_SECRETSMANAGER_ROTATION_TICK_SECONDS"}}},
		{"ECR", DefaultEcrConfig(), []property{{"RegistryContainerName", "FLOCI_SERVICES_ECR_REGISTRY_CONTAINER_NAME"}, {"TlsEnabled", "FLOCI_SERVICES_ECR_TLS_ENABLED"}, {"UriStyle", "FLOCI_SERVICES_ECR_URI_STYLE"}, {"DockerNetwork", "FLOCI_SERVICES_ECR_DOCKER_NETWORK"}, {"TlsUri", "FLOCI_SERVICES_ECR_TLS_URI"}, {"PreferLocalImages", "FLOCI_SERVICES_ECR_PREFER_LOCAL_IMAGES"}}},
		{"EKS", DefaultEksConfig(), []property{{"DockerNetwork", "FLOCI_SERVICES_EKS_DOCKER_NETWORK"}, {"EndpointMode", "FLOCI_SERVICES_EKS_ENDPOINT_MODE"}, {"IamAuthWebhook", "FLOCI_SERVICES_EKS_IAM_AUTH_WEBHOOK"}, {"EcrRegistryMirror", "FLOCI_SERVICES_EKS_ECR_REGISTRY_MIRROR"}, {"DisableCni", "FLOCI_SERVICES_EKS_DISABLE_CNI"}, {"DefaultStorageClass", "FLOCI_SERVICES_EKS_DEFAULT_STORAGE_CLASS"}, {"MaxMemoryMib", "FLOCI_SERVICES_EKS_MAX_MEMORY_MIB"}, {"MaxVcpus", "FLOCI_SERVICES_EKS_MAX_VCPUS"}, {"ImageTemplate", "FLOCI_SERVICES_EKS_IMAGE_TEMPLATE"}, {"Imds", "FLOCI_SERVICES_EKS_IMDS"}, {"ImdsPodNetwork", "FLOCI_SERVICES_EKS_IMDS_POD_NETWORK"}, {"IrsaSigningKey", "FLOCI_SERVICES_EKS_IRSA_SIGNING_KEY"}, {"PodIdentityWebhook", "FLOCI_SERVICES_EKS_POD_IDENTITY_WEBHOOK"}, {"EmbeddedDns", "FLOCI_SERVICES_EKS_EMBEDDED_DNS"}, {"VpcRouteProgramming", "FLOCI_SERVICES_EKS_VPC_ROUTE_PROGRAMMING"}, {"NodeInstanceType", "FLOCI_SERVICES_EKS_NODE_INSTANCE_TYPE"}, {"EndpointHost", "FLOCI_SERVICES_EKS_ENDPOINT_HOST"}}},
		{"EC2", DefaultEc2Config(), []property{{"SshPortRangeStart", "FLOCI_SERVICES_EC2_SSH_PORT_RANGE_START"}, {"SshPortRangeEnd", "FLOCI_SERVICES_EC2_SSH_PORT_RANGE_END"}, {"PublishSecurityGroupPorts", "FLOCI_SERVICES_EC2_PUBLISH_SECURITY_GROUP_PORTS"}, {"AppPortRangeStart", "FLOCI_SERVICES_EC2_APP_PORT_RANGE_START"}, {"MaxPublishedPortsPerInstance", "FLOCI_SERVICES_EC2_MAX_PUBLISHED_PORTS_PER_INSTANCE"}, {"SocatImage", "FLOCI_SERVICES_EC2_SOCAT_IMAGE"}, {"AwsFaithfulPrivateIp", "FLOCI_SERVICES_EC2_AWS_FAITHFUL_PRIVATE_IP"}, {"ContainerIpsRoutable", "FLOCI_SERVICES_EC2_CONTAINER_IPS_ROUTABLE"}, {"ImageCatalogFile", "FLOCI_SERVICES_EC2_IMAGE_CATALOG_PATH"}, {"ReconcileContainersOnStartup", "FLOCI_SERVICES_EC2_RECONCILE_CONTAINERS_ON_STARTUP"}, {"VolumeBlockDevices", "FLOCI_SERVICES_EC2_VOLUME_BLOCK_DEVICES"}, {"VolumeHelperImage", "FLOCI_SERVICES_EC2_VOLUME_HELPER_IMAGE"}, {"InstanceResourceLimits", "FLOCI_SERVICES_EC2_INSTANCE_RESOURCE_LIMITS"}, {"VpcNetworksEnabled", "FLOCI_SERVICES_EC2_VPC_NETWORKS_ENABLED"}, {"VpcNetworksFallbackPool", "FLOCI_SERVICES_EC2_VPC_NETWORKS_FALLBACK_POOL"}, {"VpcNetworksFallbackPrefixLength", "FLOCI_SERVICES_EC2_VPC_NETWORKS_FALLBACK_PREFIX_LENGTH"}, {"VpcNetworksReconcileOnStartup", "FLOCI_SERVICES_EC2_VPC_NETWORKS_RECONCILE_ON_STARTUP"}, {"VpcNetworksDriver", "FLOCI_SERVICES_EC2_VPC_NETWORKS_DRIVER"}, {"ManagedPrefixListCatalogPath", "FLOCI_SERVICES_EC2_MANAGED_PREFIX_LIST_CATALOG_PATH"}, {"EnforceVcpuQuotas", "FLOCI_SERVICES_EC2_ENFORCE_VCPU_QUOTAS"}, {"PublicIpFromServiceNetwork", "FLOCI_SERVICES_EC2_PUBLIC_IP_FROM_SERVICE_NETWORK"}, {"MockPublicAddress", "FLOCI_SERVICES_EC2_MOCK_PUBLIC_ADDRESS"}}},
		{"COGNITO", DefaultCognitoConfig(), []property{{"EnforceTokenValidityLimits", "FLOCI_SERVICES_COGNITO_ENFORCE_TOKEN_VALIDITY_LIMITS"}, {"GoogleIssuer", "FLOCI_SERVICES_COGNITO_GOOGLE_ISSUER"}}},
		{"STEPFUNCTIONS", DefaultStepFunctionsConfig(), []property{{"AllowPlaintextHttp", "FLOCI_SERVICES_STEPFUNCTIONS_ALLOW_PLAINTEXT_HTTP"}, {"MockConfigFile", "FLOCI_SERVICES_STEPFUNCTIONS_MOCK_CONFIG_FILE"}, {"MaxWaitSeconds", "FLOCI_SERVICES_STEPFUNCTIONS_MAX_WAIT_SECONDS"}}},
		{"RDS", DefaultRdsConfig(), []property{{"Mock", "FLOCI_SERVICES_RDS_MOCK"}, {"DockerNetwork", "FLOCI_SERVICES_RDS_DOCKER_NETWORK"}, {"DefaultSqlServerImage", "FLOCI_SERVICES_RDS_DEFAULT_SQL_SERVER_IMAGE"}, {"IamTokenEndpointBinding", "FLOCI_SERVICES_RDS_IAM_TOKEN_ENDPOINT_BINDING"}, {"ProxyHandshakeTimeoutMillis", "FLOCI_SERVICES_RDS_PROXY_HANDSHAKE_TIMEOUT_MILLIS"}, {"ProxyBackendConnectTimeoutMillis", "FLOCI_SERVICES_RDS_PROXY_BACKEND_CONNECT_TIMEOUT_MILLIS"}, {"ProxyMaxConnections", "FLOCI_SERVICES_RDS_PROXY_MAX_CONNECTIONS"}, {"AuroraAutoPauseEnabled", "FLOCI_SERVICES_RDS_AURORA_AUTO_PAUSE_ENABLED"}, {"AuroraResumeDelayMillis", "FLOCI_SERVICES_RDS_AURORA_RESUME_DELAY_MILLIS"}, {"ExportStagingBucket", "FLOCI_SERVICES_RDS_EXPORT_STAGING_BUCKET"}}},
		{"S3", DefaultS3Config(), []property{{"EnforceAuth", "FLOCI_SERVICES_S3_ENFORCE_AUTH"}, {"GlobalBucketNamespace", "FLOCI_SERVICES_S3_GLOBAL_BUCKET_NAMESPACE"}, {"LifecycleSweepEnabled", "FLOCI_SERVICES_S3_LIFECYCLE_SWEEP_ENABLED"}, {"LifecycleSweepIntervalSeconds", "FLOCI_SERVICES_S3_LIFECYCLE_SWEEP_INTERVAL_SECONDS"}, {"RestoreCompletionDelaySeconds", "FLOCI_SERVICES_S3_RESTORE_COMPLETION_DELAY_SECONDS"}}},
		{"PIPES", DefaultPipesConfig(), []property{{"KafkaRestBridgeDefaultImage", "FLOCI_SERVICES_PIPES_KAFKA_REST_BRIDGE_DEFAULT_IMAGE"}, {"KafkaRestBridgeHostPortBase", "FLOCI_SERVICES_PIPES_KAFKA_REST_BRIDGE_HOST_PORT_BASE"}}},
		{"MSK", DefaultMskConfig(), []property{{"KafkaHostPortBase", "FLOCI_SERVICES_MSK_KAFKA_HOST_PORT_BASE"}, {"BootstrapHostname", "FLOCI_SERVICES_MSK_BOOTSTRAP_HOSTNAME"}, {"ScramReconciliationIntervalMs", "FLOCI_SERVICES_MSK_SCRAM_RECONCILIATION_INTERVAL_MS"}}},
		{"ECS", DefaultEcsConfig(), []property{{"DockerNetwork", "FLOCI_SERVICES_ECS_DOCKER_NETWORK"}, {"DefaultMemoryMb", "FLOCI_SERVICES_ECS_DEFAULT_MEMORY_MB"}, {"DefaultCpuUnits", "FLOCI_SERVICES_ECS_DEFAULT_CPU_UNITS"}, {"PublishAwsvpcPortsToHost", "FLOCI_SERVICES_ECS_PUBLISH_AWSVPC_PORTS_TO_HOST"}, {"HostVolumeRoots", "FLOCI_SERVICES_ECS_HOST_VOLUME_ROOTS"}, {"AllowUnsafeHostVolumes", "FLOCI_SERVICES_ECS_ALLOW_UNSAFE_HOST_VOLUMES"}, {"ReconcileContainersOnStartup", "FLOCI_SERVICES_ECS_RECONCILE_CONTAINERS_ON_STARTUP"}, {"ImagePullBehavior", "FLOCI_SERVICES_ECS_IMAGE_PULL_BEHAVIOR"}, {"TaskRoleCredentialsEnabled", "FLOCI_SERVICES_ECS_TASK_ROLE_CREDENTIALS_ENABLED"}, {"TaskRoleCredentialsTtlSeconds", "FLOCI_SERVICES_ECS_TASK_ROLE_CREDENTIALS_TTL_SECONDS"}, {"TaskRoleCredentialsPort", "FLOCI_SERVICES_ECS_TASK_ROLE_CREDENTIALS_PORT"}, {"TaskRoleCredentialsProxyImage", "FLOCI_SERVICES_ECS_TASK_ROLE_CREDENTIALS_PROXY_IMAGE"}, {"DynamicAwsvpcHostPorts", "FLOCI_SERVICES_ECS_DYNAMIC_AWSVPC_HOST_PORTS"}, {"HostPortBindAddress", "FLOCI_SERVICES_ECS_HOST_PORT_BIND_ADDRESS"}, {"AllowPrivilegedContainers", "FLOCI_SERVICES_ECS_ALLOW_PRIVILEGED_CONTAINERS"}}},
		{"KINESIS", DefaultKinesisConfig(), []property{{"ListShardsNextTokenTtlMillis", "FLOCI_SERVICES_KINESIS_LIST_SHARDS_NEXT_TOKEN_TTL_MILLIS"}, {"CreatingDelayMillis", "FLOCI_SERVICES_KINESIS_CREATING_DELAY_MILLIS"}, {"UpdatingDelayMillis", "FLOCI_SERVICES_KINESIS_UPDATING_DELAY_MILLIS"}}},
		{"OPENSEARCH", DefaultOpenSearchConfig(), []property{{"DataVolume", "FLOCI_SERVICES_OPENSEARCH_DATA_VOLUME"}, {"DockerNetwork", "FLOCI_SERVICES_OPENSEARCH_DOCKER_NETWORK"}}},
		{"GLUE", DefaultGlueConfig(), []property{{"JobRunDurationSeconds", "FLOCI_SERVICES_GLUE_JOB_RUN_DURATION_SECONDS"}, {"CrawlerRunDurationSeconds", "FLOCI_SERVICES_GLUE_CRAWLER_RUN_DURATION_SECONDS"}}},
		{"SQS", DefaultSqsConfig(), []property{{"ClearFifoDeduplicationCacheOnPurge", "FLOCI_SERVICES_SQS_CLEAR_FIFO_DEDUPLICATION_CACHE_ON_PURGE"}, {"ReceiptHandleSecret", "FLOCI_SERVICES_SQS_RECEIPT_HANDLE_SECRET"}, {"CloudwatchMetricsEnabled", "FLOCI_SERVICES_SQS_CLOUDWATCH_METRICS_ENABLED"}}},
		{"LAMBDA", DefaultLambdaConfig(), []property{{"DurableSweepEnabled", "FLOCI_SERVICES_LAMBDA_DURABLE_SWEEP_ENABLED"}, {"DurableSweepIntervalSeconds", "FLOCI_SERVICES_LAMBDA_DURABLE_SWEEP_INTERVAL_SECONDS"}, {"PollIntervalMs", "FLOCI_SERVICES_LAMBDA_POLL_INTERVAL_MS"}, {"ContainerIdleTimeoutSeconds", "FLOCI_SERVICES_LAMBDA_CONTAINER_IDLE_TIMEOUT_SECONDS"}, {"RegionConcurrencyLimit", "FLOCI_SERVICES_LAMBDA_REGION_CONCURRENCY_LIMIT"}, {"UnreservedConcurrencyMin", "FLOCI_SERVICES_LAMBDA_UNRESERVED_CONCURRENCY_MIN"}, {"AwsConfigPath", "FLOCI_SERVICES_LAMBDA_AWS_CONFIG_PATH"}, {"ExtraHosts", "FLOCI_SERVICES_LAMBDA_EXTRA_HOSTS"}, {"EcrBaseUri", "FLOCI_SERVICES_LAMBDA_ECR_BASE_URI"}, {"ContainerNamePrefix", "FLOCI_SERVICES_LAMBDA_CONTAINER_NAME_PREFIX"}, {"CodeVolumePopulateConcurrency", "FLOCI_SERVICES_LAMBDA_CODE_VOLUME_POPULATE_CONCURRENCY"}, {"ZipMaxEntries", "FLOCI_SERVICES_LAMBDA_ZIP_MAX_ENTRIES"}, {"AsyncRetryDelaySeconds", "FLOCI_SERVICES_LAMBDA_ASYNC_RETRY_DELAY_SECONDS"}, {"HonourArchitectures", "FLOCI_SERVICES_LAMBDA_HONOUR_ARCHITECTURES"}, {"WarmPoolMaxPerFunction", "FLOCI_SERVICES_LAMBDA_WARM_POOL_MAX_PER_FUNCTION"}, {"WarmPoolMaxTotal", "FLOCI_SERVICES_LAMBDA_WARM_POOL_MAX_TOTAL"}, {"DockerFlags", "FLOCI_SERVICES_LAMBDA_DOCKER_FLAGS"}, {"AcceptExternalLayerArns", "FLOCI_SERVICES_LAMBDA_ACCEPT_EXTERNAL_LAYER_ARNS"}, {"ReconcileContainersOnStartup", "FLOCI_SERVICES_LAMBDA_RECONCILE_CONTAINERS_ON_STARTUP"}, {"InitTimeoutSeconds", "FLOCI_SERVICES_LAMBDA_INIT_TIMEOUT_SECONDS"}, {"ContainerDrainTimeoutSeconds", "FLOCI_SERVICES_LAMBDA_CONTAINER_DRAIN_TIMEOUT_SECONDS"}}},
	}
	for _, tt := range cases {
		for _, p := range tt.fields {
			t.Run(tt.name+"/"+p.field, func(t *testing.T) {
				original := reflect.ValueOf(tt.config)
				ptr := reflect.New(original.Type())
				ptr.Elem().Set(original)
				field := ptr.Elem().FieldByName(p.field)
				want := ""
				if field.Kind() == reflect.Pointer {
					v := reflect.New(field.Type().Elem())
					field.Set(v)
					field = v.Elem()
				}
				switch field.Kind() {
				case reflect.Bool:
					field.SetBool(false)
					want = "false"
				case reflect.Int, reflect.Int64:
					field.SetInt(0)
					want = "0"
				case reflect.String:
					field.SetString("custom")
					want = "custom"
				case reflect.Slice:
					field.Set(reflect.ValueOf([]string{"first", "second"}))
					want = strings.Join([]string{"first", "second"}, ",")
				default:
					t.Fatalf("unexpectedkind%v", field.Kind())
				}
				c := newBuilder()
				ptr.Interface().(interface{ applyEnvVars(*FlociContainer) }).applyEnvVars(c)
				if got := c.envVars[p.key]; got != want {
					t.Fatalf("%s=%q want%q", p.key, got, want)
				}
			})
		}
	}
}
func TestExistingAWSPartialLiteralsOmitAdditiveDefaults(t *testing.T) {
	c := newBuilder()
	c.WithRdsConfig(RdsConfig{Enabled: true})
	if _, set := c.envVars["FLOCI_SERVICES_RDS_PROXY_MAX_CONNECTIONS"]; set {
		t.Fatal("old literal should keep emulator default")
	}
	cfg := DefaultRdsConfig()
	cfg.ProxyMaxConnections = value(0)
	c.WithRdsConfig(cfg)
	if c.envVars["FLOCI_SERVICES_RDS_PROXY_MAX_CONNECTIONS"] != "0" {
		t.Fatal("explicit zero lost")
	}
}
func TestNestedAWSSettingsAndOwnedFiles(t *testing.T) {
	c := newBuilder()
	cfg := DefaultEc2Config()
	cfg.AutoScaling = &Ec2AutoScalingConfig{Enabled: false}
	cfg.ImageCatalog = `{"images":[]}`
	cfg.ImageCatalogFile = "/tmp/custom-catalog.json"
	c.WithEc2Config(cfg)
	if c.envVars["FLOCI_SERVICES_AUTOSCALING_ENABLED"] != "false" {
		t.Fatal("independent AutoScaling switch not configured")
	}
	for range 2 {
		files := c.request().Files
		if len(files) != 1 {
			t.Fatal(files)
		}
		b, err := io.ReadAll(files[0].Reader)
		if err != nil || string(b) != cfg.ImageCatalog {
			t.Fatalf("%q %v", b, err)
		}
	}
	c.WithEc2Config(Ec2Config{})
	if len(c.request().Files) != 0 {
		t.Fatal("catalog retained after disable")
	}
	lambda := DefaultLambdaConfig()
	lambda.RuntimeImages = map[string]string{"python3.13": "example.test/lambda:python"}
	lambda.HotReload = &LambdaHotReloadConfig{Enabled: true, AllowedPaths: []string{"/src"}}
	lambda.ReactiveS3Sync = &LambdaReactiveS3SyncConfig{Enabled: false, Async: true}
	c.WithLambdaConfig(lambda)
	for key, want := range map[string]string{"FLOCI_SERVICES_LAMBDA_RUNTIME_IMAGES__PYTHON3_13__": "example.test/lambda:python", "FLOCI_SERVICES_LAMBDA_HOT_RELOAD_ALLOWED_PATHS": "/src", "FLOCI_SERVICES_LAMBDA_REACTIVE_S3_SYNC_ENABLED": "false", "FLOCI_SERVICES_LAMBDA_REACTIVE_S3_SYNC_ASYNC": "true"} {
		if got := c.envVars[key]; got != want {
			t.Fatalf("%s=%q want%q", key, got, want)
		}
	}
	c.WithLambdaConfig(LambdaConfig{})
	for key := range c.envVars {
		if strings.HasPrefix(key, "FLOCI_SERVICES_LAMBDA_RUNTIME_IMAGES_") {
			t.Fatal("old runtime image retained")
		}
	}
}
func TestEC2AndLoadBalancerPortsReplace(t *testing.T) {
	c := newPortTestBuilder()
	cfg := DefaultEc2Config()
	cfg.AppPortRangeStart = value(32000)
	cfg.AppPortsCount = value(2)
	c.WithEc2Config(cfg)
	for _, port := range []int{cfg.ImdsPort, 32000, 32001} {
		if _, ok := c.ports[port]; !ok {
			t.Fatal(fmt.Sprintf("port%d missing", port))
		}
	}
	c.WithEc2Config(Ec2Config{})
	if len(c.ports) != 1 {
		t.Fatal(c.ports)
	}
	c.WithElbV2Config(ElbV2Config{Enabled: true, ListenerPorts: []int{8080, 8081}})
	if len(c.ports) != 3 {
		t.Fatal(c.ports)
	}
	c.WithElbV2Config(ElbV2Config{})
	if len(c.ports) != 1 {
		t.Fatal(c.ports)
	}
}

func TestAutoScalingNilReplacementRemovesGeneratedSwitch(t *testing.T) {
	c := newBuilder()
	cfg := DefaultEc2Config()
	cfg.AutoScaling = &Ec2AutoScalingConfig{Enabled: false}
	c.WithEc2Config(cfg)
	c.WithEc2Config(Ec2Config{Enabled: true})
	if _, set := c.envVars["FLOCI_SERVICES_AUTOSCALING_ENABLED"]; set {
		t.Fatal("nil AutoScaling config retains earlier generated switch")
	}
}

func TestKafkaProxyRangesUseConfiguredCountAndClear(t *testing.T) {
	c := newBuilder()
	msk := DefaultMskConfig()
	msk.KafkaHostPortBase = value(19300)
	msk.KafkaHostPortsCount = value(3)
	c.WithMskConfig(msk)
	if c.envVars["FLOCI_SERVICES_MSK_KAFKA_HOST_PORT_MAX"] != "19302" {
		t.Fatal("MSK count missing")
	}
	c.WithMskConfig(MskConfig{})
	if _, set := c.envVars["FLOCI_SERVICES_MSK_KAFKA_HOST_PORT_MAX"]; set {
		t.Fatal("MSK max retained")
	}
	pipes := DefaultPipesConfig()
	pipes.KafkaRestBridgeHostPortBase = value(19500)
	pipes.KafkaRestBridgeHostPortsCount = value(2)
	c.WithPipesConfig(pipes)
	if c.envVars["FLOCI_SERVICES_PIPES_KAFKA_REST_BRIDGE_HOST_PORT_MAX"] != "19501" {
		t.Fatal("Pipes count missing")
	}
	c.WithPipesConfig(PipesConfig{})
	if _, set := c.envVars["FLOCI_SERVICES_PIPES_KAFKA_REST_BRIDGE_HOST_PORT_MAX"]; set {
		t.Fatal("Pipes max retained")
	}
}
