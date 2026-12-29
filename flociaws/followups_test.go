package flociaws_test

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/ecr"
	"github.com/aws/aws-sdk-go-v2/service/rds"
	rdstypes "github.com/aws/aws-sdk-go-v2/service/rds/types"
	floci "github.com/floci-io/testcontainers-floci-go/flociaws"
	"github.com/moby/moby/client"
	"github.com/testcontainers/testcontainers-go"
)

func awsConfig(t *testing.T, c *floci.Container) aws.Config {
	t.Helper()
	cfg, err := config.LoadDefaultConfig(context.Background(),
		config.WithRegion(c.GetRegion()),
		config.WithBaseEndpoint(c.GetEndpoint()),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(c.GetAccessKey(), c.GetSecretKey(), "")))
	if err != nil {
		t.Fatalf("aws config: %v", err)
	}
	return cfg
}

func siblings(t *testing.T, resourceNamespace string) int {
	t.Helper()
	cli, err := testcontainers.NewDockerClientWithOpts(context.Background())
	if err != nil {
		t.Fatalf("docker client: %v", err)
	}
	defer cli.Close()
	list, err := cli.ContainerList(context.Background(), client.ContainerListOptions{
		All:     true,
		Filters: client.Filters{}.Add("label", "floci_namespace="+resourceNamespace),
	})
	if err != nil {
		t.Fatalf("listing containers: %v", err)
	}
	return len(list.Items)
}

// Terminate removes the sibling containers Floci spawned; the ECR registry is one, started by
// CreateRepository.
func TestRun_TerminateRemovesSiblings(t *testing.T) {
	integration(t)
	ctx := context.Background()

	container, err := floci.Run(ctx, testImage)
	testcontainers.CleanupContainer(t, container)
	if err != nil {
		t.Fatalf("starting container: %v", err)
	}
	ns := container.GetResourceNamespace()

	_, err = ecr.NewFromConfig(awsConfig(t, container)).CreateRepository(ctx, &ecr.CreateRepositoryInput{
		RepositoryName: aws.String("cleanup-test"),
	})
	if err != nil {
		t.Fatalf("create repository: %v", err)
	}
	if siblings(t, ns) == 0 {
		t.Fatal("expected the ECR registry as a sibling container")
	}

	if err := container.Terminate(ctx); err != nil {
		t.Fatalf("terminate: %v", err)
	}
	if n := siblings(t, ns); n != 0 {
		t.Fatalf("%d sibling containers left after Terminate", n)
	}
}

