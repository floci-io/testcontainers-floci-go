package flociaws

import "strconv"

func boolStr(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

func intStr(i int) string { return strconv.Itoa(i) }

// AcmConfig configures the ACM (AWS Certificate Manager) service.
type AcmConfig struct {
	Enabled               bool
	ValidationWaitSeconds int
}

func DefaultAcmConfig() AcmConfig {
	return AcmConfig{Enabled: true, ValidationWaitSeconds: 0}
}

func (c AcmConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_ACM_ENABLED", boolStr(c.Enabled))
	t.withEnv("FLOCI_SERVICES_ACM_VALIDATION_WAIT_SECONDS", intStr(c.ValidationWaitSeconds))
}

// ApiGatewayConfig configures the API Gateway service.
type ApiGatewayConfig struct {
	Enabled bool

	VtlMaxLoops       *int
	VtlMaxOutputChars *int
	VtlTimeoutMillis  *int64
}

func DefaultApiGatewayConfig() ApiGatewayConfig {
	return ApiGatewayConfig{Enabled: true,
		VtlMaxLoops:       value[int](10000),
		VtlMaxOutputChars: value[int](1048576),
		VtlTimeoutMillis:  value[int64](5000),
	}
}

func (c ApiGatewayConfig) applyEnvVars(t *FlociContainer) {
	c.applyAdditionalEnvVars(t)

	t.withEnv("FLOCI_SERVICES_APIGATEWAY_ENABLED", boolStr(c.Enabled))
}

// ApiGatewayV2Config configures the API Gateway V2 service.
type ApiGatewayV2Config struct {
	Enabled bool
}

func DefaultApiGatewayV2Config() ApiGatewayV2Config { return ApiGatewayV2Config{Enabled: true} }

func (c ApiGatewayV2Config) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_APIGATEWAYV2_ENABLED", boolStr(c.Enabled))
}

// AppConfigConfig configures the AppConfig service.
type AppConfigConfig struct {
	Enabled bool
}

func DefaultAppConfigConfig() AppConfigConfig { return AppConfigConfig{Enabled: true} }

func (c AppConfigConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_APPCONFIG_ENABLED", boolStr(c.Enabled))
}

// AppConfigDataConfig configures the AppConfig Data service.
type AppConfigDataConfig struct {
	Enabled bool
}

func DefaultAppConfigDataConfig() AppConfigDataConfig { return AppConfigDataConfig{Enabled: true} }

func (c AppConfigDataConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_APPCONFIGDATA_ENABLED", boolStr(c.Enabled))
}

// AthenaConfig configures the Athena service.
type AthenaConfig struct {
	Enabled bool
	Mock    bool
	// DefaultImage sets the shared Duck backend image when nonempty. Empty leaves
	// the emulator default; Athena has no independent image setting.
	DefaultImage string
}

func DefaultAthenaConfig() AthenaConfig {
	return AthenaConfig{Enabled: true, Mock: false}
}

func (c AthenaConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_ATHENA_ENABLED", boolStr(c.Enabled))
	t.withEnv("FLOCI_SERVICES_ATHENA_MOCK", boolStr(c.Mock))
	delete(t.envVars, "FLOCI_SERVICES_DUCK_DEFAULT_IMAGE")
	if c.Enabled && c.DefaultImage != "" {
		t.withEnv("FLOCI_SERVICES_DUCK_DEFAULT_IMAGE", c.DefaultImage)
	}
}

// BedrockRuntimeConfig configures the Bedrock Runtime service.
type BedrockRuntimeConfig struct {
	Enabled bool

	Backend                     string
	ProxyUrl                    string
	ProxyApiKey                 string
	ProxyDefaultModel           string
	ProxyModelMapping           string
	ProxyPassthrough            *bool
	ProxyRequestTimeoutSeconds  *int
	ProxyErrorBodyTimeoutMillis *int
}

func DefaultBedrockRuntimeConfig() BedrockRuntimeConfig {
	return BedrockRuntimeConfig{Enabled: true,
		Backend:                     "stub",
		ProxyPassthrough:            value[bool](false),
		ProxyRequestTimeoutSeconds:  value[int](60),
		ProxyErrorBodyTimeoutMillis: value[int](1000),
	}
}

func (c BedrockRuntimeConfig) applyEnvVars(t *FlociContainer) {
	c.applyAdditionalEnvVars(t)

	t.withEnv("FLOCI_SERVICES_BEDROCK_RUNTIME_ENABLED", boolStr(c.Enabled))
}

// CloudFormationConfig configures the CloudFormation service.
type CloudFormationConfig struct {
	Enabled bool

	DeletedStackRetentionSeconds      *int64
	AllowStubLambdaCode               *bool
	AllowStubUnsupportedResourceTypes *bool
}

func DefaultCloudFormationConfig() CloudFormationConfig {
	return CloudFormationConfig{Enabled: true,
		DeletedStackRetentionSeconds:      value[int64](30),
		AllowStubLambdaCode:               value[bool](false),
		AllowStubUnsupportedResourceTypes: value[bool](true),
	}
}

func (c CloudFormationConfig) applyEnvVars(t *FlociContainer) {
	c.applyAdditionalEnvVars(t)

	t.withEnv("FLOCI_SERVICES_CLOUDFORMATION_ENABLED", boolStr(c.Enabled))
}

// CloudWatchLogsConfig configures the CloudWatch Logs service.
type CloudWatchLogsConfig struct {
	Enabled           bool
	MaxEventsPerQuery int

	QueryCompletionDelayMs *int64
	MaxStoredEvents        *int
}

func DefaultCloudWatchLogsConfig() CloudWatchLogsConfig {
	return CloudWatchLogsConfig{Enabled: true, MaxEventsPerQuery: 10000,
		QueryCompletionDelayMs: value[int64](0),
		MaxStoredEvents:        value[int](20000),
	}
}

func (c CloudWatchLogsConfig) applyEnvVars(t *FlociContainer) {
	c.applyAdditionalEnvVars(t)

	t.withEnv("FLOCI_SERVICES_CLOUDWATCHLOGS_ENABLED", boolStr(c.Enabled))
	t.withEnv("FLOCI_SERVICES_CLOUDWATCHLOGS_MAX_EVENTS_PER_QUERY", intStr(c.MaxEventsPerQuery))
}

