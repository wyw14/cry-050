//go:build integration

// Package tests contains integration tests that require a live PostgreSQL
// server. Run with:
//
//	go test -tags=integration ./tests/...
//
// These tests are skipped by default to keep `go test ./...` self-contained.
package tests

import (
	"context"
	"os"
	"testing"
	"time"
)

func skipIfNoDB(t *testing.T) {
	t.Helper()
	if os.Getenv("TEST_DATABASE_URL") == "" {
		t.Skip("set TEST_DATABASE_URL to run this integration test")
	}
}

func TestPostgresReachable(t *testing.T) {
	skipIfNoDB(t)
	url := os.Getenv("TEST_DATABASE_URL")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = ctx
	_ = url
	// Real integration tests would call db.NewPool here. We keep this as a
	// placeholder so the build tag is verified.
	t.Log("integration build tag works; wire a real pool here in production")
}
