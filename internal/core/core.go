// Package core is the cloud-independent part of the Floci Testcontainers modules: one
// cloud descriptor and one container lifecycle, shared by flociaws, flociaz, flocigcp and
// flocioci.
package core

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"strconv"
	"strings"
	"time"

	dockercontainer "github.com/moby/moby/api/types/container"
	"github.com/moby/moby/client"
	"github.com/testcontainers/testcontainers-go"
	tclog "github.com/testcontainers/testcontainers-go/log"
	tcnetwork "github.com/testcontainers/testcontainers-go/network"
	"github.com/testcontainers/testcontainers-go/wait"
)

// DockerSocket is the host Docker socket path, mounted at the same path in the emulator.
const DockerSocket = "/var/run/docker.sock"

// SocketService is a service that spawns sibling containers and therefore needs the host
// Docker socket. Token is the SCREAMING_SNAKE name in <prefix>SERVICES_<Token>_ENABLED. A
// Mockable service spawns nothing while its mock setting (Descriptor.MockSetting) is true;
// MockedByDefault says what an unset mock setting means. Needs, when set, is a further
// condition on the service's own settings, for a service that spawns containers only in some
// modes; setting returns the value of <prefix>SERVICES_<Token>_<name>, "" when unset.
type SocketService struct {
	Token           string
	Mockable        bool
	MockedByDefault bool
	Needs           func(setting func(name string) string) bool
}

// HostSetting is a service setting that must name a host the test process can reach, such
// as the AWS RDS endpoint host. When the service is enabled and the setting is unset, the
// core sets it to the Docker host.
type HostSetting struct {
	Token   string
	Setting string
}

// NamespaceLabel is the label every Floci emulator puts on the sibling containers it spawns,
// holding its DOCKER_RESOURCE_NAMESPACE.
const NamespaceLabel = "floci_namespace"

// Descriptor holds the facts that tell one Floci emulator apart from another.
type Descriptor struct {
	Name         string // short cloud name, e.g. "aws"; the `cloud` its health answer carries
	DefaultImage string // e.g. "floci/floci:latest"
	Port         int    // the emulator's single edge port
	EnvPrefix    string // e.g. "FLOCI_" or "FLOCI_AZ_"
	// LegacyPaths are the control-plane paths of images older than the first release serving
	// the /_floci contract (ContractPaths), used only after the contract health path answered
	// 404 (see ControlPlane). Empty means a pre-contract image does not serve that path.
	LegacyPaths ControlPaths
	// TLSCertNeedsTLS limits the legacy certificate fallback to containers started with TLS on
	// (TLSEnabledEnv in their final environment). The contract certificate path is always asked;
	// on aws its 404 means a pre-contract image (which serves the certificate as ca.pem) only when
	// TLS is on, and otherwise that TLS is off.
	TLSCertNeedsTLS bool
	LogLevelEnv     string // env var that sets the emulator's log level
	MockSetting     string // a service's mock switch; "MOCK" when empty
	BaseURLEnv      string // env var holding the emulator's external base URL, e.g. "FLOCI_BASE_URL"
	HostnameEnv     string // env var overriding the advertised hostname, e.g. "FLOCI_HOSTNAME"
	StartupTimeout  time.Duration
	SocketServices  []SocketService
	HostSettings    []HostSetting
}

// PortSpec is the edge port in testcontainers' "4566/tcp" form.
func (d Descriptor) PortSpec() string { return fmt.Sprintf("%d/tcp", d.Port) }

// NetworkEnv names the Docker network sibling containers join.
func (d Descriptor) NetworkEnv() string { return d.EnvPrefix + "DOCKER_NETWORK" }

// ResourceNamespaceEnv prefixes sibling container names, keeping parallel runs apart.
func (d Descriptor) ResourceNamespaceEnv() string { return d.EnvPrefix + "DOCKER_RESOURCE_NAMESPACE" }

// TLSEnabledEnv turns TLS on: the emulator then serves HTTPS next to plain HTTP on its edge port.
func (d Descriptor) TLSEnabledEnv() string { return d.EnvPrefix + "TLS_ENABLED" }