// CloudWatchMetricsConfig configures the CloudWatch Metrics service.
type CloudWatchMetricsConfig struct {
	Enabled bool

	// MaxStoredDatapoints bounds the datapoints kept per account in each namespace a service
	// publishes by itself, such as AWS/SQS; the oldest go first. 0 or less keeps them all.
	MaxStoredDatapoints *int
}

func DefaultCloudWatchMetricsConfig() CloudWatchMetricsConfig {
	return CloudWatchMetricsConfig{Enabled: true,
		MaxStoredDatapoints: value[int](100000),
	}
}

func (c CloudWatchMetricsConfig) applyEnvVars(t *FlociContainer) {
	c.applyAdditionalEnvVars(t)

	t.withEnv("FLOCI_SERVICES_CLOUDWATCHMETRICS_ENABLED", boolStr(c.Enabled))
}

// CodeBuildConfig configures the CodeBuild service.
type CodeBuildConfig struct {
	Enabled bool

	DockerNetwork string
}

func DefaultCodeBuildConfig() CodeBuildConfig { return CodeBuildConfig{Enabled: true} }

func (c CodeBuildConfig) applyEnvVars(t *FlociContainer) {
	c.applyAdditionalEnvVars(t)

	t.withEnv("FLOCI_SERVICES_CODEBUILD_ENABLED", boolStr(c.Enabled))
}

// CodeDeployConfig configures the CodeDeploy service.
type CodeDeployConfig struct {
	Enabled bool
}

func DefaultCodeDeployConfig() CodeDeployConfig { return CodeDeployConfig{Enabled: true} }

func (c CodeDeployConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_CODEDEPLOY_ENABLED", boolStr(c.Enabled))
}

// CognitoConfig configures the Cognito service.
type CognitoConfig struct {
	Enabled bool

	EnforceTokenValidityLimits *bool
	GoogleIssuer               string
}

func DefaultCognitoConfig() CognitoConfig {
	return CognitoConfig{Enabled: true,
		EnforceTokenValidityLimits: value[bool](true),
		GoogleIssuer:               "https://accounts.google.com",
	}
}

func (c CognitoConfig) applyEnvVars(t *FlociContainer) {
	c.applyAdditionalEnvVars(t)

	t.withEnv("FLOCI_SERVICES_COGNITO_ENABLED", boolStr(c.Enabled))
}

// DynamoDbConfig configures the DynamoDB service.
type DynamoDbConfig struct {
	Enabled bool

	VectorIndexAllocationSeconds *int
	VectorIndexBackfillSeconds   *int
	Backend                      string
	LocalEndpoint                string
	LocalConnectTimeoutSeconds   *int
	LocalRequestTimeoutSeconds   *int
	LatestRestorableLagSeconds   *int
	// StreamShardCount is the number of open shards in each stream of the native engine.
	StreamShardCount *int
	// StreamShardRolloverSeconds is how long a stream shard stays open before a child shard
	// takes its keys; 0 keeps shards open.
	StreamShardRolloverSeconds *int64
	// StreamIteratorExpiryEnabled expires a shard iterator 15 minutes after it is returned, as AWS does.
	StreamIteratorExpiryEnabled *bool
	// StreamRetentionEnabled keeps stream records, and closed shards, for 24 hours as AWS does.
	StreamRetentionEnabled *bool
	// StreamMaxRecords is the most records a stream of the native engine keeps across its shards.
	StreamMaxRecords *int
	// TransactionConflictsEnabled emulates the transaction conflicts DynamoDB reports under
	// contention. Native backend only.
	TransactionConflictsEnabled *bool
	// RandomizeAttributeOrder returns attributes and map keys in a new order on each call, where
	// AWS does; false keeps the stored order. Native backend only.
	RandomizeAttributeOrder *bool
}

func DefaultDynamoDbConfig() DynamoDbConfig {
	return DynamoDbConfig{Enabled: true,
		VectorIndexAllocationSeconds: value[int](4),
		VectorIndexBackfillSeconds:   value[int](10),
		Backend:                      "native",
		LocalConnectTimeoutSeconds:   value[int](2),
		LocalRequestTimeoutSeconds:   value[int](10),
		LatestRestorableLagSeconds:   value[int](300),
		StreamShardCount:             value[int](1),
		StreamShardRolloverSeconds:   value[int64](0),
		StreamIteratorExpiryEnabled:  value[bool](false),
		StreamRetentionEnabled:       value[bool](false),
		StreamMaxRecords:             value[int](1000),
		TransactionConflictsEnabled:  value[bool](false),
		RandomizeAttributeOrder:      value[bool](true),
	}
}

func (c DynamoDbConfig) applyEnvVars(t *FlociContainer) {
	c.applyAdditionalEnvVars(t)

	t.withEnv("FLOCI_SERVICES_DYNAMODB_ENABLED", boolStr(c.Enabled))
}

// Ec2Config configures the EC2 service.
type Ec2Config struct {
	Enabled                         bool
	Mock                            bool
	ImdsPort                        int
	AutoScaling                     *Ec2AutoScalingConfig
	AppPortsCount                   *int
	ImageCatalog                    string
	MockPublicAddresses             string
	SshPortRangeStart               *int
	SshPortRangeEnd                 *int
	PublishSecurityGroupPorts       *bool
	AppPortRangeStart               *int
	MaxPublishedPortsPerInstance    *int
	SocatImage                      string
	AwsFaithfulPrivateIp            *bool
	ContainerIpsRoutable            *bool
	ImageCatalogFile                string
	ReconcileContainersOnStartup    *bool
	VolumeBlockDevices              *bool
	VolumeHelperImage               string
	InstanceResourceLimits          *bool
	VpcNetworksEnabled              *bool
	VpcNetworksFallbackPool         string
	VpcNetworksFallbackPrefixLength *int
	VpcNetworksReconcileOnStartup   *bool
	VpcNetworksDriver               string
	ManagedPrefixListCatalogPath    string
	EnforceVcpuQuotas               *bool
	PublicIpFromServiceNetwork      *bool
	MockPublicAddress               string
}

