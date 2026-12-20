package flociaws_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/floci-io/testcontainers-floci-go/flociaws"
	"github.com/testcontainers/testcontainers-go"
)

// The Java/emulator default permits 1 MiB. The old Go 256 KiB default silently
// restricted otherwise valid queues, even when callers used the default config.
func TestRun_SQSDefaultAcceptsLargeMessages(t *testing.T) {
	integration(t)
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	c, err := flociaws.Run(ctx, testImage, flociaws.WithSqsConfig(flociaws.DefaultSqsConfig()))
	testcontainers.CleanupContainer(t, c)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(c.GetRegion()), config.WithBaseEndpoint(c.GetEndpoint()), config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(c.GetAccessKey(), c.GetSecretKey(), "")))
	if err != nil {
		t.Fatal(err)
	}
	client := sqs.NewFromConfig(cfg)
	queue, err := client.CreateQueue(ctx, &sqs.CreateQueueInput{QueueName: aws.String("large-message-parity")})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if _, err := client.DeleteQueue(cleanup, &sqs.DeleteQueueInput{QueueUrl: queue.QueueUrl}); err != nil {
			t.Error(err)
		}
	})
	body := strings.Repeat("x", 512*1024)
	if _, err = client.SendMessage(ctx, &sqs.SendMessageInput{QueueUrl: queue.QueueUrl, MessageBody: aws.String(body)}); err != nil {
		t.Fatal(err)
	}
	received, err := client.ReceiveMessage(ctx, &sqs.ReceiveMessageInput{QueueUrl: queue.QueueUrl, MaxNumberOfMessages: 1, WaitTimeSeconds: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(received.Messages) != 1 || aws.ToString(received.Messages[0].Body) != body {
		t.Fatal("large message did not round trip")
	}
}
