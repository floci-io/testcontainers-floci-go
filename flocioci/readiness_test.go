package flocioci_test

import (
	"context"
	"github.com/floci-io/testcontainers-floci-go/flocioci"
	"github.com/testcontainers/testcontainers-go"
	"strings"
	"testing"
)

func TestRun_WaitsForReadyHooks(t *testing.T) {
	integration(t)
	ctx := context.Background()
	script := "#!/bin/sh\nset -eu\nsleep 2\ntouch /tmp/testcontainers-ready-hook-completed\n"
	container, err := flocioci.Run(ctx, testImage,
		testcontainers.WithFiles(testcontainers.ContainerFile{Reader: strings.NewReader(script), ContainerFilePath: "/etc/floci-oci/init/ready.d/01-delayed.sh", FileMode: 0755}))
	testcontainers.CleanupContainer(t, container)
	if err != nil {
		t.Fatal(err)
	}
	code, _, err := container.Exec(ctx, []string{"test", "-f", "/tmp/testcontainers-ready-hook-completed"})
	if err != nil || code != 0 {
		t.Fatalf("ready hook marker missing: exit=%d err=%v", code, err)
	}
}
