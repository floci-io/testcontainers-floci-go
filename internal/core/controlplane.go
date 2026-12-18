package core

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/testcontainers/testcontainers-go/wait"
)

// ControlPaths is one set of control-plane paths of an emulator. An empty path means the
// emulator does not serve it.
type ControlPaths struct {
	Health  string // GET; 200 once the emulator is ready, 503 with status DOWN while it is not
	Init    string // GET; startup hooks, completed.ready. waited for after health succeeds
	Reset   string // POST; wipes all state, answers any 2xx
	TLSCert string // GET; the PEM trust anchor of the emulator's HTTPS listener
}

// ContractPaths is the control-plane contract every Floci emulator serves under /_floci
// the same on every cloud.
var ContractPaths = ControlPaths{
	Health:  "/_floci/health",
	Init:    "/_floci/init",
	Reset:   "/_floci/state/reset",
	TLSCert: "/_floci/tls-cert",
}

// mode is what a container's control plane is known to speak.
type mode int

const (
	undecided mode = iota
	contract
	legacy
)

// ControlPlane decides, once per container, whether the emulator speaks the /_floci contract or
// is a pre-contract image that needs its cloud's legacy paths (Descriptor.LegacyPaths), and
// keeps that decision for the container's life. The signal is a 404 on GET /_floci/health; any
// other HTTP answer means the contract. Clouds whose legacy health path is the contract path
// (aws, az) cannot be told apart by health, so for them a 404 on a contract reset or TLS
// certificate path falls back to that path's legacy entry, and the answer is kept per path.
//
// The fallback exists for images older than the first contract releases; deleting it means
// deleting LegacyPaths and this type's legacy branches, a separate later change.
type ControlPlane struct {
	descriptor Descriptor

	mu    sync.Mutex
	mode  mode
	paths map[string]mode // per-path decisions, keyed by the contract path (aws, az only)
	// cloudChecked is set once a health answer was checked against the expected cloud;
	// cloudErr keeps a mismatch, so every later call rejects the wrong emulator too.
	cloudChecked      bool
	cloudErr          error
	readinessInitPath *string
}

// NewControlPlane returns an undecided control plane for one container of the given emulator.
func NewControlPlane(d Descriptor) *ControlPlane {
	return &ControlPlane{descriptor: d, paths: map[string]mode{}}
}

// Legacy reports whether the container was found to be a pre-contract image.
func (cp *ControlPlane) Legacy() bool {
	cp.mu.Lock()
	defer cp.mu.Unlock()
	return cp.mode == legacy
}

// Paths returns the paths to call now: the contract until a 404 on its health path marked the
// image as pre-contract.
func (cp *ControlPlane) Paths() ControlPaths {
	cp.mu.Lock()
	defer cp.mu.Unlock()
	if cp.mode == legacy {
		return cp.descriptor.LegacyPaths
	}
	return ContractPaths
}

// floci503 reports whether a 503 body is a Floci DOWN answer: JSON with status UP or DOWN. An old
// gcp image with GCS disabled answers /_floci/health with a 503 Google error body instead.
func floci503(body []byte) bool {
	var answer healthAnswer
	return json.Unmarshal(body, &answer) == nil && (answer.Status == "UP" || answer.Status == "DOWN")
}

// observeHealth records the answer a health request on path got, deciding the mode on the first
// telling answer from the contract path: 404 means legacy, and anything else means the contract,
// except a 503 that is not a Floci DOWN, which settles nothing. It reports whether that 503 case
// applies, so the caller can ask the legacy health path instead.
func (cp *ControlPlane) observeHealth(path string, status int, body []byte) (unsettled503 bool) {
	cp.mu.Lock()
	defer cp.mu.Unlock()
	if cp.mode != undecided || path != ContractPaths.Health {
		return false
	}
	switch {
	case status == http.StatusNotFound:
		cp.mode = legacy
	case status == http.StatusServiceUnavailable && !floci503(body):
		return true
	default:
		cp.mode = contract
	}
	return false
}

// setLegacy switches an undecided container to the legacy paths.
func (cp *ControlPlane) setLegacy() {
	cp.mu.Lock()
	defer cp.mu.Unlock()
	if cp.mode == undecided {
		cp.mode = legacy
	}
}

// getHealth sends one GET to path and returns its status and (bounded) body.
func getHealth(ctx context.Context, client *http.Client, baseURL, path string) (int, []byte, error) {
	reqCtx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, baseURL+path, nil)
	if err != nil {
		return 0, nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if err != nil {
		return 0, nil, fmt.Errorf("reading %s: %w", path, err)
	}
	return resp.StatusCode, body, nil
}

