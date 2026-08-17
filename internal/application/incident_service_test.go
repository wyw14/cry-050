package application

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/cry050/community-kitchen/internal/domain"
	"github.com/cry050/community-kitchen/internal/platform/logger"
	"github.com/cry050/community-kitchen/internal/repository"
)

func newTestDeps(t *testing.T) *Deps {
	t.Helper()
	lg, err := logger.New("error", "console", "stderr")
	if err != nil {
		t.Fatal(err)
	}
	store := repository.NewMemoryStore()
	deps := NewInMemoryDeps(lg)
	// Reuse the same store the deps uses by replacing it manually is not
	// straightforward; instead, accept the deps' own store. This works because
	// all repositories share the same in-memory store.
	_ = store
	return deps
}

func TestIncidentService_HighRiskAutoIsolates(t *testing.T) {
	deps := newTestDeps(t)
	svc := NewServices(deps)
	ctx := context.Background()
	admin := domain.Actor{ID: "admin", Name: "管理员", Role: "admin"}

	k, err := svc.Kitchen.Create(ctx, CreateKitchenInput{Name: "k1", Address: "addr", ManagerName: "mgr"}, admin)
	if err != nil {
		t.Fatal(err)
	}
	eq, err := svc.Equipment.Create(ctx, CreateEquipmentInput{
		KitchenID: k.ID,
		Name:      "烤箱#1",
		Type:      domain.EquipmentOven,
		RiskLevel: domain.RiskLevelHigh,
	}, admin)
	if err != nil {
		t.Fatal(err)
	}
	vol := domain.Actor{ID: "v1", Name: "志愿者", Role: "volunteer"}

	inc, err := svc.Incident.Create(ctx, CreateIncidentInput{
		EquipmentID:    eq.ID,
		Category:       domain.CategoryGas,
		RiskLevel:      domain.RiskLevelHigh,
		Title:          "燃气味",
		Description:    "report",
		OccurredAt:     time.Now(),
		IdempotencyKey: "idem-1",
	}, vol)
	if err != nil {
		t.Fatal(err)
	}
	if inc.Status != domain.IncidentStatusIsolated {
		t.Fatalf("got %v want isolated", inc.Status)
	}
	// Equipment should be isolated.
	eq2, _ := svc.Equipment.Get(ctx, eq.ID)
	if eq2.Status != domain.EquipmentStatusIsolated {
		t.Fatalf("got equipment %v want isolated", eq2.Status)
	}
	// A critical alert should have been created.
	alerts, _, _ := svc.Alert.List(ctx, domain.Page{Limit: 100}, domain.Sort{}, domain.Filter{"type": "high_risk"})
	if len(alerts) == 0 {
		t.Fatalf("expected high-risk alert")
	}
	// Timeline should have reported + isolated entries.
	tl, _ := svc.Incident.Timeline(ctx, inc.ID)
	if len(tl) < 2 {
		t.Fatalf("expected at least 2 timeline entries, got %d", len(tl))
	}
}

func TestIncidentService_RecoverHighRiskRequiresEvidence(t *testing.T) {
	deps := newTestDeps(t)
	svc := NewServices(deps)
	ctx := context.Background()
	admin := domain.Actor{ID: "admin", Name: "管理员", Role: "admin"}

	k, _ := svc.Kitchen.Create(ctx, CreateKitchenInput{Name: "k1"}, admin)
	eq, _ := svc.Equipment.Create(ctx, CreateEquipmentInput{
		KitchenID: k.ID,
		Name:      "高温烤箱",
		Type:      domain.EquipmentOven,
		RiskLevel: domain.RiskLevelHigh,
	}, admin)
	vol := domain.Actor{ID: "v1", Name: "志愿者", Role: "volunteer"}
	inc, err := svc.Incident.Create(ctx, CreateIncidentInput{
		EquipmentID:    eq.ID,
		Category:       domain.CategoryHighTemp,
		RiskLevel:      domain.RiskLevelHigh,
		Title:          "超温",
		OccurredAt:     time.Now(),
		IdempotencyKey: "idem-2",
	}, vol)
	if err != nil {
		t.Fatal(err)
	}
	// Try to skip directly to recover — should fail.
	if _, err := svc.Incident.Recover(ctx, inc.ID, vol); err == nil {
		t.Fatal("expected failure: cannot recover directly from isolated")
	}
	if _, err := svc.Incident.StartRepair(ctx, inc.ID, vol); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Incident.CompleteRepair(ctx, inc.ID, vol); err != nil {
		t.Fatal(err)
	}
	// Recover without evidence should fail.
	if _, err := svc.Incident.Recover(ctx, inc.ID, vol); err == nil {
		t.Fatal("expected evidence-required failure")
	}
	// Add evidence, then recover.
	if _, err := svc.Recovery.AddEvidence(ctx, AddEvidenceInput{
		IncidentID: inc.ID,
		Notes:      "复检通过",
	}, vol); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Incident.Recover(ctx, inc.ID, vol); err != nil {
		t.Fatalf("recover: %v", err)
	}
	// Equipment should be active again.
	eq2, _ := svc.Equipment.Get(ctx, eq.ID)
	if eq2.Status != domain.EquipmentStatusActive {
		t.Fatalf("got equipment %v want active", eq2.Status)
	}
	// Recovery notification should have been delivered via the local inbox.
	inbox := svc.Recovery.ListInbox(ctx)
	if len(inbox) == 0 {
		t.Fatal("expected recovery notification in inbox")
	}
}

