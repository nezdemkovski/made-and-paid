package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/laraveltest"

	"app/tests"
)

func TestRemoteStorageBoundsRequestsAndKeepsTheConfiguredEndpoint(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"FILESYSTEM_DISK":             "s3",
		"AWS_BUCKET":                  "documents",
		"AWS_ENDPOINT":                "https://storage.example.test",
		"AWS_USE_PATH_STYLE_ENDPOINT": "true",
	}))
	disks := config.From(client.Context()).Filesystems
	disk := disks.Disks[disks.Default].(config.S3Disk)
	if disk.Endpoint != "https://storage.example.test" || disk.Bucket != "documents" || !disk.PathStyle {
		t.Fatal("lost the configured bucket or endpoint")
	}
	if disk.ConnectTimeout != 5*time.Second || disk.Timeout != time.Minute {
		t.Fatalf("connect timeout %v, request timeout %v", disk.ConnectTimeout, disk.Timeout)
	}
}