func DefaultEc2Config() Ec2Config {
	return Ec2Config{AutoScaling: &Ec2AutoScalingConfig{Enabled: true}, MockPublicAddresses: "none", Enabled: true, Mock: false, ImdsPort: 9169,
		SshPortRangeStart:               value[int](2200),
		SshPortRangeEnd:                 value[int](2299),
		PublishSecurityGroupPorts:       value[bool](true),
		AppPortRangeStart:               value[int](30000),
		SocatImage:                      "alpine/socat",
		AwsFaithfulPrivateIp:            value[bool](false),
		ReconcileContainersOnStartup:    value[bool](true),
		VolumeBlockDevices:              value[bool](true),
		VolumeHelperImage:               "alpine:3.21",
		InstanceResourceLimits:          value[bool](true),
		VpcNetworksEnabled:              value[bool](true),
		VpcNetworksFallbackPool:         "10.240.0.0/12",
		VpcNetworksFallbackPrefixLength: value[int](16),
		VpcNetworksReconcileOnStartup:   value[bool](true),
		VpcNetworksDriver:               "bridge",
		EnforceVcpuQuotas:               value[bool](false),
		PublicIpFromServiceNetwork:      value[bool](false),
	}
}

func (c Ec2Config) applyEnvVars(t *FlociContainer) {
	if c.ImageCatalog != "" && c.ImageCatalogFile == "" {
		c.ImageCatalogFile = "/tmp/floci-ec2-image-catalog.json"
	}
	t.setServiceFile("EC2", c.Enabled, c.ImageCatalogFile, c.ImageCatalog)
	c.applyNestedSettings(t)

	c.applyAdditionalEnvVars(t)

	t.withEnv("FLOCI_SERVICES_EC2_ENABLED", boolStr(c.Enabled))
	t.withEnv("FLOCI_SERVICES_EC2_MOCK", boolStr(c.Mock))
	t.withEnv("FLOCI_SERVICES_EC2_IMDS_PORT", intStr(c.ImdsPort))
}

// EcrConfig configures the ECR service.
// When enabled, ports [RegistryBasePort, RegistryBasePort+RegistryPortCount) are exposed.
type EcrConfig struct {
	Enabled           bool
	RegistryImage     string
	RegistryBasePort  int
	RegistryPortCount int
	// ExposeRegistryPorts publishes ports [RegistryBasePort,
	// RegistryBasePort+RegistryPortCount) to the host. Enable it only when the
	// registry must be reachable from the host: every published port adds load
	// to Docker's port forwarder, and publishing hundreds by default makes
	// container startup slow and flaky.
	ExposeRegistryPorts bool

	RegistryContainerName string
	TlsEnabled            *bool
	UriStyle              string
	DockerNetwork         string
	TlsUri                *bool
	PreferLocalImages     *bool
	// LifecycleSweepEnabled runs the background sweep that applies repository lifecycle policies.
	LifecycleSweepEnabled *bool
	// LifecycleSweepIntervalSeconds is how often the lifecycle sweep runs.
	LifecycleSweepIntervalSeconds *int64
}

func DefaultEcrConfig() EcrConfig {
	return EcrConfig{
		Enabled:               true,
		RegistryImage:         "registry:2",
		RegistryBasePort:      5100,
		RegistryPortCount:     100,
		RegistryContainerName: "floci-ecr-registry",
		TlsEnabled:            value[bool](false),
		UriStyle:              "hostname",
		TlsUri:                value[bool](false),
		PreferLocalImages:     value[bool](true),

		LifecycleSweepEnabled:         value[bool](true),
		LifecycleSweepIntervalSeconds: value[int64](60),
	}
}

func (c EcrConfig) applyEnvVars(t *FlociContainer) {
	c.applyAdditionalEnvVars(t)

	t.withEnv("FLOCI_SERVICES_ECR_ENABLED", boolStr(c.Enabled))
	t.withEnv("FLOCI_SERVICES_ECR_REGISTRY_IMAGE", c.RegistryImage)
	t.withEnv("FLOCI_SERVICES_ECR_REGISTRY_BASE_PORT", intStr(c.RegistryBasePort))
}

func (c EcrConfig) applyExposedPorts(t *FlociContainer) {
	if c.ExposeRegistryPorts {
		for i := range c.RegistryPortCount {
			t.withPort(c.RegistryBasePort + i)
		}
	}
}

// EcsConfig configures the ECS service.
type EcsConfig struct {
	Enabled bool
	Mock    bool

	DockerNetwork                 string
	DefaultMemoryMb               *int
	DefaultCpuUnits               *int
	PublishAwsvpcPortsToHost      *bool
	HostVolumeRoots               []string
	AllowUnsafeHostVolumes        *bool
	ReconcileContainersOnStartup  *bool
	ImagePullBehavior             string
	TaskRoleCredentialsEnabled    *bool
	TaskRoleCredentialsTtlSeconds *int64
	TaskRoleCredentialsPort       *int
	TaskRoleCredentialsProxyImage string
	DynamicAwsvpcHostPorts        *bool
	HostPortBindAddress           string
	AllowPrivilegedContainers     *bool
	// SharedTaskNetwork gives the containers of an awsvpc task one network namespace, so they
	// reach each other on localhost as on Fargate.
	SharedTaskNetwork *bool
}

func DefaultEcsConfig() EcsConfig {
	return EcsConfig{Enabled: true, Mock: false,
		DefaultMemoryMb:               value[int](512),
		DefaultCpuUnits:               value[int](256),
		PublishAwsvpcPortsToHost:      value[bool](false),
		AllowUnsafeHostVolumes:        value[bool](false),
		ReconcileContainersOnStartup:  value[bool](true),
		ImagePullBehavior:             "default",
		TaskRoleCredentialsEnabled:    value[bool](false),
		TaskRoleCredentialsTtlSeconds: value[int64](21600),
		TaskRoleCredentialsPort:       value[int](51679),
		TaskRoleCredentialsProxyImage: "floci/network-helper:local",
		DynamicAwsvpcHostPorts:        value[bool](false),
		HostPortBindAddress:           "127.0.0.1",
		AllowPrivilegedContainers:     value[bool](false),
		SharedTaskNetwork:             value[bool](false),
	}
}

func (c EcsConfig) applyEnvVars(t *FlociContainer) {
	c.applyAdditionalEnvVars(t)

	t.withEnv("FLOCI_SERVICES_ECS_ENABLED", boolStr(c.Enabled))
	t.withEnv("FLOCI_SERVICES_ECS_MOCK", boolStr(c.Mock))
}