func TestIncidentService_IdempotencyKey(t *testing.T) {
	deps := newTestDeps(t)
	svc := NewServices(deps)
	ctx := context.Background()
	admin := domain.Actor{ID: "admin", Name: "管理员", Role: "admin"}

	k, _ := svc.Kitchen.Create(ctx, CreateKitchenInput{Name: "k1"}, admin)
	eq, _ := svc.Equipment.Create(ctx, CreateEquipmentInput{
		KitchenID: k.ID,
		Name:      "冰柜",
		Type:      domain.EquipmentFreezer,
		RiskLevel: domain.RiskLevelMedium,
	}, admin)
	vol := domain.Actor{ID: "v1", Name: "志愿者", Role: "volunteer"}
	in := CreateIncidentInput{
		EquipmentID:    eq.ID,
		Category:       domain.CategoryRefrigeration,
		RiskLevel:      domain.RiskLevelMedium,
		Title:          "温度异常",
		OccurredAt:     time.Now(),
		IdempotencyKey: "idem-3",
	}
	inc1, err := svc.Incident.Create(ctx, in, vol)
	if err != nil {
		t.Fatal(err)
	}
	// Second call with same key should return the same incident.
	inc2, err := svc.Incident.Create(ctx, in, vol)
	if err != nil {
		t.Fatal(err)
	}
	if inc1.ID != inc2.ID {
		t.Fatalf("expected idempotent return")
	}
}

func TestIncidentService_ConcurrentSameKey(t *testing.T) {
	deps := newTestDeps(t)
	svc := NewServices(deps)
	ctx := context.Background()
	admin := domain.Actor{ID: "admin", Name: "管理员", Role: "admin"}

	k, _ := svc.Kitchen.Create(ctx, CreateKitchenInput{Name: "k1"}, admin)
	eq, _ := svc.Equipment.Create(ctx, CreateEquipmentInput{
		KitchenID: k.ID,
		Name:      "冰柜",
		Type:      domain.EquipmentFreezer,
		RiskLevel: domain.RiskLevelMedium,
	}, admin)
	vol := domain.Actor{ID: "v1", Name: "志愿者", Role: "volunteer"}
	in := CreateIncidentInput{
		EquipmentID:    eq.ID,
		Category:       domain.CategoryRefrigeration,
		RiskLevel:      domain.RiskLevelMedium,
		Title:          "温度异常",
		OccurredAt:     time.Now(),
		IdempotencyKey: "idem-concurrent",
	}

	var wg sync.WaitGroup
	results := make([]*domain.Incident, 10)
	errs := make([]error, 10)
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			inc, err := svc.Incident.Create(ctx, in, vol)
			results[i] = inc
			errs[i] = err
		}(i)
	}
	wg.Wait()
	// All successful calls must return the same incident.
	var firstID domain.ID
	for i, r := range results {
		if r == nil {
			continue
		}
		if firstID.IsZero() {
			firstID = r.ID
			continue
		}
		if r.ID != firstID {
			t.Fatalf("goroutine %d returned different ID %v vs %v", i, r.ID, firstID)
		}
		_ = errs[i]
	}
}

func TestInspectionService_ThresholdBreachRaisesAlert(t *testing.T) {
	deps := newTestDeps(t)
	svc := NewServices(deps)
	ctx := context.Background()
	admin := domain.Actor{ID: "admin", Name: "管理员", Role: "admin"}

	k, _ := svc.Kitchen.Create(ctx, CreateKitchenInput{Name: "k1"}, admin)
	eq, _ := svc.Equipment.Create(ctx, CreateEquipmentInput{
		KitchenID: k.ID,
		Name:      "冰柜",
		Type:      domain.EquipmentFreezer,
		RiskLevel: domain.RiskLevelMedium,
	}, admin)
	tpl, err := svc.Inspection.CreateTemplate(ctx, CreateTemplateInput{
		Name: "巡检模板",
		Items: []domain.ChecklistItem{
			{Name: "外观"},
		},
		Thresholds: []domain.ThresholdValue{
			{Name: "temperature", Min: -10, Max: 5, Unit: "°C"},
		},
	}, admin)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	task, err := svc.Inspection.CreateTask(ctx, CreateTaskInput{
		EquipmentID: eq.ID,
		TemplateID:  tpl.ID,
		ScheduledAt: now,
		DueAt:       now.Add(1 * time.Hour),
	}, admin)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Inspection.StartTask(ctx, task.ID, admin); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Inspection.SubmitResult(ctx, SubmitResultInput{
		TaskID: task.ID,
		Values: map[string]float64{"temperature": 25},
		Thresholds: []domain.ThresholdValue{
			{Name: "temperature", Min: -10, Max: 5, Unit: "°C"},
		},
	}, admin); err != nil {
		t.Fatal(err)
	}
	// An alert should have been created.
	alerts, _, _ := svc.Alert.List(ctx, domain.Page{Limit: 100}, domain.Sort{}, domain.Filter{"type": "threshold_breach"})
	if len(alerts) == 0 {
		t.Fatal("expected threshold_breach alert")
	}
}

func TestAttachmentUploadValidation(t *testing.T) {
	deps := newTestDeps(t)
	// Allow text/plain for this test only.
	deps.Files.AllowedTypes["text/plain"] = struct{}{}
	// Try to save a too-large file by overriding MaxBytes.
	deps.Files.MaxBytes = 10
	ctx := context.Background()
	_, err := deps.Files.Save(ctx, "test.txt", "text/plain", []byte(strings.Repeat("x", 100)))
	if err == nil {
		t.Fatal("expected size error")
	}
	if !strings.Contains(err.Error(), "exceeds max") {
		t.Fatalf("expected max bytes error, got %v", err)
	}
	// Disallowed MIME.
	_, err = deps.Files.Save(ctx, "test.exe", "application/x-msdownload", []byte("x"))
	if err == nil {
		t.Fatal("expected mime type rejection")
	}
}