// health asks the current health path and records what the answer decides. When the contract path
// answers a 503 that is not a Floci DOWN, a cloud whose legacy health path differs asks that path
// too, and switches to the legacy paths if it answers anything but 404; the answer returned is
// then the legacy one. A connection error is returned as is and decides nothing.
func (cp *ControlPlane) health(ctx context.Context, client *http.Client, baseURL string) (path string, status int, body []byte, err error) {
	path = cp.Paths().Health
	status, body, err = getHealth(ctx, client, baseURL, path)
	if err != nil {
		return path, 0, nil, err
	}
	if !cp.observeHealth(path, status, body) || !cp.healthDetects() {
		return path, status, body, nil
	}
	legacyPath := cp.descriptor.LegacyPaths.Health
	legacyStatus, legacyBody, err := getHealth(ctx, client, baseURL, legacyPath)
	if err != nil || legacyStatus == http.StatusNotFound {
		return path, status, body, nil
	}
	cp.setLegacy()
	return legacyPath, legacyStatus, legacyBody, nil
}

// healthDetects reports whether the health probe can tell a pre-contract image apart, which it
// cannot when the legacy health path is the contract one.
func (cp *ControlPlane) healthDetects() bool {
	return cp.descriptor.LegacyPaths.Health != ContractPaths.Health
}

// pathMode is the per-path decision for a contract path on a cloud whose health cannot detect.
func (cp *ControlPlane) pathMode(contractPath string) mode {
	cp.mu.Lock()
	defer cp.mu.Unlock()
	return cp.paths[contractPath]
}

// decidePath keeps the first decision for a contract path; concurrent calls agree on it.
func (cp *ControlPlane) decidePath(contractPath string, m mode) {
	cp.mu.Lock()
	defer cp.mu.Unlock()
	if cp.paths[contractPath] == undecided {
		cp.paths[contractPath] = m
	}
}

// healthAnswer is the part of a health body the client reads.
type healthAnswer struct {
	Status string `json:"status"`
	Cloud  string `json:"cloud"`
}

// productName is the emulator's product name for a cloud, as in "floci-az".
func productName(cloud string) string {
	if cloud == "aws" {
		return "floci"
	}
	return "floci-" + cloud
}

// checkCloud fails when a health body names another cloud than the expected one, and records
// the check: a mismatch is kept and returned by every later check.
func (cp *ControlPlane) checkCloud(body []byte) error {
	cp.mu.Lock()
	defer cp.mu.Unlock()
	if cp.cloudErr != nil {
		return cp.cloudErr
	}
	cp.cloudChecked = true
	var answer healthAnswer
	if json.Unmarshal(body, &answer) != nil || answer.Cloud == "" || answer.Cloud == cp.descriptor.Name {
		return nil
	}
	d := cp.descriptor
	cp.cloudErr = fmt.Errorf("port %d answered as %s, expected %s (%s)", d.Port, productName(answer.Cloud), productName(d.Name), d.Name)
	return cp.cloudErr
}

// cloudState reports whether a health answer was checked against the expected cloud, and the
// mismatch it found, if any.
func (cp *ControlPlane) cloudState() (bool, error) {
	cp.mu.Lock()
	defer cp.mu.Unlock()
	return cp.cloudChecked, cp.cloudErr
}

// probeTimeout bounds one control-plane request while waiting.
const probeTimeout = 5 * time.Second

// probe makes one health request against baseURL. It reports ready on 200, and an error only
// when waiting further cannot help (the emulator is another cloud). last describes the answer,
// for the timeout message.
func (cp *ControlPlane) probe(ctx context.Context, client *http.Client, baseURL string) (ready bool, last string, err error) {
	path, status, body, err := cp.health(ctx, client, baseURL)
	if err != nil {
		// Not listening yet: keep waiting on the same path, nothing is decided.
		return false, fmt.Sprintf("GET %s: %v", path, err), nil
	}
	last = fmt.Sprintf("GET %s answered HTTP %d", path, status)
	if status == http.StatusNotFound {
		// On the contract path this switched to the legacy paths; on a legacy path it is a slow
		// start. Either way, keep waiting. The 404 body is never parsed.
		return false, last, nil
	}
	if err := cp.checkCloud(body); err != nil {
		return false, last, err
	}
	var answer healthAnswer
	if json.Unmarshal(body, &answer) == nil && answer.Status != "" && status != http.StatusOK {
		last += " (status " + answer.Status + ")"
	}
	return status == http.StatusOK, last, nil
}