// TLSEnabled reports whether env turns TLS on. It is off by default in every emulator.
func (d Descriptor) TLSEnabled(env map[string]string) bool {
	return strings.EqualFold(env[d.TLSEnabledEnv()], "true")
}

// healthWait waits for the control plane's health path to answer 200 on the edge port, over
// HTTPS when https is set, detecting a pre-contract image on the way (see ControlPlane).
func (d Descriptor) healthWait(control *ControlPlane, https bool) *HealthStrategy {
	return &HealthStrategy{
		control:      control,
		port:         d.PortSpec(),
		https:        https,
		timeout:      d.StartupTimeout,
		pollInterval: 100 * time.Millisecond,
	}
}

// ServiceEnv is the env var of one service setting, e.g. ServiceEnv("SQS", "ENABLED").
func (d Descriptor) ServiceEnv(token, setting string) string {
	return d.EnvPrefix + "SERVICES_" + token + "_" + setting
}

// DockerSocketRequired reports whether any enabled, non-mocked socket service in env spawns
// sibling containers. A missing _ENABLED key means enabled, which is Floci's default.
func (d Descriptor) DockerSocketRequired(env map[string]string) bool {
	mockSetting := d.MockSetting
	if mockSetting == "" {
		mockSetting = "MOCK"
	}
	for _, svc := range d.SocketServices {
		if !d.serviceEnabled(env, svc.Token) {
			continue
		}
		if svc.Mockable {
			mocked, set := env[d.ServiceEnv(svc.Token, mockSetting)]
			if (set && strings.EqualFold(mocked, "true")) || (!set && svc.MockedByDefault) {
				continue
			}
		}
		if svc.Needs != nil && !svc.Needs(func(name string) string { return env[d.ServiceEnv(svc.Token, name)] }) {
			continue
		}
		return true
	}
	return false
}

// serviceEnabled reports whether a service is enabled in env; a missing key means enabled.
func (d Descriptor) serviceEnabled(env map[string]string, token string) bool {
	enabled, ok := env[d.ServiceEnv(token, "ENABLED")]
	return !ok || strings.EqualFold(enabled, "true")
}

// NewNamespace returns a unique resource namespace such as "tc-1a2b3c4d".
func NewNamespace() string {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return "tc-" + hex.EncodeToString(b)
}

// Request is what a cloud module hands the core to start one emulator.
type Request struct {
	Descriptor Descriptor
	Image      string
	Env        map[string]string
	Ports      []int
	// PortsFromEnvironment supplies service ports after caller request customizers.
	PortsFromEnvironment func(map[string]string) ([]int, error)
	Files                []testcontainers.ContainerFile
	DockerSocket         *bool // nil: detect from the final env; otherwise forced on or off
	DedicatedNetwork     bool
	// Control is the container's control-plane state, shared by its readiness waits and its
	// Reset and TLS certificate calls. Run sets it; Options makes a fresh one when it is nil.
	Control *ControlPlane
	// Ctx bounds image inspection during base URL wrapping when Options runs via Run.
	Ctx context.Context
}

// NeedsDockerSocket reports whether the socket is mounted for the given final env.
func (r Request) NeedsDockerSocket(env map[string]string) bool {
	if r.DockerSocket != nil {
		return *r.DockerSocket
	}
	return r.Descriptor.DockerSocketRequired(env)
}

const (
	startScriptPath  = "/tmp/testcontainers-floci-start.sh"
	startScriptReady = startScriptPath + ".ready"
)

// StartScript builds the /bin/sh wrapper script that exports envName to baseURL and execs the
// container's original entrypoint and command so the emulator stays PID 1.
func StartScript(envName, baseURL string, command []string) string {
	var b strings.Builder
	b.WriteString("#!/bin/sh\nexport ")
	b.WriteString(envName)
	b.WriteByte('=')
	b.WriteString(shellQuote(baseURL))
	b.WriteString("\nexec")
	for _, part := range command {
		b.WriteByte(' ')
		b.WriteString(shellQuote(part))
	}
	b.WriteByte('\n')
	return b.String()
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\"'\"'") + "'"
}