// EksConfig configures the EKS service.
// Set ExposeApiServerPorts=true to reach cluster API servers from the host.
type EksConfig struct {
	Enabled            bool
	Mock               bool
	Provider           string
	DefaultImage       string
	ApiServerBasePort  int
	ApiServerPortCount int
	// ExposeApiServerPorts publishes ports [ApiServerBasePort,
	// ApiServerBasePort+ApiServerPortCount) to the host.
	ExposeApiServerPorts bool

	DockerNetwork       string
	EndpointMode        string
	IamAuthWebhook      *bool
	EcrRegistryMirror   *bool
	DisableCni          *bool
	DefaultStorageClass *bool
	MaxMemoryMib        *int
	MaxVcpus            *int
	ImageTemplate       string
	Imds                *bool
	ImdsPodNetwork      *bool
	IrsaSigningKey      *bool
	PodIdentityWebhook  *bool
	EmbeddedDns         *bool
	VpcRouteProgramming *bool
	NodeInstanceType    string
	EndpointHost        string
	// BlockStorageProvisionerImage is the local-path provisioner image that serves EKS Auto
	// Mode block storage.
	BlockStorageProvisionerImage string
	// BlockStorageHelperImage is the image of the helper pods the block storage provisioner runs.
	BlockStorageHelperImage string
	// VpcPodNetwork gives pods addresses from IPv4 /28 prefixes of their node's subnet.
	VpcPodNetwork *bool
	// VpcPodPrefixes is how many /28 prefixes a node holds with VpcPodNetwork; Floci refuses
	// to start unless it is between 1 and 16 while the VPC pod network is on.
	VpcPodPrefixes *int
}

func DefaultEksConfig() EksConfig {
	return EksConfig{
		Enabled:             true,
		Mock:                false,
		Provider:            "k3s",
		DefaultImage:        "rancher/k3s:latest",
		ApiServerBasePort:   6500,
		ApiServerPortCount:  100,
		EndpointMode:        "host",
		IamAuthWebhook:      value[bool](true),
		EcrRegistryMirror:   value[bool](true),
		DisableCni:          value[bool](false),
		DefaultStorageClass: value[bool](false),
		MaxMemoryMib:        value[int](0),
		MaxVcpus:            value[int](0),
		Imds:                value[bool](false),
		ImdsPodNetwork:      value[bool](false),
		IrsaSigningKey:      value[bool](true),
		PodIdentityWebhook:  value[bool](true),
		EmbeddedDns:         value[bool](true),
		VpcRouteProgramming: value[bool](true),

		BlockStorageProvisionerImage: "rancher/local-path-provisioner:v0.0.35",
		BlockStorageHelperImage:      "rancher/mirrored-library-busybox:1.37.0",
		VpcPodNetwork:                value[bool](false),
		VpcPodPrefixes:               value[int](2),
	}
}

func (c EksConfig) applyEnvVars(t *FlociContainer) {
	c.applyAdditionalEnvVars(t)

	t.withEnv("FLOCI_SERVICES_EKS_ENABLED", boolStr(c.Enabled))
	t.withEnv("FLOCI_SERVICES_EKS_MOCK", boolStr(c.Mock))
	t.withEnv("FLOCI_SERVICES_EKS_PROVIDER", c.Provider)
	t.withEnv("FLOCI_SERVICES_EKS_DEFAULT_IMAGE", c.DefaultImage)
	t.withEnv("FLOCI_SERVICES_EKS_API_SERVER_BASE_PORT", intStr(c.ApiServerBasePort))
}

func (c EksConfig) applyExposedPorts(t *FlociContainer) {
	if c.ExposeApiServerPorts {
		for i := range c.ApiServerPortCount {
			t.withPort(c.ApiServerBasePort + i)
		}
	}
}

// ElastiCacheConfig configures the ElastiCache service.
// Set ExposeProxyPorts=true to reach cache proxies from the host.
type ElastiCacheConfig struct {
	Enabled        bool
	DefaultImage   string
	ProxyBasePort  int
	ProxyPortCount int
	// ExposeProxyPorts publishes ports [ProxyBasePort,
	// ProxyBasePort+ProxyPortCount) to the host.
	ExposeProxyPorts bool

	DefaultMemcachedImage   string
	DockerNetwork           string
	ClusterAnnounceHostname string
	// ShellLessBackend starts and snapshots Redis and Valkey replication groups the way an
	// image with no shell and no CLI needs. Never inferred from the image name.
	ShellLessBackend *bool
	// ShellLessBackendDbfilename is the snapshot file the server loads from its data directory.
	ShellLessBackendDbfilename string
}

func DefaultElastiCacheConfig() ElastiCacheConfig {
	return ElastiCacheConfig{
		Enabled:               true,
		DefaultImage:          "valkey/valkey:8",
		ProxyBasePort:         6379,
		ProxyPortCount:        21,
		DefaultMemcachedImage: "memcached:1.6",

		ShellLessBackend:           value[bool](false),
		ShellLessBackendDbfilename: "dump.rdb",
	}
}

func (c ElastiCacheConfig) applyEnvVars(t *FlociContainer) {
	c.applyAdditionalEnvVars(t)

	t.withEnv("FLOCI_SERVICES_ELASTICACHE_ENABLED", boolStr(c.Enabled))
	t.withEnv("FLOCI_SERVICES_ELASTICACHE_DEFAULT_IMAGE", c.DefaultImage)
	t.withEnv("FLOCI_SERVICES_ELASTICACHE_PROXY_BASE_PORT", intStr(c.ProxyBasePort))
}

func (c ElastiCacheConfig) applyExposedPorts(t *FlociContainer) {
	if c.ExposeProxyPorts {
		for i := range c.ProxyPortCount {
			t.withPort(c.ProxyBasePort + i)
		}
	}
}

// ElbV2Config configures the ELBv2 service.
type ElbV2Config struct {
	Enabled                        bool
	Mock                           bool
	ListenerPorts                  []int
	BackendKeepAlive               *bool
	BackendKeepAliveTimeoutSeconds *int
	// AlbZoneRule is the minimum-zone policy for Application Load Balancer subnets:
	// ElbV2AlbZoneRuleAws ("aws") requires two Availability Zones as AWS does,
	// ElbV2AlbZoneRuleAllowSingleZone ("allow-single-zone") permits one.
	AlbZoneRule string
}

// Values of ElbV2Config.AlbZoneRule.
const (
	ElbV2AlbZoneRuleAws             = "aws"
	ElbV2AlbZoneRuleAllowSingleZone = "allow-single-zone"
)

func DefaultElbV2Config() ElbV2Config {
	return ElbV2Config{Enabled: true, Mock: false,
		BackendKeepAlive:               value[bool](true),
		BackendKeepAliveTimeoutSeconds: value[int](60),
		AlbZoneRule:                    ElbV2AlbZoneRuleAws,
	}
}

