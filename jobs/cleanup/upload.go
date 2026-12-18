package cleanup

import (
	"context"
	"io"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/storage"
)

func localDisk(ctx context.Context) bool {
	cfg := config.From(ctx).Filesystems
	_, local := cfg.Disks[cfg.Default].(config.LocalDisk)
	return local
}

func stagingDirectory(path string) string {
	return path + ".upload"
}

func WriteUpload(ctx context.Context, path string, src io.Reader) error {
	if tx, ok := db.ObserveTransaction(ctx); ok {
		laravel.OnFinish(ctx, func(ctx context.Context) error {
			if outcome, done := tx.Outcome(); done && outcome == db.TransactionRolledBack {
				Delete{Path: path}.try(ctx)
			}
			return nil
		})
	}
	if localDisk(ctx) {
		return WriteLocalUpload(ctx, storage.From(ctx), path, src)
	}
	return storage.WriteStream(ctx, path, src)
}

func WriteLocalUpload(ctx context.Context, disk *storage.Disk, path string, src io.Reader) error {
	dir := stagingDirectory(path)
	staged := dir + "/data"
	if err := disk.WriteStream(ctx, staged, src); err != nil {
		return err
	}
	if err := disk.Move(ctx, staged, path); err != nil {
		return err
	}
	return disk.DeleteDirectory(ctx, dir)
}