// Options returns the customizers for testcontainers.Run: the module defaults, then the
// caller's customizers, then a final step that sees the fully customized request. That last
// step records the final environment and decides the Docker socket mount and the HTTPS wait
// from it, so generic options such as testcontainers.WithEnv cannot leave any of them out of
// sync with the emulator.
func (r Request) Options(network *testcontainers.DockerNetwork, customizers []testcontainers.ContainerCustomizer) ([]testcontainers.ContainerCustomizer, *map[string]string) {
	d := r.Descriptor
	control := r.Control
	if control == nil {
		control = NewControlPlane(d)
	}
	exposedPorts := make([]string, 0, len(r.Ports))
	for _, port := range r.Ports {
		exposedPorts = append(exposedPorts, fmt.Sprintf("%d/tcp", port))
	}

	opts := []testcontainers.ContainerCustomizer{
		testcontainers.WithExposedPorts(exposedPorts...),
		testcontainers.WithFiles(r.Files...),
		testcontainers.WithEnv(legacyDefaults(r.Env)),
		testcontainers.WithWaitStrategy(d.healthWait(control, false)),
	}
	if network != nil {
		opts = append(opts, tcnetwork.WithNetwork(nil, network))
	}
	opts = append(opts, customizers...)

	finalEnv := map[string]string{}
	opts = append(opts, testcontainers.CustomizeRequestOption(func(req *testcontainers.GenericContainerRequest) error {
		req.Env = CompatibleEnvironment(req.Env)
		if r.PortsFromEnvironment != nil {
			ports, err := r.PortsFromEnvironment(req.Env)
			if err != nil {
				return err
			}
			for _, port := range ports {
				tcp := fmt.Sprintf("%d/tcp", port)
				bare := fmt.Sprint(port)
				found := false
				for _, existing := range req.ExposedPorts {
					if existing == tcp || existing == bare {
						found = true
						break
					}
				}
				if !found {
					req.ExposedPorts = append(req.ExposedPorts, tcp)
				}
			}
		}
		if err := r.setHostSettings(req); err != nil {
			return err
		}
		finalEnv = maps.Clone(req.Env)
		if d.TLSEnabled(req.Env) {
			// With TLS on, the emulator answers plain HTTP a few hundred milliseconds before its
			// HTTPS listener is up, and TLS handshakes fail in between. Wait for HTTPS as well,
			// after whatever else the request waits for.
			if req.WaitingFor == nil {
				req.WaitingFor = d.healthWait(control, true)
			} else {
				req.WaitingFor = wait.ForAll(req.WaitingFor, d.healthWait(control, true))
			}
		}
		if r.NeedsDockerSocket(req.Env) {
			// Chain rather than replace, so a caller's WithHostConfigModifier still runs.
			prev := req.HostConfigModifier
			req.HostConfigModifier = func(hc *dockercontainer.HostConfig) {
				if prev != nil {
					prev(hc)
				}
				hc.Binds = append(hc.Binds, DockerSocket+":"+DockerSocket)
			}
		}
		if err := r.configureBaseURL(req); err != nil {
			return err
		}
		previousConfig := req.ConfigModifier
		req.ConfigModifier = func(cfg *dockercontainer.Config) {
			// Retain the legacy defaults visible before canonical alias support. Canonical
			// keys written by the callback are explicit even when equal to a default.
			cfg.Env = aliasEntries(cfg.Env, false)
			if previousConfig != nil {
				previousConfig(cfg)
			} else {
				cfg.Hostname = req.Hostname
				cfg.WorkingDir = req.WorkingDir
				cfg.User = req.User
			}
			cfg.Env = aliasEntries(cfg.Env, true)
			finalEnv = dockerEnvironment(cfg.Env)
		}
		return nil
	}))
	return opts, &finalEnv
}

