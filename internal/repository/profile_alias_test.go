package repository

import (
	"context"
	"testing"
	"time"

	"github.com/cry050/community-kitchen/internal/domain"
)

func TestProfileReadDoesNotExposeMetadataMap(t *testing.T) {
	store := NewMemoryStore()
	repo := NewMemoryProfileRepository(store)
	p, err := domain.NewEquipmentProfile("equipment-1", "厂商", "型号", time.Time{}, 0, "CNY", time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	p.Metadata = map[string]string{"serial": "A-1", "zone": "冷藏区"}
	if err := repo.Upsert(context.Background(), p); err != nil {
		t.Fatal(err)
	}
	got, err := repo.Get(context.Background(), p.EquipmentID)
	if err != nil {
		t.Fatal(err)
	}
	got.Metadata["serial"] = "tampered"
	delete(got.Metadata, "zone")
	again, err := repo.Get(context.Background(), p.EquipmentID)
	if err != nil {
		t.Fatal(err)
	}
	if again.Metadata["serial"] != "A-1" || again.Metadata["zone"] != "冷藏区" {
		t.Fatalf("metadata leaked: %#v", again.Metadata)
	}
}
