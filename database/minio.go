package database

import (
	"context"
	"log"
	"fmt"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"hcmosi-backend/config"
)

var MinioClient *minio.Client

func InitMinio() {
	cfg := config.Cfg
	useSSL := cfg.MinioUseSSL

	client, err := minio.New(cfg.MinioEndpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.MinioAccess, cfg.MinioSecret, ""),
		Secure: useSSL,
	})
	if err != nil {
		log.Fatalf("failed init minio: %v", err)
	}

	MinioClient = client

	// ensure bucket exists
	ctx := context.Background()
	exists, err := client.BucketExists(ctx, cfg.MinioBucket)
	if err != nil {
		log.Fatalf("minio bucket check error: %v", err)
	}
	if !exists {
		if err := client.MakeBucket(ctx, cfg.MinioBucket, minio.MakeBucketOptions{}); err != nil {
			log.Fatalf("failed create bucket: %v", err)
		}
	}

	fmt.Println("✅ Minio initialized successfully")
}