// configureBaseURL wraps the container entrypoint so it waits until PostStarts writes the
// mapped host endpoint into FLOCI_BASE_URL, unless the caller already set BaseURLEnv or
// HostnameEnv.
func (r Request) configureBaseURL(req *testcontainers.GenericContainerRequest) error {
	d := r.Descriptor
	if d.BaseURLEnv == "" {
		return nil
	}
	if _, ok := req.Env[d.BaseURLEnv]; ok {
		return nil
	}
	if d.HostnameEnv != "" {
		if _, ok := req.Env[d.HostnameEnv]; ok {
			return nil
		}
	}
	// Reusable containers skip the wrapper so a subsequent run that reattaches to an
	// existing container never blocks waiting for a start script, even though FLOCI_BASE_URL
	// will not be injected on first creation unless set explicitly.
	if req.Reuse {
		return nil
	}

	hostname, workingDir, user := req.Hostname, req.WorkingDir, req.User
	logger := req.Logger
	if logger == nil {
		logger = tclog.Default()
	}
	scheme := "http"
	if d.TLSEnabled(req.Env) {
		scheme = "https"
	}
	prevConfig := req.ConfigModifier
	var original []string

	// Run entrypoint inspection inside ConfigModifier, after testcontainers-go has applied
	// ImageSubstitutors, resolved ImagePlatform, and pulled the image.
	req.ConfigModifier = func(cfg *dockercontainer.Config) {
		if prevConfig != nil {
			prevConfig(cfg)
		} else {
			cfg.Hostname = hostname
			cfg.WorkingDir = workingDir
			cfg.User = user
		}

		// ConfigModifier may add overrides after req.Env has already been checked.
		original = nil
		for _, variable := range cfg.Env {
			name, _, _ := strings.Cut(variable, "=")
			if name == d.BaseURLEnv || (d.HostnameEnv != "" && name == d.HostnameEnv) {
				return
			}
		}

		entrypoint := append([]string(nil), cfg.Entrypoint...)
		cmd := append([]string(nil), cfg.Cmd...)
		cleared := len(entrypoint) == 1 && entrypoint[0] == ""
		if cleared {
			entrypoint = nil
		}
		inheritEntrypoint := cfg.Entrypoint == nil
		inheritCommand := !cleared && len(entrypoint) == 0 && len(cmd) == 0
		if (inheritEntrypoint || inheritCommand) && cfg.Image != "" {
			parentCtx := r.Ctx
			if parentCtx == nil {
				parentCtx = context.Background()
			}
			timeout := d.StartupTimeout
			if timeout <= 0 {
				timeout = time.Minute
			}
			inspectCtx, cancel := context.WithTimeout(parentCtx, timeout)
			imgEntrypoint, imgCmd, err := inspectImageCommandFn(inspectCtx, cfg.Image)
			cancel()
			if err != nil {
				// Skip wrapping rather than aborting container startup when inspection fails.
				logger.Printf("testcontainers-floci: skipping %s wrapper: inspecting image %q: %v", d.BaseURLEnv, cfg.Image, err)
				return
			}
			if inheritEntrypoint {
				entrypoint = imgEntrypoint
			}
			if inheritCommand {
				cmd = imgCmd
			}
		}

		combined := make([]string, 0, len(entrypoint)+len(cmd))
		combined = append(combined, entrypoint...)
		combined = append(combined, cmd...)
		if len(combined) == 0 {
			return
		}

		original = combined
		cfg.Entrypoint = []string{"sh"}
		cfg.Cmd = []string{"-c", "while [ ! -s " + startScriptReady + " ]; do sleep 0.1; done; exec sh " + startScriptPath}
	}

	baseURLHook := testcontainers.ContainerLifecycleHooks{
		PreStarts: []testcontainers.ContainerHook{
			func(ctx context.Context, c testcontainers.Container) error {
				if len(original) == 0 {
					return nil
				}
				// Docker allows copying into a stopped container. Reset the gate before
				// every managed start, before the old script can advertise a stale port.
				return c.CopyToContainer(ctx, []byte{}, startScriptReady, 0o644)
			},
		},
		PostStarts: []testcontainers.ContainerHook{
			func(ctx context.Context, c testcontainers.Container) error {
				if len(original) == 0 {
					return nil
				}
				endpoint, err := c.PortEndpoint(ctx, d.PortSpec(), scheme)
				if err != nil {
					return fmt.Errorf("getting %s endpoint for base URL: %w", d.Name, err)
				}
				if err := c.CopyToContainer(ctx, []byte(StartScript(d.BaseURLEnv, endpoint, original)), startScriptPath, 0o755); err != nil {
					return fmt.Errorf("copying base URL start script: %w", err)
				}
				if err := c.CopyToContainer(ctx, []byte("ready\n"), startScriptReady, 0o644); err != nil {
					return fmt.Errorf("copying base URL ready marker: %w", err)
				}
				return nil
			},
		},
	}
	req.LifecycleHooks = append([]testcontainers.ContainerLifecycleHooks{baseURLHook}, req.LifecycleHooks...)
	return nil
}