// probeReady checks health before requiring completed.ready on the selected init endpoint.
func (cp *ControlPlane) probeReady(ctx context.Context, client *http.Client, baseURL string) (bool, string, error) {
	healthy, last, err := cp.probe(ctx, client, baseURL)
	if err != nil || !healthy {
		return false, last, err
	}
	cp.mu.Lock()
	selected := cp.readinessInitPath
	cp.mu.Unlock()
	path := cp.Paths().Init
	if selected != nil {
		path = *selected
	}
	if path == "" {
		return true, last, nil
	}
	probeCtx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()
	resp, body, err := send(probeCtx, client, http.MethodGet, baseURL+path)
	if err != nil {
		return false, fmt.Sprintf("GET %s: %v", path, err), nil
	}
	last = fmt.Sprintf("GET %s answered HTTP %d: %.500s", path, resp.StatusCode, body)
	if resp.StatusCode == http.StatusNotFound {
		if selected == nil && !cp.Legacy() && !cp.healthDetects() && cp.descriptor.LegacyPaths.Init != path {
			old := cp.descriptor.LegacyPaths.Init
			cp.mu.Lock()
			cp.readinessInitPath = &old
			cp.mu.Unlock()
			return old == "", last, nil
		}
		return false, last, nil
	}
	cp.mu.Lock()
	cp.readinessInitPath = &path
	cp.mu.Unlock()
	var answer struct {
		Completed struct {
			Ready bool `json:"ready"`
		} `json:"completed"`
	}
	ready := resp.StatusCode == http.StatusOK && json.Unmarshal(body, &answer) == nil && answer.Completed.Ready
	return ready, last, nil
}

// waitHealthy waits for healthy transport and completed startup hooks, until the context
// ends or alive reports the container gone.
func (cp *ControlPlane) waitHealthy(ctx context.Context, client *http.Client, baseURL string, interval time.Duration, alive func(context.Context) error) error {
	var last string
	for {
		ready, answer, err := cp.probeReady(ctx, client, baseURL)
		if err != nil {
			return err
		}
		if ready {
			return nil
		}
		// A probe cut short by the deadline only reports the deadline: keep the answer before it.
		if ctx.Err() == nil || last == "" {
			last = answer
		}
		select {
		case <-ctx.Done():
			if last == "" {
				return ctx.Err()
			}
			return fmt.Errorf("floci %s not ready: %w (last: %s)", cp.descriptor.Name, ctx.Err(), last)
		case <-time.After(interval):
		}
		if alive != nil {
			if err := alive(ctx); err != nil {
				return err
			}
		}
	}
}

// resolve makes one health request when no wait checked the emulator, for a container whose
// caller replaced the module's wait strategy: it decides the mode and checks the cloud. A known
// cloud mismatch is returned on every call.
func (cp *ControlPlane) resolve(ctx context.Context, client *http.Client, baseURL string) error {
	if checked, err := cp.cloudState(); checked || err != nil {
		return err
	}
	_, status, body, err := cp.health(ctx, client, baseURL)
	if err != nil {
		return fmt.Errorf("reading floci %s health: %w", cp.descriptor.Name, err)
	}
	if status == http.StatusNotFound {
		// A pre-contract image's legacy health path: its body is never parsed, nothing to check.
		return nil
	}
	return cp.checkCloud(body)
}