func (c ElbV2Config) applyEnvVars(t *FlociContainer) {
	c.applyNestedSettings(t)

	c.applyAdditionalEnvVars(t)

	t.withEnv("FLOCI_SERVICES_ELBV2_ENABLED", boolStr(c.Enabled))
	t.withEnv("FLOCI_SERVICES_ELBV2_MOCK", boolStr(c.Mock))
}

// EventBridgeConfig configures the EventBridge service.
type EventBridgeConfig struct {
	Enabled bool
}

func DefaultEventBridgeConfig() EventBridgeConfig { return EventBridgeConfig{Enabled: true} }

func (c EventBridgeConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_EVENTBRIDGE_ENABLED", boolStr(c.Enabled))
}

// FirehoseConfig configures the Kinesis Data Firehose service.
type FirehoseConfig struct {
	Enabled bool

	TickIntervalSeconds *int64
	FlushRecordCount    *int
	StagingBucket       string
}

func DefaultFirehoseConfig() FirehoseConfig {
	return FirehoseConfig{Enabled: true,
		TickIntervalSeconds: value[int64](1),
		FlushRecordCount:    value[int](0),
		StagingBucket:       "floci-firehose-staging",
	}
}

func (c FirehoseConfig) applyEnvVars(t *FlociContainer) {
	c.applyAdditionalEnvVars(t)

	t.withEnv("FLOCI_SERVICES_FIREHOSE_ENABLED", boolStr(c.Enabled))
}

// GlueConfig configures the Glue service.
type GlueConfig struct {
	Enabled bool

	JobRunDurationSeconds     *int
	CrawlerRunDurationSeconds *int
	// RunnerMode is how a Spark (glueetl) job run executes: "immediate" runs no script,
	// "docker" runs it in a container of Image, which needs the Docker socket.
	RunnerMode string
	// Image is the image a docker job run uses.
	Image string
	// DockerNetwork is the Docker network a docker job run's container joins.
	DockerNetwork string
}

func DefaultGlueConfig() GlueConfig {
	return GlueConfig{Enabled: true,
		JobRunDurationSeconds:     value[int](0),
		CrawlerRunDurationSeconds: value[int](0),
		RunnerMode:                "immediate",
		Image:                     "public.ecr.aws/glue/aws-glue-libs:5",
	}
}

func (c GlueConfig) applyEnvVars(t *FlociContainer) {
	c.applyAdditionalEnvVars(t)

	t.withEnv("FLOCI_SERVICES_GLUE_ENABLED", boolStr(c.Enabled))
}

// IamConfig configures the IAM service.
type IamConfig struct {
	Enabled            bool
	EnforcementEnabled bool

	SeedDeployerPrincipal *bool
	AccountAlias          string
	// SeedDeployerAccessKeyId is the access key ID of the seeded deployer's key. The default
	// "floci" is shorter than IAM's 16 characters, so the key cannot be deleted or updated;
	// Floci refuses to start with any other value outside 16 to 128 word characters.
	SeedDeployerAccessKeyId string
	// PartnerPermissionBoundariesPath is the container path of a JSON file with the permissions
	// boundaries AWS registers for a delegation partner. The file must exist in the container.
	PartnerPermissionBoundariesPath string
}

func DefaultIamConfig() IamConfig {
	return IamConfig{Enabled: true, EnforcementEnabled: false,
		SeedDeployerPrincipal:   value[bool](false),
		SeedDeployerAccessKeyId: "floci",
	}
}

func (c IamConfig) applyEnvVars(t *FlociContainer) {
	c.applyAdditionalEnvVars(t)

	t.withEnv("FLOCI_SERVICES_IAM_ENABLED", boolStr(c.Enabled))
	t.withEnv("FLOCI_SERVICES_IAM_ENFORCEMENT_ENABLED", boolStr(c.EnforcementEnabled))
}

// KinesisConfig configures the Kinesis service.
type KinesisConfig struct {
	Enabled bool

	ListShardsNextTokenTtlMillis *int64
	CreatingDelayMillis          *int64
	UpdatingDelayMillis          *int64
}

func DefaultKinesisConfig() KinesisConfig {
	return KinesisConfig{Enabled: true,
		ListShardsNextTokenTtlMillis: value[int64](300000),
		CreatingDelayMillis:          value[int64](0),
		UpdatingDelayMillis:          value[int64](0),
	}
}

func (c KinesisConfig) applyEnvVars(t *FlociContainer) {
	c.applyAdditionalEnvVars(t)

	t.withEnv("FLOCI_SERVICES_KINESIS_ENABLED", boolStr(c.Enabled))
}

// KmsConfig configures the KMS service.
type KmsConfig struct {
	Enabled bool
}

func DefaultKmsConfig() KmsConfig { return KmsConfig{Enabled: true} }

func (c KmsConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_KMS_ENABLED", boolStr(c.Enabled))
}

// LambdaConfig configures the Lambda service.
// Set ExposeRuntimePorts=true and WithDedicatedNetwork() to invoke Lambdas from the host.
type LambdaConfig struct {
	Enabled                       bool
	DefaultMemoryMb               int
	DefaultTimeoutSeconds         int
	Ephemeral                     bool
	HotReloadEnabled              bool
	RuntimeApiBasePort            int
	RuntimeApiPortCount           int
	ExposeRuntimePorts            bool
	DockerNetwork                 string
	HotReload                     *LambdaHotReloadConfig
	ReactiveS3Sync                *LambdaReactiveS3SyncConfig
	RuntimeImages                 map[string]string
	DurableSweepEnabled           *bool
	DurableSweepIntervalSeconds   *int64
	PollIntervalMs                *int
	ContainerIdleTimeoutSeconds   *int
	RegionConcurrencyLimit        *int
	UnreservedConcurrencyMin      *int
	AwsConfigPath                 string
	ExtraHosts                    []string
	EcrBaseUri                    string
	ContainerNamePrefix           string
	CodeVolumePopulateConcurrency *int
	ZipMaxEntries                 *int
	AsyncRetryDelaySeconds        *int
	HonourArchitectures           *bool
	WarmPoolMaxPerFunction        *int
	WarmPoolMaxTotal              *int
	DockerFlags                   string
	AcceptExternalLayerArns       *bool
	ReconcileContainersOnStartup  *bool
	InitTimeoutSeconds            *int
	ContainerDrainTimeoutSeconds  *int
}

