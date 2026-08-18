package application

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/cry050/community-kitchen/internal/platform/storage"
)

func TestCancelledInspectionAttachmentLeavesNoPublishedOrPartialFile(t *testing.T) {
	root := t.TempDir()
	files, err := storage.NewLocalFileStorage(root, 1024*1024, []string{"application/pdf"})
	if err != nil {
		t.Fatal(err)
	}
	service := NewInspectionService(&Deps{Files: files})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = service.SaveEvidenceAttachment(ctx, "inspection.pdf", "application/pdf", []byte("inspection evidence"))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("save error = %v", err)
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("cancelled save left files: %v", entries)
	}
}
