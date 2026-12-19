package storage

import (
	"context"
	"testing"
)

func TestPresignValidation(t *testing.T) {
	var nilSvc *S3Service
	if _, err := nilSvc.PresignPut(context.Background(), "banners", "a.jpg", "image/jpeg", 1024); err == nil {
		t.Fatal("expected error when S3Service is nil")
	}

	svc := &S3Service{bucket: "test"}
	if _, err := svc.PresignPut(context.Background(), "banners", "a.exe", "application/octet-stream", 1024); err == nil {
		t.Fatal("expected error for unsupported mime type")
	}
	if _, err := svc.PresignPut(context.Background(), "banners", "a.jpg", "image/jpeg", MaxUploadBytes+1); err == nil {
		t.Fatal("expected error for oversized file")
	}
	if _, err := svc.PresignPut(context.Background(), "banners", "a.jpg", "image/jpeg", 0); err == nil {
		t.Fatal("expected error for zero-byte file")
	}
}

func TestSanitizeSlug(t *testing.T) {
	got := sanitizeSlug("  Kashmir Hero Banner 2026!.png ")
	if got != "kashmir-hero-banner-2026png" {
		t.Fatalf("unexpected sanitized slug: %q", got)
	}
}
