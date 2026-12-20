package flocioci_test

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/floci-io/testcontainers-floci-go/flocioci"
	"github.com/jackc/pgx/v5"
	"github.com/moby/moby/client"
	"github.com/oracle/oci-go-sdk/v65/common"
	ocicore "github.com/oracle/oci-go-sdk/v65/core"
	"github.com/oracle/oci-go-sdk/v65/psql"
	"github.com/testcontainers/testcontainers-go"
)

func TestRun_PsqlRealDatabaseAndDedicatedNetwork(t *testing.T) {
	integration(t)
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	cfg := flocioci.DefaultPsqlConfig()
	*cfg.BasePort = 25432
	*cfg.PortsCount = 2
	c := run(t, flocioci.WithDedicatedNetwork(), flocioci.WithPsqlConfig(cfg), testcontainers.WithEnv(map[string]string{"FLOCI_OCI_DOCKER_ENDPOINT_MODE": "published"}))
	provider := common.NewRawConfigurationProvider(c.GetTenancyID(), c.GetUserID(), c.GetRegion(), c.GetFingerprint(), c.GetPrivateKeyPEM(), nil)
	network, err := ocicore.NewVirtualNetworkClientWithConfigurationProvider(provider)
	if err != nil {
		t.Fatal(err)
	}
	network.Host = c.GetEndpoint()
	vcn, err := network.CreateVcn(ctx, ocicore.CreateVcnRequest{CreateVcnDetails: ocicore.CreateVcnDetails{CompartmentId: common.String(c.GetTenancyID()), DisplayName: common.String("psql-parity"), CidrBlock: common.String("10.0.0.0/16")}})
	if err != nil {
		t.Fatal(err)
	}
	subnet, err := network.CreateSubnet(ctx, ocicore.CreateSubnetRequest{CreateSubnetDetails: ocicore.CreateSubnetDetails{CompartmentId: common.String(c.GetTenancyID()), VcnId: vcn.Vcn.Id, DisplayName: common.String("psql-parity"), CidrBlock: common.String("10.0.1.0/24")}})
	if err != nil {
		t.Fatal(err)
	}
	db, err := psql.NewPostgresqlClientWithConfigurationProvider(provider)
	if err != nil {
		t.Fatal(err)
	}
	db.Host = c.GetEndpoint()
	const username = "admin_user"
	const password = "BEstrO0ng_#11"
	if n := siblings(t, c.GetResourceNamespace()); n != 0 {
		t.Fatalf("expected clean namespace before DB creation, found %d children", n)
	}
	created, err := db.CreateDbSystem(ctx, psql.CreateDbSystemRequest{CreateDbSystemDetails: psql.CreateDbSystemDetails{CompartmentId: common.String(c.GetTenancyID()), DisplayName: common.String("psql-parity"), DbVersion: common.String("16"), Shape: common.String("PostgreSQL.VM.Standard.E4.Flex.2.32GB"), StorageDetails: psql.OciOptimizedStorageDetails{IsRegionallyDurable: common.Bool(true)}, NetworkDetails: &psql.NetworkDetails{SubnetId: subnet.Subnet.Id}, Credentials: &psql.Credentials{Username: common.String(username), PasswordDetails: psql.PlainTextPasswordDetails{Password: common.String(password)}}}})
	if err != nil {
		t.Fatal(err)
	}
	id := created.DbSystem.Id
	if id == nil {
		t.Fatal("created DB has no id")
	}
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cleanupCancel()
		if _, err := db.DeleteDbSystem(cleanupCtx, psql.DeleteDbSystemRequest{DbSystemId: id}); err != nil {
			t.Errorf("delete DB: %v", err)
			return
		}
		for siblings(t, c.GetResourceNamespace()) != 0 {
			select {
			case <-cleanupCtx.Done():
				t.Error("DB child remains after deletion")
				return
			case <-time.After(300 * time.Millisecond):
			}
		}
	})
	for {
		state, err := db.GetDbSystem(ctx, psql.GetDbSystemRequest{DbSystemId: id})
		if err != nil {
			t.Fatal(err)
		}
		if state.DbSystem.LifecycleState == "ACTIVE" {
			break
		}
		if state.DbSystem.LifecycleState == "FAILED" {
			t.Fatalf("DB failed: %+v", state.DbSystem)
		}
		select {
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-time.After(300 * time.Millisecond):
		}
	}
	details, err := db.GetConnectionDetails(ctx, psql.GetConnectionDetailsRequest{DbSystemId: id})
	if err != nil {
		t.Fatal(err)
	}
	connection := details.ConnectionDetails
	if connection.CaCertificate == nil || connection.PrimaryDbEndpoint == nil || connection.PrimaryDbEndpoint.Fqdn == nil || connection.PrimaryDbEndpoint.Port == nil {
		t.Fatalf("incomplete database connection details: %+v", connection)
	}
	ca := filepath.Join(t.TempDir(), "ca.pem")
	if err = os.WriteFile(ca, []byte(*connection.CaCertificate), 0600); err != nil {
		t.Fatal(err)
	}
	dsn := url.URL{Scheme: "postgres", User: url.UserPassword(username, password), Host: net.JoinHostPort(*connection.PrimaryDbEndpoint.Fqdn, strconv.Itoa(*connection.PrimaryDbEndpoint.Port)), Path: "/postgres"}
	query := dsn.Query()
	query.Set("sslmode", "verify-full")
	query.Set("sslrootcert", ca)
	query.Set("connect_timeout", "10")
	dsn.RawQuery = query.Encode()
	sql, err := pgx.Connect(ctx, dsn.String())
	if err != nil {
		t.Fatal(err)
	}
	defer sql.Close(context.Background())
	var version string
	if err = sql.QueryRow(ctx, "SHOW server_version").Scan(&version); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(version, "16") {
		t.Fatalf("version=%s", version)
	}
	docker, err := testcontainers.NewDockerClientWithOpts(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer docker.Close()
	children, err := docker.ContainerList(ctx, client.ContainerListOptions{All: true, Filters: client.Filters{}.Add("label", "floci_namespace="+c.GetResourceNamespace())})
	if err != nil {
		t.Fatal(err)
	}
	if len(children.Items) != 1 {
		t.Fatalf("expected one real PostgreSQL child, found %d", len(children.Items))
	}
	if _, attached := children.Items[0].NetworkSettings.Networks[c.GetDedicatedNetworkName()]; !attached {
		t.Fatal(fmt.Sprintf("child networks=%v, expected %s", children.Items[0].NetworkSettings.Networks, c.GetDedicatedNetworkName()))
	}
}
