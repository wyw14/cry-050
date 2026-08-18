package application

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/cry050/community-kitchen/internal/domain"
	"go.uber.org/zap"
)

func TestConcurrentIncidentRetryProducesOneSideEffectSet(t *testing.T) {
	deps := NewInMemoryDeps(zap.NewNop())
	eq, err := domain.NewEquipment("kitchen-1", "team-1", "燃气灶", domain.EquipmentGasStove, "gas-1", domain.RiskLevelHigh, "一层")
	if err != nil {
		t.Fatal(err)
	}
	if err := deps.Equipment.Create(context.Background(), eq); err != nil {
		t.Fatal(err)
	}
	service := NewIncidentService(deps)
	input := CreateIncidentInput{EquipmentID: eq.ID, Category: domain.CategoryGas, RiskLevel: domain.RiskLevelHigh, Title: "燃气泄漏", OccurredAt: time.Now().UTC(), IdempotencyKey: "report-006"}
	actor := domain.Actor{ID: "volunteer-1", Name: "志愿者"}
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(8)
	ids := make(chan domain.ID, 8)
	errs := make(chan error, 8)
	for i := 0; i < 8; i++ {
		go func() {
			defer wg.Done()
			<-start
			inc, err := service.Create(context.Background(), input, actor)
			if err != nil {
				errs <- err
				return
			}
			ids <- inc.ID
		}()
	}
	close(start)
	wg.Wait()
	close(ids)
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent retry failed: %v", err)
	}
	var first domain.ID
	for id := range ids {
		if first.IsZero() {
			first = id
		}
		if id != first {
			t.Fatalf("different incident ids: %s and %s", first, id)
		}
	}
	incidents, total, err := deps.Incidents.List(context.Background(), domain.Page{Limit: 20}, domain.Sort{}, domain.Filter{})
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(incidents) != 1 {
		t.Fatalf("incidents = %d/%d", total, len(incidents))
	}
	alerts, err := deps.Alerts.ListOpen(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(alerts) != 1 {
		t.Fatalf("open alerts = %d", len(alerts))
	}
	suspensions, err := deps.Recovery.ListSuspensionsByEquipment(context.Background(), eq.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(suspensions) != 1 {
		t.Fatalf("suspensions = %d", len(suspensions))
	}
}