var inspectImageCommandFn = inspectImageCommand

func inspectImageCommand(ctx context.Context, image string) ([]string, []string, error) {
	cli, err := testcontainers.NewDockerClientWithOpts(ctx)
	if err != nil {
		return nil, nil, err
	}
	defer cli.Close()

	img, err := cli.ImageInspect(ctx, image)
	if err != nil {
		return nil, nil, err
	}
	if img.Config == nil {
		return nil, nil, nil
	}
	return img.Config.Entrypoint, img.Config.Cmd, nil
}

// setHostSettings points every unset host setting of an enabled service at the Docker host,
// so the emulator advertises addresses the test process can reach. Without it Floci advertises
// sibling containers' bridge addresses, which only a Linux host can reach.
func (r Request) setHostSettings(req *testcontainers.GenericContainerRequest) error {
	host := ""
	for _, hs := range r.Descriptor.HostSettings {
		key := r.Descriptor.ServiceEnv(hs.Token, hs.Setting)
		if _, set := req.Env[key]; set || !r.Descriptor.serviceEnabled(req.Env, hs.Token) {
			continue
		}
		if host == "" {
			h, err := dockerHost()
			if err != nil {
				// No Docker to ask: the start fails on its own, so leave Floci's default.
				return nil
			}
			host = h
		}
		if req.Env == nil {
			req.Env = map[string]string{}
		}
		req.Env[key] = host
	}
	return nil
}

// dockerHost is the host the test process reaches published ports on, as testcontainers
// resolves it (TESTCONTAINERS_HOST_OVERRIDE, a remote daemon, or the gateway inside a container).
func dockerHost() (string, error) {
	provider, err := testcontainers.NewDockerProvider()
	if err != nil {
		return "", err
	}
	defer provider.Close()
	return provider.DaemonHost(context.Background())
}

// Run starts the emulator described by r. The returned container is non-nil whenever the
// container was created, even if Run also returns an error, so it can always be cleaned up.
// finalEnv is the environment the emulator actually started with.
func Run(ctx context.Context, r Request, customizers ...testcontainers.ContainerCustomizer) (c *Container, finalEnv map[string]string, err error) {
	d := r.Descriptor
	r.Ctx = ctx
	var network *testcontainers.DockerNetwork
	if r.DedicatedNetwork {
		network, err = tcnetwork.New(ctx)
		if err != nil {
			return nil, nil, fmt.Errorf("creating dedicated network: %w", err)
		}
		r.Env = maps.Clone(r.Env)
		r.Env[d.NetworkEnv()] = network.Name
	}

	r.Control = NewControlPlane(d)
	opts, env := r.Options(network, customizers)
	ctr, err := testcontainers.Run(ctx, r.Image, opts...)
	if ctr != nil {
		c = &Container{Container: ctr, network: network, descriptor: d, control: r.Control, tlsEnabled: d.TLSEnabled(*env), resourceNamespace: (*env)[d.ResourceNamespaceEnv()]}
	} else if network != nil {
		// No container owns the network yet, so nothing else would remove it.
		_ = network.Remove(ctx)
	}
	if err != nil {
		return c, *env, fmt.Errorf("run floci %s: %w", d.Name, err)
	}

	c.endpoint, err = ctr.PortEndpoint(ctx, d.PortSpec(), "http")
	if err != nil {
		return c, *env, fmt.Errorf("getting floci %s endpoint: %w", d.Name, err)
	}
	return c, *env, nil
}

// Container is a running Floci emulator. It embeds testcontainers.Container, so Logs, Exec,
// Inspect and testcontainers.CleanupContainer work on it.
type Container struct {
	testcontainers.Container
	network           *testcontainers.DockerNetwork
	descriptor        Descriptor
	control           *ControlPlane
	tlsEnabled        bool
	endpoint          string
	resourceNamespace string
}