func DefaultLambdaConfig() LambdaConfig {
	return LambdaConfig{ReactiveS3Sync: &LambdaReactiveS3SyncConfig{Enabled: true},
		Enabled:                      true,
		DefaultMemoryMb:              128,
		DefaultTimeoutSeconds:        3,
		Ephemeral:                    false,
		HotReloadEnabled:             false,
		RuntimeApiBasePort:           9200,
		RuntimeApiPortCount:          100,
		ExposeRuntimePorts:           false,
		DurableSweepEnabled:          value[bool](true),
		DurableSweepIntervalSeconds:  value[int64](1),
		PollIntervalMs:               value[int](1000),
		ContainerIdleTimeoutSeconds:  value[int](300),
		RegionConcurrencyLimit:       value[int](1000),
		UnreservedConcurrencyMin:     value[int](100),
		EcrBaseUri:                   "public.ecr.aws",
		ZipMaxEntries:                value[int](100000),
		AsyncRetryDelaySeconds:       value[int](60),
		HonourArchitectures:          value[bool](false),
		WarmPoolMaxTotal:             value[int](0),
		AcceptExternalLayerArns:      value[bool](false),
		ReconcileContainersOnStartup: value[bool](true),
		InitTimeoutSeconds:           value[int](10),
		ContainerDrainTimeoutSeconds: value[int](15),
	}
}

func (c LambdaConfig) applyEnvVars(t *FlociContainer) {
	c.applyNestedSettings(t)

	c.applyAdditionalEnvVars(t)

	t.withEnv("FLOCI_SERVICES_LAMBDA_ENABLED", boolStr(c.Enabled))
	t.withEnv("FLOCI_SERVICES_LAMBDA_DEFAULT_MEMORY_MB", intStr(c.DefaultMemoryMb))
	t.withEnv("FLOCI_SERVICES_LAMBDA_DEFAULT_TIMEOUT_SECONDS", intStr(c.DefaultTimeoutSeconds))
	t.withEnv("FLOCI_SERVICES_LAMBDA_EPHEMERAL", boolStr(c.Ephemeral))
	hotReload := c.HotReloadEnabled
	if c.HotReload != nil {
		hotReload = c.HotReload.Enabled
	}
	t.withEnv("FLOCI_SERVICES_LAMBDA_HOT_RELOAD_ENABLED", boolStr(hotReload))
	t.withEnv("FLOCI_SERVICES_LAMBDA_RUNTIME_API_BASE_PORT", intStr(c.RuntimeApiBasePort))
	if c.DockerNetwork != "" {
		t.withEnv("FLOCI_SERVICES_LAMBDA_DOCKER_NETWORK", c.DockerNetwork)
	}
}

func (c LambdaConfig) applyExposedPorts(t *FlociContainer) {
	if c.ExposeRuntimePorts {
		for i := range c.RuntimeApiPortCount {
			t.withPort(c.RuntimeApiBasePort + i)
		}
	}
}

// MskConfig configures the MSK (Managed Streaming for Kafka) service.
type MskConfig struct {
	Enabled                       bool
	Mock                          bool
	DefaultImage                  string
	KafkaHostPortsCount           *int
	KafkaHostPortBase             *int
	BootstrapHostname             string
	ScramReconciliationIntervalMs *int64
}

func DefaultMskConfig() MskConfig {
	return MskConfig{KafkaHostPortsCount: value(10), Enabled: true, Mock: false, DefaultImage: "redpandadata/redpanda:latest",
		KafkaHostPortBase:             value[int](9300),
		ScramReconciliationIntervalMs: value[int64](5000),
	}
}

func (c MskConfig) applyEnvVars(t *FlociContainer) {
	delete(t.envVars, "FLOCI_SERVICES_MSK_KAFKA_HOST_PORT_MAX")
	if v := maxPort(c.KafkaHostPortBase, c.KafkaHostPortsCount); c.Enabled && v != "" {
		t.withEnv("FLOCI_SERVICES_MSK_KAFKA_HOST_PORT_MAX", v)
	}
	c.applyAdditionalEnvVars(t)

	t.withEnv("FLOCI_SERVICES_MSK_ENABLED", boolStr(c.Enabled))
	t.withEnv("FLOCI_SERVICES_MSK_MOCK", boolStr(c.Mock))
	t.withEnv("FLOCI_SERVICES_MSK_DEFAULT_IMAGE", c.DefaultImage)
}

// OpenSearchConfig configures the OpenSearch service.
// Set ExposeProxyPorts=true to reach OpenSearch proxies from the host.
type OpenSearchConfig struct {
	Enabled        bool
	Mock           bool
	DefaultImage   string
	ProxyBasePort  int
	ProxyPortCount int
	// ExposeProxyPorts publishes ports [ProxyBasePort,
	// ProxyBasePort+ProxyPortCount) to the host.
	ExposeProxyPorts bool

	DataVolume    string
	DockerNetwork string
}

func DefaultOpenSearchConfig() OpenSearchConfig {
	return OpenSearchConfig{
		Enabled:        true,
		Mock:           false,
		DefaultImage:   "opensearchproject/opensearch:2",
		ProxyBasePort:  9400,
		ProxyPortCount: 100,
	}
}

func (c OpenSearchConfig) applyEnvVars(t *FlociContainer) {
	c.applyAdditionalEnvVars(t)

	t.withEnv("FLOCI_SERVICES_OPENSEARCH_ENABLED", boolStr(c.Enabled))
	t.withEnv("FLOCI_SERVICES_OPENSEARCH_MOCK", boolStr(c.Mock))
	t.withEnv("FLOCI_SERVICES_OPENSEARCH_DEFAULT_IMAGE", c.DefaultImage)
	t.withEnv("FLOCI_SERVICES_OPENSEARCH_PROXY_BASE_PORT", intStr(c.ProxyBasePort))
}

func (c OpenSearchConfig) applyExposedPorts(t *FlociContainer) {
	if c.ExposeProxyPorts {
		for i := range c.ProxyPortCount {
			t.withPort(c.ProxyBasePort + i)
		}
	}
}

// PipesConfig configures the Pipes service.
type PipesConfig struct {
	Enabled                       bool
	KafkaRestBridgeHostPortsCount *int
	KafkaRestBridgeDefaultImage   string
	KafkaRestBridgeHostPortBase   *int
}

