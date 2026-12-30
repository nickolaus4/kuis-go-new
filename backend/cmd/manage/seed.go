package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"mathsmp/backend/internal/config"
	"mathsmp/backend/internal/db"
	"mathsmp/backend/internal/db/sqlcdb"
	"mathsmp/backend/internal/media"
	"mathsmp/backend/internal/seed"
	"mathsmp/backend/internal/storage"
)

func runSeed(args []string) error {
	if len(args) != 1 || args[0] != "dev" {
		return errors.New("pemakaian: manage seed dev")
	}
	if os.Getenv("APP_ENV") == "production" {
		return errors.New("seed dev ditolak: APP_ENV=production")
	}
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	store, err := storage.NewS3(storage.S3Config{
		Endpoint: cfg.S3.Endpoint, AccessKey: cfg.S3.AccessKey, SecretKey: cfg.S3.SecretKey,
		Bucket: cfg.S3.Bucket, Region: cfg.S3.Region, UseSSL: cfg.S3.UseSSL,
	})
	if err != nil {
		return err
	}
	if err := store.EnsureBucket(ctx); err != nil {
		return err
	}
	if err := seed.Run(ctx, pool, media.NewHandler(sqlcdb.New(pool), store, cfg.MaxUploadBytes)); err != nil {
		return err
	}
	fmt.Println("data contoh siap")
	return nil
}
