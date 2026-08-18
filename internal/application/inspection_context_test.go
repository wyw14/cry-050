package application

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestMarkOverdueStopsBeforeCancelledRunWrites(t *testing.T) {
	deps := NewInMemoryDeps(nil)
	service := NewInspectionService(deps)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := service.MarkOverdue(ctx, time.Now().UTC())
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("MarkOverdue error = %v, want context.Canceled", err)
	}
}