func DefaultPipesConfig() PipesConfig {
	return PipesConfig{KafkaRestBridgeHostPortsCount: value(10), Enabled: true,
		KafkaRestBridgeDefaultImage: "ghcr.io/aiven-open/karapace:latest",
		KafkaRestBridgeHostPortBase: value[int](9500),
	}
}

func (c PipesConfig) applyEnvVars(t *FlociContainer) {
	delete(t.envVars, "FLOCI_SERVICES_PIPES_KAFKA_REST_BRIDGE_HOST_PORT_MAX")
	if v := maxPort(c.KafkaRestBridgeHostPortBase, c.KafkaRestBridgeHostPortsCount); c.Enabled && v != "" {
		t.withEnv("FLOCI_SERVICES_PIPES_KAFKA_REST_BRIDGE_HOST_PORT_MAX", v)
	}
	c.applyAdditionalEnvVars(t)

	t.withEnv("FLOCI_SERVICES_PIPES_ENABLED", boolStr(c.Enabled))
}

// RdsConfig configures the RDS service.
// Set ExposeProxyPorts=true for direct DB access from the host.
type RdsConfig struct {
	Enabled              bool
	ProxyBasePort        int
	ProxyPortCount       int
	DefaultPostgresImage string
	DefaultMysqlImage    string
	DefaultMariadbImage  string
	// ExposeProxyPorts publishes ports [ProxyBasePort,
	// ProxyBasePort+ProxyPortCount) to the host.
	ExposeProxyPorts bool
	// EndpointHost is the hostname Floci advertises in RDS endpoints. Empty means the Docker
	// host, so clients on the host can connect (Floci then advertises the published port).
	EndpointHost string

	Mock                             *bool
	DockerNetwork                    string
	DefaultSqlServerImage            string
	IamTokenEndpointBinding          *bool
	ProxyHandshakeTimeoutMillis      *int
	ProxyBackendConnectTimeoutMillis *int
	ProxyMaxConnections              *int
	AuroraAutoPauseEnabled           *bool
	AuroraResumeDelayMillis          *int
	ExportStagingBucket              string
	// AdvertiseRequestedPort makes Describe* report the Port a client requested instead of the
	// proxy port; the proxy still listens in the proxy port range.
	AdvertiseRequestedPort *bool
	// EndpointsInVpc serves DB instances, clusters and proxies in a Docker-backed VPC at their
	// own addresses there.
	EndpointsInVpc *bool
}

func DefaultRdsConfig() RdsConfig {
	return RdsConfig{
		Enabled:                          true,
		ProxyBasePort:                    7001,
		ProxyPortCount:                   99,
		DefaultPostgresImage:             "postgres:16-alpine",
		DefaultMysqlImage:                "mysql:8.0",
		DefaultMariadbImage:              "mariadb:11",
		Mock:                             value[bool](false),
		DefaultSqlServerImage:            "mcr.microsoft.com/mssql/server:2022-latest",
		IamTokenEndpointBinding:          value[bool](true),
		ProxyHandshakeTimeoutMillis:      value[int](10000),
		ProxyBackendConnectTimeoutMillis: value[int](5000),
		ProxyMaxConnections:              value[int](100),
		AuroraAutoPauseEnabled:           value[bool](true),
		AuroraResumeDelayMillis:          value[int](0),
		ExportStagingBucket:              "floci-rds-export-staging",
		AdvertiseRequestedPort:           value[bool](false),
		EndpointsInVpc:                   value[bool](false),
	}
}

func (c RdsConfig) applyEnvVars(t *FlociContainer) {
	c.applyAdditionalEnvVars(t)

	t.withEnv("FLOCI_SERVICES_RDS_ENABLED", boolStr(c.Enabled))
	t.withEnv("FLOCI_SERVICES_RDS_PROXY_BASE_PORT", intStr(c.ProxyBasePort))
	delete(t.envVars, "FLOCI_SERVICES_RDS_PROXY_MAX_PORT")
	if c.Enabled && c.ProxyBasePort > 0 && c.ProxyPortCount > 0 {
		t.withEnv("FLOCI_SERVICES_RDS_PROXY_MAX_PORT", strconv.Itoa(c.ProxyBasePort+c.ProxyPortCount-1))
	}
	t.withEnv("FLOCI_SERVICES_RDS_DEFAULT_POSTGRES_IMAGE", c.DefaultPostgresImage)
	t.withEnv("FLOCI_SERVICES_RDS_DEFAULT_MYSQL_IMAGE", c.DefaultMysqlImage)
	t.withEnv("FLOCI_SERVICES_RDS_DEFAULT_MARIADB_IMAGE", c.DefaultMariadbImage)
	if c.EndpointHost != "" {
		t.withEnv("FLOCI_SERVICES_RDS_ENDPOINT_HOST", c.EndpointHost)
	} else {
		// The latest config wins: drop a host an earlier config set, so the Docker-host default applies.
		delete(t.envVars, "FLOCI_SERVICES_RDS_ENDPOINT_HOST")
	}
}

func (c RdsConfig) applyExposedPorts(t *FlociContainer) {
	if c.Enabled && c.ExposeProxyPorts {
		for i := range c.ProxyPortCount {
			t.withPort(c.ProxyBasePort + i)
		}
	}
}

// ResourceGroupsTaggingConfig configures the Resource Groups Tagging service.
type ResourceGroupsTaggingConfig struct {
	Enabled bool
}

func DefaultResourceGroupsTaggingConfig() ResourceGroupsTaggingConfig {
	return ResourceGroupsTaggingConfig{Enabled: true}
}

func (c ResourceGroupsTaggingConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_TAGGING_ENABLED", boolStr(c.Enabled))
}

// S3Config configures the S3 service.
type S3Config struct {
	Enabled                     bool
	DefaultPresignExpirySeconds int

	EnforceAuth                   *bool
	GlobalBucketNamespace         *bool
	LifecycleSweepEnabled         *bool
	LifecycleSweepIntervalSeconds *int64
	RestoreCompletionDelaySeconds *int64
	// RegionRedirect answers a SigV4 request signed for a Region other than its bucket's with
	// 301 PermanentRedirect, as AWS does; false serves every bucket from every Region.
	RegionRedirect *bool
}

func DefaultS3Config() S3Config {
	return S3Config{Enabled: true, DefaultPresignExpirySeconds: 3600,
		EnforceAuth:                   value[bool](false),
		GlobalBucketNamespace:         value[bool](false),
		LifecycleSweepEnabled:         value[bool](true),
		LifecycleSweepIntervalSeconds: value[int64](60),
		RestoreCompletionDelaySeconds: value[int64](0),
		RegionRedirect:                value[bool](true),
	}
}