// RDS endpoints point at the Docker host and its published proxy port, so a host-side client
// can connect on any OS (Floci otherwise advertises a bridge address only Linux can reach).
func TestRun_RdsEndpointIsReachable(t *testing.T) {
	integration(t)
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()

	rdsCfg := floci.DefaultRdsConfig()
	rdsCfg.ProxyBasePort = 7010
	rdsCfg.ProxyPortCount = 3
	rdsCfg.ExposeProxyPorts = true
	container, err := floci.Run(ctx, testImage, floci.WithDedicatedNetwork(), floci.WithRdsConfig(rdsCfg))
	testcontainers.CleanupContainer(t, container)
	if err != nil {
		t.Fatalf("starting container: %v", err)
	}

	client := rds.NewFromConfig(awsConfig(t, container))
	created, err := client.CreateDBInstance(ctx, &rds.CreateDBInstanceInput{
		DBInstanceIdentifier: aws.String("endpoint-test"),
		DBInstanceClass:      aws.String("db.t3.micro"),
		Engine:               aws.String("postgres"),
		MasterUsername:       aws.String("admin"),
		MasterUserPassword:   aws.String("secret123"),
		AllocatedStorage:     aws.Int32(20),
	})
	if err != nil {
		t.Fatalf("create db instance: %v", err)
	}

	resourceDeleted := false
	t.Cleanup(func() {
		if resourceDeleted {
			return
		}
		cleanup, done := context.WithTimeout(context.Background(), 30*time.Second)
		defer done()
		_, _ = client.DeleteDBInstance(cleanup, &rds.DeleteDBInstanceInput{DBInstanceIdentifier: aws.String("endpoint-test"), SkipFinalSnapshot: aws.Bool(true)})
	})

	host, err := container.Host(ctx)
	if err != nil {
		t.Fatalf("host: %v", err)
	}
	deadline := time.Now().Add(2 * time.Minute)
	for {
		out, err := client.DescribeDBInstances(ctx, &rds.DescribeDBInstancesInput{DBInstanceIdentifier: aws.String("endpoint-test")})
		if err == nil && len(out.DBInstances) == 1 && out.DBInstances[0].Endpoint != nil &&
			aws.ToString(out.DBInstances[0].DBInstanceStatus) == "available" {
			ep := out.DBInstances[0].Endpoint
			if got := aws.ToString(ep.Address); got != host {
				t.Fatalf("endpoint address = %q, want the Docker host %q", got, host)
			}
			dsn := url.URL{Scheme: "postgres", User: url.UserPassword("admin", "secret123"), Host: net.JoinHostPort(host, strconv.Itoa(int(aws.ToInt32(ep.Port)))), Path: "/postgres", RawQuery: "sslmode=disable"}
			conn, sqlErr := pgx.Connect(ctx, dsn.String())
			if sqlErr == nil {
				_, sqlErr = conn.Exec(ctx, "CREATE TABLE IF NOT EXISTS behavioral_parity (value TEXT NOT NULL); TRUNCATE behavioral_parity")
				if sqlErr == nil {
					_, sqlErr = conn.Exec(ctx, "INSERT INTO behavioral_parity(value) VALUES ($1)", "behavioral-rds")
				}
				var marker string
				if sqlErr == nil {
					sqlErr = conn.QueryRow(ctx, "SELECT value FROM behavioral_parity LIMIT 1").Scan(&marker)
				}
				conn.Close(ctx)
				if sqlErr == nil {
					if marker != "behavioral-rds" {
						t.Fatalf("SQL marker=%q", marker)
					}
					inspected, inspectErr := container.Inspect(ctx)
					if inspectErr != nil {
						t.Fatal(inspectErr)
					}
					if _, deleteErr := client.DeleteDBInstance(ctx, &rds.DeleteDBInstanceInput{DBInstanceIdentifier: aws.String("endpoint-test"), SkipFinalSnapshot: aws.Bool(true)}); deleteErr != nil {
						t.Fatal(deleteErr)
					}
					resourceDeleted = true
					// The delete call answering is not proof: wait until the instance is gone.
					deleted := false
					for gone := time.Now().Add(30 * time.Second); !deleted; time.Sleep(500 * time.Millisecond) {
						_, describeErr := client.DescribeDBInstances(ctx, &rds.DescribeDBInstancesInput{DBInstanceIdentifier: aws.String("endpoint-test")})
						var notFound *rdstypes.DBInstanceNotFoundFault
						if errors.As(describeErr, &notFound) {
							deleted = true
						} else if time.Now().After(gone) {
							t.Fatalf("RDS deletion did not complete (last error: %v)", describeErr)
						}
					}
					if err = container.Terminate(ctx); err != nil {
						t.Fatal(err)
					}
					remaining := siblings(t, container.GetResourceNamespace())
					if remaining != 0 {
						t.Fatalf("remaining siblings=%d", remaining)
					}
					if output := os.Getenv("BEHAVIOR_RESULTS"); output != "" {
						evidence := map[string]any{"schema": 1, "language": "go", "input_sha256": os.Getenv("BEHAVIOR_INPUT_SHA256"), "contract_sha256": os.Getenv("BEHAVIOR_CONTRACT_SHA256"), "results": []any{map[string]any{"case_id": "aws.rds.sql-lifecycle", "tier": "sdk", "status": "pass", "test_id": "github.com/floci-io/testcontainers-floci-go/flociaws/" + t.Name(), "observed": map[string]any{"query_value": marker, "created": created.DBInstance != nil && aws.ToString(created.DBInstance.DBInstanceIdentifier) == "endpoint-test", "deleted": deleted, "siblings_after_stop": remaining, "advertised_endpoint_host_matches": aws.ToString(ep.Address) == host}, "runtime": map[string]string{"image": testImage, "image_id": inspected.Image}}}}
						data, e := json.Marshal(evidence)
						if e != nil {
							t.Fatal(e)
						}
						if e = os.MkdirAll(filepath.Dir(output), 0755); e != nil {
							t.Fatal(e)
						}
						if e = os.WriteFile(output, data, 0644); e != nil {
							t.Fatal(e)
						}
					}
					return
				}
			}
			err = sqlErr
		}
		if time.Now().After(deadline) {
			t.Fatalf("db instance not available in time (last error: %v)", err)
		}
		time.Sleep(2 * time.Second)
	}
}
