package flociaws

import (
	"regexp"
	"strings"
)

var lambdaRuntimeToken = regexp.MustCompile("[^A-Z0-9]")

// Ec2AutoScalingConfig controls the independent Auto Scaling service switch.
type Ec2AutoScalingConfig struct{ Enabled bool }
type LambdaHotReloadConfig struct {
	Enabled      bool
	AllowedPaths []string
}
type LambdaReactiveS3SyncConfig struct {
	Enabled bool
	Async   bool
}

func (c Ec2Config) applyNestedSettings(t *FlociContainer) {
	delete(t.envVars, "FLOCI_SERVICES_AUTOSCALING_ENABLED")
	if c.AutoScaling != nil {
		t.withEnv("FLOCI_SERVICES_AUTOSCALING_ENABLED", boolStr(c.AutoScaling.Enabled))
	}
	for key, value := range map[string]string{"FLOCI_SERVICES_EC2_APP_PORT_RANGE_END": maxPort(c.AppPortRangeStart, c.AppPortsCount), "FLOCI_SERVICES_EC2_MOCK_PUBLIC_ADDRESSES": c.MockPublicAddresses} {
		delete(t.envVars, key)
		if c.Enabled && value != "" {
			t.withEnv(key, value)
		}
	}
}
func (c LambdaConfig) applyNestedSettings(t *FlociContainer) {
	for _, key := range []string{"FLOCI_SERVICES_LAMBDA_HOT_RELOAD_ENABLED", "FLOCI_SERVICES_LAMBDA_HOT_RELOAD_ALLOWED_PATHS", "FLOCI_SERVICES_LAMBDA_REACTIVE_S3_SYNC_ENABLED", "FLOCI_SERVICES_LAMBDA_REACTIVE_S3_SYNC_ASYNC"} {
		delete(t.envVars, key)
	}
	for key := range t.envVars {
		if strings.HasPrefix(key, "FLOCI_SERVICES_LAMBDA_RUNTIME_IMAGES_") {
			delete(t.envVars, key)
		}
	}
	if !c.Enabled {
		return
	}
	if c.HotReload != nil {
		t.withEnv("FLOCI_SERVICES_LAMBDA_HOT_RELOAD_ENABLED", boolStr(c.HotReload.Enabled))
		if len(c.HotReload.AllowedPaths) > 0 {
			t.withEnv("FLOCI_SERVICES_LAMBDA_HOT_RELOAD_ALLOWED_PATHS", strings.Join(c.HotReload.AllowedPaths, ","))
		}
	}
	if c.ReactiveS3Sync != nil {
		t.withEnv("FLOCI_SERVICES_LAMBDA_REACTIVE_S3_SYNC_ENABLED", boolStr(c.ReactiveS3Sync.Enabled))
		t.withEnv("FLOCI_SERVICES_LAMBDA_REACTIVE_S3_SYNC_ASYNC", boolStr(c.ReactiveS3Sync.Async))
	}
	for runtime, image := range c.RuntimeImages {
		t.withEnv("FLOCI_SERVICES_LAMBDA_RUNTIME_IMAGES__"+lambdaRuntimeToken.ReplaceAllString(strings.ToUpper(runtime), "_")+"__", image)
	}
}
func (c SqsConfig) applyNestedSettings(t *FlociContainer) {
	delete(t.envVars, "FLOCI_SERVICES_SQS_ENDPOINT_STRATEGY")
	if c.Enabled && c.EndpointStrategy != "" {
		t.withEnv("FLOCI_SERVICES_SQS_ENDPOINT_STRATEGY", c.EndpointStrategy)
	}
}
func (c StepFunctionsConfig) applyNestedSettings(t *FlociContainer) {}
func (c ElbV2Config) applyNestedSettings(t *FlociContainer)         {}
func (c Ec2Config) applyExposedPorts(t *FlociContainer) {
	if !c.Enabled {
		return
	}
	if c.ImdsPort > 0 {
		t.withPort(c.ImdsPort)
	}
	if c.PublishSecurityGroupPorts != nil && *c.PublishSecurityGroupPorts && c.AppPortRangeStart != nil && c.AppPortsCount != nil {
		for port := *c.AppPortRangeStart; port < *c.AppPortRangeStart+*c.AppPortsCount; port++ {
			t.withPort(port)
		}
	}
}
func (c ElbV2Config) applyExposedPorts(t *FlociContainer) {
	if c.Enabled {
		for _, port := range c.ListenerPorts {
			t.withPort(port)
		}
	}
}

func (c MskConfig) applyExposedPorts(t *FlociContainer) {
	if c.Enabled && c.KafkaHostPortBase != nil && c.KafkaHostPortsCount != nil {
		for port := *c.KafkaHostPortBase; port < *c.KafkaHostPortBase+*c.KafkaHostPortsCount; port++ {
			t.withPort(port)
		}
	}
}
