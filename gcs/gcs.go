package gcs

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"cloud.google.com/go/storage"
	"google.golang.org/api/option"
)

var (
	gcsClient  *storage.Client
	bucketName string
)

// InitGCS initializes the Google Cloud Storage client
func InitGCS() error {
	bucketName = os.Getenv("GCS_BUCKET_NAME")
	if bucketName == "" {
		return fmt.Errorf("GCS_BUCKET_NAME environment variable is not set")
	}

	ctx := context.Background()
	var err error

	credsJSON := os.Getenv("GCS_CREDENTIALS_JSON")
	if credsJSON != "" {
		var credsBytes []byte
		if strings.HasPrefix(strings.TrimSpace(credsJSON), "{") {
			credsBytes = []byte(credsJSON)
		} else {
			decoded, errDec := base64.StdEncoding.DecodeString(credsJSON)
			if errDec != nil {
				credsBytes = []byte(credsJSON)
			} else {
				credsBytes = decoded
			}
		}
		gcsClient, err = storage.NewClient(ctx, option.WithCredentialsJSON(credsBytes))
	} else {
		gcsClient, err = storage.NewClient(ctx)
	}

	if err != nil {
		return fmt.Errorf("failed to create GCS client: %v", err)
	}

	return nil
}

// UploadFile uploads a file to GCS and returns its public URL
func UploadFile(file multipart.File, header *multipart.FileHeader) (string, error) {
	if gcsClient == nil {
		return "", fmt.Errorf("GCS client is not initialized. Check your environment variables.")
	}
	if bucketName == "" {
		return "", fmt.Errorf("GCS bucket name is not configured")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Second)
	defer cancel()

	ext := filepath.Ext(header.Filename)
	if ext == "" {
		ext = ".webp"
	}
	uniqueName := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)

	bh := gcsClient.Bucket(bucketName)
	obj := bh.Object(uniqueName)

	w := obj.NewWriter(ctx)
	w.CacheControl = "public, max-age=86400"
	
	if ext == ".webp" {
		w.ContentType = "image/webp"
	} else if ext == ".jpg" || ext == ".jpeg" {
		w.ContentType = "image/jpeg"
	} else if ext == ".png" {
		w.ContentType = "image/png"
	}

	if _, err := io.Copy(w, file); err != nil {
		_ = w.Close()
		return "", fmt.Errorf("failed to write file bytes to GCS bucket: %v", err)
	}

	if err := w.Close(); err != nil {
		return "", fmt.Errorf("failed to close GCS object writer: %v", err)
	}

	_ = obj.ACL().Set(ctx, storage.AllUsers, storage.RoleReader)

	publicURL := fmt.Sprintf("https://storage.googleapis.com/%s/%s", bucketName, uniqueName)
	return publicURL, nil
}
