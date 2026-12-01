package flocigcp_test

import (
	"bufio"
	"os"
	"strings"
	"testing"
)

// The pinned floci/floci-gcp tags from .github/docker-images.txt, the single place the integration
// tests and CI take them from: testImage is the contract image the suite runs on, and
// preContractImage the older image the fallback test runs on.
var (
	testImage        = pinnedImage("floci/floci-gcp:", "contract")
	preContractImage = pinnedImage("floci/floci-gcp:", "pre-contract")
)

// pinnedImage returns the image starting with prefix in the given "# set: <name>" section.
func pinnedImage(prefix, set string) string {
	f, err := os.Open("../.github/docker-images.txt")
	if err != nil {
		panic("reading the pinned images: " + err.Error())
	}
	defer f.Close()
	current := ""
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if name, ok := strings.CutPrefix(line, "# set:"); ok {
			current = strings.TrimSpace(name)
			continue
		}
		if current == set && strings.HasPrefix(line, prefix) {
			return line
		}
	}
	panic("no " + prefix + " image in the " + set + " set of .github/docker-images.txt")
}

// integration skips a test that needs Docker under go test -short, which runs the unit tests only.
func integration(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("integration test: needs Docker (skipped by -short)")
	}
}