// RefreshEndpoint records the port Docker assigned after a managed restart.
func (c *Container) RefreshEndpoint(ctx context.Context) error {
	endpoint, err := c.PortEndpoint(ctx, c.descriptor.PortSpec(), "http")
	if err != nil {
		return err
	}
	c.endpoint = endpoint
	return nil
}

// GetEndpoint returns the emulator's base URL, e.g. "http://localhost:32768".
func (c *Container) GetEndpoint() string { return c.endpoint }

// GetDedicatedNetworkName returns the dedicated Docker network name, or "" if none.
func (c *Container) GetDedicatedNetworkName() string {
	if c.network == nil {
		return ""
	}
	return c.network.Name
}

// GetResourceNamespace returns the prefix of the sibling containers' names.
func (c *Container) GetResourceNamespace() string { return c.resourceNamespace }

// GetMappedPort returns the host-mapped port for a given container port.
func (c *Container) GetMappedPort(ctx context.Context, port int) (int, error) {
	mapped, err := c.MappedPort(ctx, fmt.Sprintf("%d/tcp", port))
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(mapped.Port())
}

// controlPlane is the container's control-plane state; a Container built by hand gets one.
func (c *Container) controlPlane() *ControlPlane {
	if c.control == nil {
		c.control = NewControlPlane(c.descriptor)
	}
	return c.control
}

// Reset wipes all emulator state (buckets, queues, tables, ...) without restarting. Any 2xx
// answer is success.
func (c *Container) Reset(ctx context.Context) error {
	return c.controlPlane().reset(ctx, http.DefaultClient, c.endpoint)
}

// TLSCertificate returns the PEM certificate clients must trust to use the emulator's HTTPS
// listener. It fails when the emulator serves none: TLS is off, or a pre-contract image serves
// no certificate.
func (c *Container) TLSCertificate(ctx context.Context) (string, error) {
	needsTLS := c.descriptor.TLSCertNeedsTLS && !c.tlsEnabled
	pem, err := c.controlPlane().tlsCertificate(ctx, http.DefaultClient, c.endpoint, !needsTLS)
	if err != nil && needsTLS {
		return "", fmt.Errorf("%w; TLS is not enabled: start the container with %s=true", err, c.descriptor.TLSEnabledEnv())
	}
	return pem, err
}

// Terminate stops and removes the container, then cleans up after it (see Cleanup).
func (c *Container) Terminate(ctx context.Context, opts ...testcontainers.TerminateOption) error {
	return errors.Join(c.Container.Terminate(ctx, opts...), c.Cleanup(ctx))
}

// Cleanup removes what outlives the emulator container: the sibling containers it spawned (those
// labelled with its resource namespace), then the dedicated network, if any. Siblings are managed
// by Floci, not by the testcontainers reaper, so without this they outlive the test run; a leaked
// one with a fixed host port, such as the AWS ECR registry, blocks the next run. Containers sharing
// a namespace (set through the env) lose their siblings too. Call it after the emulator container
// is gone; Terminate does both.
func (c *Container) Cleanup(ctx context.Context) error {
	if c.resourceNamespace != "" {
		removeSiblings(ctx, c.resourceNamespace)
	}
	if c.network != nil {
		if err := c.network.Remove(ctx); err != nil {
			return fmt.Errorf("removing network: %w", err)
		}
	}
	return nil
}

// removeSiblings removes every container labelled with the given resource namespace. It is
// best effort: teardown never fails over leftover siblings.
func removeSiblings(ctx context.Context, resourceNamespace string) {
	cli, err := testcontainers.NewDockerClientWithOpts(ctx)
	if err != nil {
		return
	}
	defer cli.Close()
	list, err := cli.ContainerList(ctx, client.ContainerListOptions{
		All:     true,
		Filters: client.Filters{}.Add("label", NamespaceLabel+"="+resourceNamespace),
	})
	if err != nil {
		return
	}
	for _, sibling := range list.Items {
		_, _ = cli.ContainerRemove(ctx, sibling.ID, client.ContainerRemoveOptions{Force: true, RemoveVolumes: true})
	}
}
