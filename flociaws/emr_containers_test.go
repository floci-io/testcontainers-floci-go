package flociaws_test

import (
	"context"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/emrcontainers"
	emrtypes "github.com/aws/aws-sdk-go-v2/service/emrcontainers/types"
	floci "github.com/floci-io/testcontainers-floci-go/flociaws"
	"github.com/testcontainers/testcontainers-go"
)

// runningVirtualClusterIDs lists the ids of the RUNNING virtual clusters.
func runningVirtualClusterIDs(ctx context.Context, t *testing.T, client *emrcontainers.Client) []string {
	t.Helper()
	out, err := client.ListVirtualClusters(ctx, &emrcontainers.ListVirtualClustersInput{
		States: []emrtypes.VirtualClusterState{emrtypes.VirtualClusterStateRunning},
	})
	if err != nil {
		t.Fatalf("list virtual clusters: %v", err)
	}
	ids := make([]string, 0, len(out.VirtualClusters))
	for _, vc := range out.VirtualClusters {
		ids = append(ids, aws.ToString(vc.Id))
	}
	return ids
}

// EMR on EKS through the SDK, in the default immediate runner mode: a virtual cluster is created,
// described, listed and deleted, and a job run on it fails as AWS documents it, as no EKS cluster
// of that name exists.
func TestRun_EmrContainers(t *testing.T) {
	integration(t)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	container, err := floci.Run(ctx, testImage, floci.WithEmrContainersConfig(floci.DefaultEmrContainersConfig()))
	testcontainers.CleanupContainer(t, container)
	if err != nil {
		t.Fatalf("starting container: %v", err)
	}
	client := emrcontainers.NewFromConfig(awsConfig(t, container))

	created, err := client.CreateVirtualCluster(ctx, &emrcontainers.CreateVirtualClusterInput{
		Name: aws.String("test-virtual-cluster-" + strconv.FormatInt(time.Now().UnixNano(), 10)),
		ContainerProvider: &emrtypes.ContainerProvider{
			Type: emrtypes.ContainerProviderTypeEks,
			Id:   aws.String("no-such-eks-cluster"),
			Info: &emrtypes.ContainerInfoMemberEksInfo{Value: emrtypes.EksInfo{Namespace: aws.String("spark")}},
		},
	})
	if err != nil {
		t.Fatalf("create virtual cluster: %v", err)
	}
	id := aws.ToString(created.Id)
	if id == "" {
		t.Fatal("expected a virtual cluster id")
	}
	deleted := false
	t.Cleanup(func() {
		if deleted {
			return
		}
		cleanup, done := context.WithTimeout(context.Background(), 30*time.Second)
		defer done()
		_, _ = client.DeleteVirtualCluster(cleanup, &emrcontainers.DeleteVirtualClusterInput{Id: aws.String(id)})
	})

	described, err := client.DescribeVirtualCluster(ctx, &emrcontainers.DescribeVirtualClusterInput{Id: aws.String(id)})
	if err != nil {
		t.Fatalf("describe virtual cluster: %v", err)
	}
	vc := described.VirtualCluster
	if vc.State != emrtypes.VirtualClusterStateRunning {
		t.Errorf("virtual cluster state = %q, want RUNNING", vc.State)
	}
	eks, ok := vc.ContainerProvider.Info.(*emrtypes.ContainerInfoMemberEksInfo)
	if !ok || aws.ToString(eks.Value.Namespace) != "spark" {
		t.Errorf("virtual cluster container info = %#v, want EKS namespace spark", vc.ContainerProvider.Info)
	}
	if ids := runningVirtualClusterIDs(ctx, t, client); !slices.Contains(ids, id) {
		t.Errorf("RUNNING virtual clusters %v do not contain %q", ids, id)
	}

	started, err := client.StartJobRun(ctx, &emrcontainers.StartJobRunInput{
		VirtualClusterId: aws.String(id),
		Name:             aws.String("pi"),
		ExecutionRoleArn: aws.String("arn:aws:iam::000000000000:role/emr-job"),
		ReleaseLabel:     aws.String("emr-7.5.0-latest"),
		JobDriver: &emrtypes.JobDriver{
			SparkSubmitJobDriver: &emrtypes.SparkSubmitJobDriver{EntryPoint: aws.String("s3://bucket/pi.py")},
		},
	})
	if err != nil {
		t.Fatalf("start job run: %v", err)
	}
	runID := aws.ToString(started.Id)
	run, err := client.DescribeJobRun(ctx, &emrcontainers.DescribeJobRunInput{VirtualClusterId: aws.String(id), Id: aws.String(runID)})
	if err != nil {
		t.Fatalf("describe job run: %v", err)
	}
	if run.JobRun.State != emrtypes.JobRunStateFailed {
		t.Errorf("job run state = %q, want FAILED", run.JobRun.State)
	}
	if run.JobRun.FailureReason != emrtypes.FailureReasonClusterUnavailable {
		t.Errorf("job run failure reason = %q, want CLUSTER_UNAVAILABLE", run.JobRun.FailureReason)
	}
	runs, err := client.ListJobRuns(ctx, &emrcontainers.ListJobRunsInput{VirtualClusterId: aws.String(id)})
	if err != nil {
		t.Fatalf("list job runs: %v", err)
	}
	if !slices.ContainsFunc(runs.JobRuns, func(r emrtypes.JobRun) bool { return aws.ToString(r.Id) == runID }) {
		t.Errorf("job runs do not contain %q", runID)
	}

	if _, err := client.DeleteVirtualCluster(ctx, &emrcontainers.DeleteVirtualClusterInput{Id: aws.String(id)}); err != nil {
		t.Fatalf("delete virtual cluster: %v", err)
	}
	deleted = true
	if ids := runningVirtualClusterIDs(ctx, t, client); slices.Contains(ids, id) {
		t.Errorf("RUNNING virtual clusters %v still contain the deleted %q", ids, id)
	}
}