// call sends one control request, choosing the contract or the legacy path (see ControlPlane).
// pick selects the path from a path set; an empty legacy path is reported as unavailable.
// fallback allows a 404 on a contract path of a cloud whose health cannot detect the image to
// try the path's legacy entry.
func (cp *ControlPlane) call(ctx context.Context, client *http.Client, baseURL, method, what string, pick func(ControlPaths) string, fallback bool) (*http.Response, []byte, error) {
	if err := cp.resolve(ctx, client, baseURL); err != nil {
		return nil, nil, err
	}
	contractPath := pick(ContractPaths)
	legacyPath := pick(cp.descriptor.LegacyPaths)
	path := pick(cp.Paths())
	perPath := !cp.healthDetects() && legacyPath != contractPath
	if perPath && cp.pathMode(contractPath) == legacy {
		path = legacyPath
	}
	if path == "" {
		return nil, nil, fmt.Errorf("%s not available: this floci %s image predates the /_floci control plane and serves none", what, cp.descriptor.Name)
	}
	resp, body, err := send(ctx, client, method, baseURL+path)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", what, err)
	}
	if !perPath || path != contractPath {
		return resp, body, nil
	}
	if resp.StatusCode != http.StatusNotFound {
		cp.decidePath(contractPath, contract)
		return resp, body, nil
	}
	// A 404 on a contract path whose health cannot detect the image: try the legacy path, and
	// keep it only if it answers. The choice rests on this request's own 404, so a concurrent
	// call that already switched the path does not turn it into a false 404.
	if legacyPath == "" || !fallback || cp.pathMode(contractPath) == contract {
		return resp, body, nil
	}
	legacyResp, legacyBody, err := send(ctx, client, method, baseURL+legacyPath)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %s answered HTTP 404, then %s failed: %w", what, contractPath, legacyPath, err)
	}
	if legacyResp.StatusCode == http.StatusNotFound {
		return resp, body, nil
	}
	cp.decidePath(contractPath, legacy)
	return legacyResp, legacyBody, nil
}

func send(ctx context.Context, client *http.Client, method, url string) (*http.Response, []byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, url, nil)
	if err != nil {
		return nil, nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, err
	}
	resp.Body = io.NopCloser(bytes.NewReader(body))
	return resp, body, nil
}

// reset wipes all state; any 2xx is success (the contract answers 200, az's legacy path 204).
func (cp *ControlPlane) reset(ctx context.Context, client *http.Client, baseURL string) error {
	resp, _, err := cp.call(ctx, client, baseURL, http.MethodPost, "state reset", func(p ControlPaths) string { return p.Reset }, true)
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("state reset failed with HTTP %d", resp.StatusCode)
	}
	return nil
}

// tlsCertificate returns the emulator's PEM trust anchor. fallback is as in call.
func (cp *ControlPlane) tlsCertificate(ctx context.Context, client *http.Client, baseURL string, fallback bool) (string, error) {
	resp, body, err := cp.call(ctx, client, baseURL, http.MethodGet, "TLS certificate", func(p ControlPaths) string { return p.TLSCert }, fallback)
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("TLS certificate not available (HTTP %d): %s", resp.StatusCode, body)
	}
	return string(body), nil
}

// HealthStrategy is the module's readiness wait: it polls the control plane's health path on the
// edge port and then init completed.ready, detecting pre-contract images on the way.
// Over HTTPS it does not validate the certificate, which is self-signed by default.
type HealthStrategy struct {
	control      *ControlPlane
	port         string
	https        bool
	timeout      time.Duration
	pollInterval time.Duration
}

var (
	_ wait.Strategy        = (*HealthStrategy)(nil)
	_ wait.StrategyTimeout = (*HealthStrategy)(nil)
)

// UseTLS reports whether the strategy probes over HTTPS.
func (s *HealthStrategy) UseTLS() bool { return s.https }

// Port is the container port probed, in "4566/tcp" form.
func (s *HealthStrategy) Port() string { return s.port }

// Timeout is the startup timeout, read by wait.ForAll.
func (s *HealthStrategy) Timeout() *time.Duration { return &s.timeout }

// WaitUntilReady implements wait.Strategy.
func (s *HealthStrategy) WaitUntilReady(ctx context.Context, target wait.StrategyTarget) error {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()
	host, err := target.Host(ctx)
	if err != nil {
		return err
	}
	alive := func(ctx context.Context) error {
		state, err := target.State(ctx)
		if err != nil {
			return fmt.Errorf("get state: %w", err)
		}
		if !state.Running {
			return fmt.Errorf("container is not running (status %q, exit code %d)", state.Status, state.ExitCode)
		}
		return nil
	}
	mapped, err := target.MappedPort(ctx, s.port)
	for err != nil || mapped.IsZero() {
		select {
		case <-ctx.Done():
			return errors.Join(ctx.Err(), err)
		case <-time.After(s.pollInterval):
		}
		if err := alive(ctx); err != nil {
			return err
		}
		mapped, err = target.MappedPort(ctx, s.port)
	}
	scheme := "http"
	transport := &http.Transport{}
	if s.https {
		scheme = "https"
		transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} //nolint:gosec // self-signed by default
	}
	client := &http.Client{Transport: transport}
	defer client.CloseIdleConnections()
	baseURL := scheme + "://" + net.JoinHostPort(host, mapped.Port())
	return s.control.waitHealthy(ctx, client, baseURL, s.pollInterval, alive)
}
