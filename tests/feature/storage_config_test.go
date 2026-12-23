package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/laraveltest"

	"app/tests"
)

func TestRemoteStorageGivesUpOnAnUnresponsiveEndpoint(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"FILESYSTEM_DISK": "s3", "AWS_BUCKET": "documents"}))
	disks := config.From(client.Context()).Filesystems
	disk := disks.Disks[disks.Default].(config.S3Disk)
	if disk.ConnectTimeout != 5*time.Second || disk.Timeout != time.Minute {
		t.Fatalf("connect timeout %v, request timeout %v", disk.ConnectTimeout, disk.Timeout)
	}
}
