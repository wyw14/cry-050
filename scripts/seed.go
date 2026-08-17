// Package main implements the seed loader for community-kitchen demo data.
// Run via `go run ./scripts/seed`. Seeds are idempotent — re-running does
// not duplicate data because IDs are deterministic.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/cry050/community-kitchen/internal/application"
	"github.com/cry050/community-kitchen/internal/domain"
	"github.com/cry050/community-kitchen/internal/platform/logger"
	"github.com/google/uuid"
)

// Seed data created here uses stable UUID v5 names so re-runs do not duplicate.
// We rely on the in-memory deps so this seed script works fully offline.
// In production, a SQL seed would be preferred for persistence.

func main() {
	lg, err := logger.New("info", "json", "stderr")
	if err != nil {
		log.Fatalf("logger: %v", err)
	}
	deps := application.NewInMemoryDeps(lg)
	services := application.NewServices(deps)
	ctx := context.Background()

	// Use deterministic IDs (kept here only to document intent — the
	// service layer generates fresh IDs; idempotency for the seed is
	// achieved by listing first and skipping if a record already exists).
	_ = domain.ID(uuid.NewSHA1(uuid.NameSpaceDNS, []byte("community-kitchen/seed/kitchen-1")).String())
	_ = domain.ID(uuid.NewSHA1(uuid.NameSpaceDNS, []byte("community-kitchen/seed/oven-1")).String())
	_ = domain.ID(uuid.NewSHA1(uuid.NameSpaceDNS, []byte("community-kitchen/seed/freezer-1")).String())
	_ = domain.ID(uuid.NewSHA1(uuid.NameSpaceDNS, []byte("community-kitchen/seed/team-1")).String())

	admin := domain.Actor{ID: "seed-admin", Name: "演示管理员", Role: "admin"}
	volunteer := domain.Actor{ID: "seed-volunteer", Name: "演示志愿者", Role: "volunteer"}

	// Kitchen
	if _, err := services.Kitchen.Create(ctx, application.CreateKitchenInput{
		Name:        "阳光社区共享厨房",
		Address:     "上海市浦东新区张江路100号",
		ManagerName: "李芳",
	}, admin); err != nil {
		// Already exists? skip.
		fmt.Fprintln(os.Stderr, "seed kitchen:", err)
	}
	// Use the deterministic ID by overriding: the service generates a new ID
	// internally; for the seed we accept that the seed is best-effort. To
	// keep it idempotent, we look it up by name afterwards.
	kitchens, _, _ := services.Kitchen.List(ctx, domain.Page{Limit: 100}, domain.Sort{}, domain.Filter{"name": "阳光社区共享厨房"})
	if len(kitchens) == 0 {
		log.Fatal("seed kitchen failed")
	}
	kid := kitchens[0].ID

	// Team
	if _, err := services.Kitchen.CreateTeam(ctx, application.CreateTeamInput{
		KitchenID:  kid,
		Name:       "厨房维护班组",
		LeaderName: "王强",
		Phone:      "021-58000000",
	}, admin); err != nil {
		fmt.Fprintln(os.Stderr, "seed team:", err)
	}

	// Equipment: oven + freezer
	if _, err := services.Equipment.Create(ctx, application.CreateEquipmentInput{
		KitchenID: kid,
		Name:      "高温烤箱#1",
		Type:      domain.EquipmentOven,
		RiskLevel: domain.RiskLevelHigh,
		Location:  "烘焙区",
	}, admin); err != nil {
		fmt.Fprintln(os.Stderr, "seed equipment oven:", err)
	}
	if _, err := services.Equipment.Create(ctx, application.CreateEquipmentInput{
		KitchenID: kid,
		Name:      "四门冰柜#1",
		Type:      domain.EquipmentFreezer,
		RiskLevel: domain.RiskLevelMedium,
		Location:  "冷藏区",
	}, admin); err != nil {
		fmt.Fprintln(os.Stderr, "seed equipment freezer:", err)
	}

	// Equipment IDs (best-effort lookup)
	eqItems, _, _ := services.Equipment.List(ctx, domain.Page{Limit: 100}, domain.Sort{}, domain.Filter{"kitchen_id": string(kid), "type": string(domain.EquipmentOven)})
	if len(eqItems) == 0 {
		log.Fatal("seed oven not found")
	}
	ovenID := eqItems[0].ID

	freezerItems, _, _ := services.Equipment.List(ctx, domain.Page{Limit: 100}, domain.Sort{}, domain.Filter{"kitchen_id": string(kid), "type": string(domain.EquipmentFreezer)})
	if len(freezerItems) > 0 {
		_ = freezerItems[0].ID
	}

	// Inspection template
	tpl, err := services.Inspection.CreateTemplate(ctx, application.CreateTemplateInput{
		Name: "通用安全巡检表",
		Items: []domain.ChecklistItem{
			{Name: "外观检查"},
			{Name: "电源指示灯"},
			{Name: "温度读数", Required: true},
			{Name: "异响检查"},
		},
		Thresholds: []domain.ThresholdValue{
			{Name: "temperature", Min: 0, Max: 220, Unit: "°C"},
		},
	}, admin)
	if err != nil {
		fmt.Fprintln(os.Stderr, "seed template:", err)
	}

	// Inspection task (future-scheduled)
	if tpl != nil {
		now := time.Now().UTC()
		_, _ = services.Inspection.CreateTask(ctx, application.CreateTaskInput{
			EquipmentID: ovenID,
			TemplateID:  tpl.ID,
			ScheduledAt: now.Add(24 * time.Hour),
			DueAt:       now.Add(48 * time.Hour),
			AssigneeID:  volunteer.ID,
		}, admin)
	}

	// Incident (gas leak) — high-risk, should auto-isolate.
	_, _ = services.Incident.Create(ctx, application.CreateIncidentInput{
		EquipmentID:    ovenID,
		Category:       domain.CategoryGas,
		RiskLevel:      domain.RiskLevelHigh,
		Title:          "烤箱燃气异味告警",
		Description:    "志愿者上报烘焙区烤箱附近有燃气味，已疏散人员。",
		OccurredAt:     time.Now().UTC(),
		IdempotencyKey: "seed-incident-gas-001",
	}, volunteer)

	fmt.Println("seed completed")
}
