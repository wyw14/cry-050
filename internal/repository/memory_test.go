package repository

import (
	"context"
	"testing"
	"time"

	"github.com/cry050/community-kitchen/internal/domain"
)

func TestMemoryStore_KitchenCRUD(t *testing.T) {
	store := NewMemoryStore()
	repo := NewMemoryKitchenRepository(store)
	ctx := context.Background()
	k, err := domain.NewKitchen("k1", "addr", "mgr")
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.CreateKitchen(ctx, k); err != nil {
		t.Fatal(err)
	}
	got, err := repo.GetKitchen(ctx, k.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "k1" {
		t.Fatalf("got %v want k1", got.Name)
	}
	items, total, err := repo.ListKitchens(ctx, domain.Page{Limit: 10}, domain.Sort{}, domain.Filter{})
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(items) != 1 {
		t.Fatalf("expected 1 got %d/%d", len(items), total)
	}
	if err := repo.DeleteKitchen(ctx, k.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.GetKitchen(ctx, k.ID); err == nil {
		t.Fatal("expected not found")
	}
}

func TestMemoryStore_IncidentIdempotencyKey(t *testing.T) {
	store := NewMemoryStore()
	repo := NewMemoryIncidentRepository(store)
	ctx := context.Background()
	actor := domain.Actor{ID: "u1", Name: "张三", Role: "volunteer"}
	inc, err := domain.NewIncident("eq1", "k1", actor, domain.CategoryGas, domain.RiskLevelHigh, "title", "", time.Now(), "idem-key-1")
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.Create(ctx, inc); err != nil {
		t.Fatal(err)
	}
	// Re-creating with the same key should fail.
	dup, err := domain.NewIncident("eq1", "k1", actor, domain.CategoryGas, domain.RiskLevelHigh, "title", "", inc.OccurredAt, "idem-key-1")
	if err != nil {
		t.Fatal(err)
	}
	dup.ID = domain.NewID()
	if err := repo.Create(ctx, dup); err == nil {
		t.Fatal("expected duplicate error")
	}
	// GetByIdempotencyKey retrieves the original.
	got, err := repo.GetByIdempotencyKey(ctx, "idem-key-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != inc.ID {
		t.Fatalf("got %v want %v", got.ID, inc.ID)
	}
}

func TestMemoryStore_OptimisticConcurrency(t *testing.T) {
	store := NewMemoryStore()
	repo := NewMemoryEquipmentRepository(store)
	ctx := context.Background()
	eq, err := domain.NewEquipment("k1", "", "烤箱", domain.EquipmentOven, "SN1", domain.RiskLevelHigh, "loc")
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.Create(ctx, eq); err != nil {
		t.Fatal(err)
	}
	// Read twice and mutate one copy; expect the other to fail.
	a, _ := repo.Get(ctx, eq.ID)
	b, _ := repo.Get(ctx, eq.ID)
	if err := a.Update("oven-a", "loc", "mfr", "notes"); err != nil {
		t.Fatal(err)
	}
	if err := repo.Update(ctx, a); err != nil {
		t.Fatal(err)
	}
	if err := b.Update("oven-b", "loc", "mfr", "notes"); err != nil {
		t.Fatal(err)
	}
	if err := repo.Update(ctx, b); err == nil {
		t.Fatal("expected conflict on stale version")
	}
}
