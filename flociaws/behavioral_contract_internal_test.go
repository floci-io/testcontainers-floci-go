package flociaws

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/testcontainers/testcontainers-go"
)

// normalizeJSON round-trips a value through JSON so observed and expected values compare alike.
func normalizeJSON(t *testing.T, value any) any {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	var out any
	if err = json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestBehavioralContract(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "contract", "service-behavior.json"))
	if err != nil {
		t.Fatal(err)
	}
	var contract struct {
		Cases map[string]struct {
			Expected any `json:"expected"`
		} `json:"cases"`
	}
	if err = json.Unmarshal(data, &contract); err != nil {
		t.Fatal(err)
	}
	rows := []map[string]any{}
	run := func(name, id string, f func(*testing.T) map[string]any) {
		t.Run(name, func(t *testing.T) {
			spec, ok := contract.Cases[id]
			if !ok {
				t.Fatalf("case %s is not in the behavior contract", id)
			}
			observed := f(t)
			status := "pass"
			if got := normalizeJSON(t, observed); !reflect.DeepEqual(got, spec.Expected) {
				status = "fail"
				t.Errorf("%s observed %v, contract expects %v", id, got, spec.Expected)
			}
			rows = append(rows, map[string]any{"case_id": id, "tier": "unit", "status": status, "test_id": "github.com/floci-io/testcontainers-floci-go/flociaws/" + t.Name(), "observed": observed})
		})
	}
	run("RDS", "aws.rds.range-lifecycle", func(t *testing.T) map[string]any {
		c := newPortTestBuilder()
		cfg := DefaultRdsConfig()
		cfg.ProxyBasePort = 17000
		cfg.ProxyPortCount = 3
		cfg.ExposeProxyPorts = true
		c.WithRdsConfig(cfg)
		c.WithRdsConfig(cfg)
		env := map[string]string{}
		for _, key := range []string{"FLOCI_SERVICES_RDS_PROXY_BASE_PORT", "FLOCI_SERVICES_RDS_PROXY_MAX_PORT"} {
			env[key] = c.envVars[key]
		}
		ports := []int{}
		for p := range c.ports {
			if p != flociPort {
				ports = append(ports, p)
			}
		}
		slices.Sort(ports)
		cfg.Enabled = false
		c.WithRdsConfig(cfg)
		disabled := []int{}
		for p := range c.ports {
			if p != flociPort {
				disabled = append(disabled, p)
			}
		}
		req, _ := buildRequest(t, c, testcontainers.WithExposedPorts("17999/tcp"))
		return map[string]any{"configured_env": env, "configured_ports": ports, "disabled_enabled": c.envVars["FLOCI_SERVICES_RDS_ENABLED"], "disabled_service_ports": disabled, "caller_port_preserved": slices.Contains(req.ExposedPorts, "17999/tcp")}
	})
	run("Lambda", "aws.lambda.scalar-settings", func(t *testing.T) map[string]any {
		c := newPortTestBuilder()
		cfg := DefaultLambdaConfig()
		cfg.DefaultMemoryMb = 512
		cfg.DefaultTimeoutSeconds = 17
		c.WithLambdaConfig(cfg)
		read := func() map[string]string {
			return map[string]string{"FLOCI_SERVICES_LAMBDA_DEFAULT_MEMORY_MB": c.envVars["FLOCI_SERVICES_LAMBDA_DEFAULT_MEMORY_MB"], "FLOCI_SERVICES_LAMBDA_DEFAULT_TIMEOUT_SECONDS": c.envVars["FLOCI_SERVICES_LAMBDA_DEFAULT_TIMEOUT_SECONDS"]}
		}
		first := read()
		cfg.DefaultMemoryMb = 768
		cfg.DefaultTimeoutSeconds = 19
		c.WithLambdaConfig(cfg)
		second := read()
		c.WithLambdaConfig(LambdaConfig{})
		return map[string]any{"configured_env": first, "overridden_env": second, "disabled_enabled": c.envVars["FLOCI_SERVICES_LAMBDA_ENABLED"]}
	})
	for _, service := range []string{"ec2", "stepfunctions"} {
		name, id, path, key := "EC2", "aws.ec2.inline-catalog", "/caller/catalog.json", "FLOCI_SERVICES_EC2_IMAGE_CATALOG_PATH"
		if service == "stepfunctions" {
			name, id, path, key = "StepFunctions", "aws.stepfunctions.inline-mock", "/caller/mock.json", "FLOCI_SERVICES_STEPFUNCTIONS_MOCK_CONFIG_FILE"
		}
		run(name, id, func(t *testing.T) map[string]any {
			c := newPortTestBuilder()
			apply := func(enabled bool, content, file string) {
				if service == "ec2" {
					cfg := DefaultEc2Config()
					cfg.Enabled = enabled
					cfg.ImageCatalog = content
					cfg.ImageCatalogFile = file
					c.WithEc2Config(cfg)
				} else {
					cfg := DefaultStepFunctionsConfig()
					cfg.Enabled = enabled
					cfg.MockConfig = content
					cfg.MockConfigFile = file
					c.WithStepFunctionsConfig(cfg)
				}
			}
			read := func() (string, bool) {
				files := c.request().Files
				if len(files) != 1 {
					t.Fatalf("expected one owned file, got %d", len(files))
				}
				b, err := io.ReadAll(files[0].Reader)
				if err != nil {
					t.Fatal(err)
				}
				return string(b), files[0].ContainerFilePath == c.envVars[key]
			}
			apply(true, `{"marker":"first"}`, "")
			first, linked := read()
			apply(true, `{"marker":"first"}`, "")
			repeat := len(c.request().Files)
			apply(true, `{"marker":"replacement"}`, "")
			replacement, _ := read()
			count := len(c.request().Files)
			apply(true, "", path)
			caller := c.envVars[key]
			callerFiles := len(c.request().Files)
			apply(false, "", "")
			disabled := len(c.request().Files)
			return map[string]any{"initial_content": first, "initial_env_matches_file": linked, "repeat_files": repeat, "replacement_content": replacement, "replacement_files": count, "caller_path": caller, "caller_files": callerFiles, "disabled_files": disabled}
		})
	}
	if output := os.Getenv("BEHAVIOR_RESULTS"); output != "" {
		body, err := json.Marshal(map[string]any{"schema": 1, "language": "go", "input_sha256": os.Getenv("BEHAVIOR_INPUT_SHA256"), "contract_sha256": os.Getenv("BEHAVIOR_CONTRACT_SHA256"), "results": rows})
		if err != nil {
			t.Fatal(err)
		}
		if err = os.MkdirAll(filepath.Dir(output), 0755); err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(output, body, 0644); err != nil {
			t.Fatal(err)
		}
	}
}