func (c S3Config) applyEnvVars(t *FlociContainer) {
	c.applyAdditionalEnvVars(t)

	t.withEnv("FLOCI_SERVICES_S3_ENABLED", boolStr(c.Enabled))
	t.withEnv("FLOCI_SERVICES_S3_DEFAULT_PRESIGN_EXPIRY_SECONDS", intStr(c.DefaultPresignExpirySeconds))
}

// SchedulerConfig configures the Scheduler service.
type SchedulerConfig struct {
	Enabled bool

	InvocationEnabled   *bool
	TickIntervalSeconds *int64
}

func DefaultSchedulerConfig() SchedulerConfig {
	return SchedulerConfig{Enabled: true,
		InvocationEnabled:   value[bool](true),
		TickIntervalSeconds: value[int64](10),
	}
}

func (c SchedulerConfig) applyEnvVars(t *FlociContainer) {
	c.applyAdditionalEnvVars(t)

	t.withEnv("FLOCI_SERVICES_SCHEDULER_ENABLED", boolStr(c.Enabled))
}

// SecretsManagerConfig configures the Secrets Manager service.
type SecretsManagerConfig struct {
	Enabled                   bool
	DefaultRecoveryWindowDays int

	ScheduledRotationEnabled *bool
	RotationTickSeconds      *int64
}

func DefaultSecretsManagerConfig() SecretsManagerConfig {
	return SecretsManagerConfig{Enabled: true, DefaultRecoveryWindowDays: 30,
		ScheduledRotationEnabled: value[bool](true),
		RotationTickSeconds:      value[int64](60),
	}
}

func (c SecretsManagerConfig) applyEnvVars(t *FlociContainer) {
	c.applyAdditionalEnvVars(t)

	t.withEnv("FLOCI_SERVICES_SECRETSMANAGER_ENABLED", boolStr(c.Enabled))
	t.withEnv("FLOCI_SERVICES_SECRETSMANAGER_DEFAULT_RECOVERY_WINDOW_DAYS", intStr(c.DefaultRecoveryWindowDays))
}

// SesConfig configures the SES service.
type SesConfig struct {
	Enabled bool

	SmtpHost     string
	SmtpPort     *int
	SmtpUser     string
	SmtpPass     string
	SmtpStarttls string
}

func DefaultSesConfig() SesConfig {
	return SesConfig{Enabled: true,
		SmtpPort:     value[int](25),
		SmtpStarttls: "DISABLED",
	}
}

func (c SesConfig) applyEnvVars(t *FlociContainer) {
	c.applyAdditionalEnvVars(t)

	t.withEnv("FLOCI_SERVICES_SES_ENABLED", boolStr(c.Enabled))
}

// SesV2Config configures SES V2 through the shared SES service switch.
// SES and SES V2 share one emulator service; the last applied configuration wins.
type SesV2Config struct {
	Enabled bool
}

func DefaultSesV2Config() SesV2Config { return SesV2Config{Enabled: true} }

func (c SesV2Config) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_SES_ENABLED", boolStr(c.Enabled))
}

// SnsConfig configures the SNS service.
type SnsConfig struct {
	Enabled bool
}

func DefaultSnsConfig() SnsConfig { return SnsConfig{Enabled: true} }

func (c SnsConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_SNS_ENABLED", boolStr(c.Enabled))
}

// SqsConfig configures the SQS service.
type SqsConfig struct {
	Enabled                            bool
	DefaultVisibilityTimeout           int
	MaxMessageSize                     int
	EndpointStrategy                   string
	ClearFifoDeduplicationCacheOnPurge *bool
	ReceiptHandleSecret                string
	CloudwatchMetricsEnabled           *bool
}

func DefaultSqsConfig() SqsConfig {
	return SqsConfig{EndpointStrategy: "floci", Enabled: true, DefaultVisibilityTimeout: 30, MaxMessageSize: 1048576,
		ClearFifoDeduplicationCacheOnPurge: value[bool](true),
		ReceiptHandleSecret:                "local-emulator-secret",
		CloudwatchMetricsEnabled:           value[bool](true),
	}
}

func (c SqsConfig) applyEnvVars(t *FlociContainer) {
	c.applyNestedSettings(t)

	c.applyAdditionalEnvVars(t)

	t.withEnv("FLOCI_SERVICES_SQS_ENABLED", boolStr(c.Enabled))
	t.withEnv("FLOCI_SERVICES_SQS_DEFAULT_VISIBILITY_TIMEOUT", intStr(c.DefaultVisibilityTimeout))
	t.withEnv("FLOCI_SERVICES_SQS_MAX_MESSAGE_SIZE", intStr(c.MaxMessageSize))
}

// SsmConfig configures the SSM (Systems Manager / Parameter Store) service.
type SsmConfig struct {
	Enabled             bool
	MaxParameterHistory int
}

func DefaultSsmConfig() SsmConfig {
	return SsmConfig{Enabled: true, MaxParameterHistory: 5}
}

func (c SsmConfig) applyEnvVars(t *FlociContainer) {
	t.withEnv("FLOCI_SERVICES_SSM_ENABLED", boolStr(c.Enabled))
	t.withEnv("FLOCI_SERVICES_SSM_MAX_PARAMETER_HISTORY", intStr(c.MaxParameterHistory))
}

// StepFunctionsConfig configures the Step Functions service.
type StepFunctionsConfig struct {
	Enabled            bool
	MockConfig         string
	AllowPlaintextHttp *bool
	MockConfigFile     string
	MaxWaitSeconds     *int
}

func DefaultStepFunctionsConfig() StepFunctionsConfig {
	return StepFunctionsConfig{Enabled: true,
		AllowPlaintextHttp: value[bool](true),
		MaxWaitSeconds:     value[int](30),
	}
}

func (c StepFunctionsConfig) applyEnvVars(t *FlociContainer) {
	if c.MockConfig != "" && c.MockConfigFile == "" {
		c.MockConfigFile = "/tmp/floci-stepfunctions-mocks.json"
	}
	t.setServiceFile("STEPFUNCTIONS", c.Enabled, c.MockConfigFile, c.MockConfig)
	c.applyNestedSettings(t)

	c.applyAdditionalEnvVars(t)

	t.withEnv("FLOCI_SERVICES_STEPFUNCTIONS_ENABLED", boolStr(c.Enabled))
}
