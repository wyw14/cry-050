package domain

import (
	"testing"
	"time"
)

func TestNewIncident_HighRiskStartsIsolated(t *testing.T) {
	actor := Actor{ID: "u1", Name: "张三", Role: "volunteer"}
	cases := []struct {
		category IncidentCategory
		want     IncidentStatus
	}{
		{CategoryGas, IncidentStatusIsolated},
		{CategoryHighTemp, IncidentStatusIsolated},
		{CategorySmoke, IncidentStatusPending},
		{CategoryRefrigeration, IncidentStatusPending},
	}
	for _, c := range cases {
		t.Run(string(c.category), func(t *testing.T) {
			inc, err := NewIncident("eq1", "k1", actor, c.category, RiskLevelHigh, "title", "desc", time.Now(), "idem-1")
			if err != nil {
				t.Fatalf("NewIncident: %v", err)
			}
			if inc.Status != c.want {
				t.Fatalf("got %v want %v", inc.Status, c.want)
			}
		})
	}
}

func TestIncident_RecoverHighRiskRequiresEvidence(t *testing.T) {
	actor := Actor{ID: "u1", Name: "张三", Role: "volunteer"}
	inc, err := NewIncident("eq1", "k1", actor, CategoryGas, RiskLevelHigh, "gas smell", "desc", time.Now(), "idem-2")
	if err != nil {
		t.Fatalf("NewIncident: %v", err)
	}
	// Cannot go directly from isolated -> recovered even with evidence.
	if err := inc.Recover(actor, true); err == nil {
		t.Fatalf("expected transition failure from %v to recovered", inc.Status)
	}
	// Move to repairing -> pending_reinspect.
	if err := inc.StartRepair(actor); err != nil {
		t.Fatalf("StartRepair: %v", err)
	}
	if err := inc.CompleteRepair(actor); err != nil {
		t.Fatalf("CompleteRepair: %v", err)
	}
	// Without evidence, Recover should fail.
	if err := inc.Recover(actor, false); err == nil {
		t.Fatalf("expected evidence-required failure")
	}
	// With evidence, Recover should succeed.
	if err := inc.Recover(actor, true); err != nil {
		t.Fatalf("Recover with evidence: %v", err)
	}
	if inc.Status != IncidentStatusRecovered {
		t.Fatalf("got %v want recovered", inc.Status)
	}
}

func TestIncident_Transitions_NonHighRisk(t *testing.T) {
	actor := Actor{ID: "u1", Name: "张三", Role: "volunteer"}
	inc, err := NewIncident("eq1", "k1", actor, CategorySmoke, RiskLevelMedium, "smoke", "desc", time.Now(), "idem-3")
	if err != nil {
		t.Fatalf("NewIncident: %v", err)
	}
	// pending -> confirm -> isolated
	if err := inc.Confirm(actor); err != nil {
		t.Fatalf("Confirm: %v", err)
	}
	if inc.Status != IncidentStatusIsolated {
		t.Fatalf("got %v want isolated", inc.Status)
	}
	if err := inc.StartRepair(actor); err != nil {
		t.Fatalf("StartRepair: %v", err)
	}
	if err := inc.CompleteRepair(actor); err != nil {
		t.Fatalf("CompleteRepair: %v", err)
	}
	if err := inc.Recover(actor, false); err != nil {
		t.Fatalf("Recover (non-high-risk, no evidence required): %v", err)
	}
}

func TestIncident_ScrapIsTerminal(t *testing.T) {
	actor := Actor{ID: "u1", Name: "张三", Role: "volunteer"}
	inc, err := NewIncident("eq1", "k1", actor, CategoryElectrical, RiskLevelMedium, "elec", "desc", time.Now(), "idem-4")
	if err != nil {
		t.Fatalf("NewIncident: %v", err)
	}
	if err := inc.Scrap(actor); err != nil {
		t.Fatalf("Scrap: %v", err)
	}
	if err := inc.Confirm(actor); err == nil {
		t.Fatalf("expected transition failure after scrap")
	}
}

func TestIncident_IdempotencyKey_Required(t *testing.T) {
	actor := Actor{ID: "u1", Name: "张三", Role: "volunteer"}
	if _, err := NewIncident("eq1", "k1", actor, CategoryOther, RiskLevelMedium, "title", "", time.Now(), ""); err == nil {
		t.Fatalf("expected error for empty idempotency key")
	}
}

func TestNewIncident_OccurredAtInFutureRejected(t *testing.T) {
	actor := Actor{ID: "u1", Name: "张三", Role: "volunteer"}
	future := time.Now().Add(1 * time.Hour)
	if _, err := NewIncident("eq1", "k1", actor, CategoryOther, RiskLevelMedium, "title", "", future, "idem-5"); err == nil {
		t.Fatalf("expected error for future occurred_at")
	}
}

func TestEquipment_StateTransitions(t *testing.T) {
	eq, err := NewEquipment("k1", "t1", "烤箱#1", EquipmentOven, "SN001", RiskLevelHigh, "烘焙区")
	if err != nil {
		t.Fatalf("NewEquipment: %v", err)
	}
	if eq.Status != EquipmentStatusActive {
		t.Fatalf("got %v want active", eq.Status)
	}
	if err := eq.MarkStatus(EquipmentStatusIsolated); err != nil {
		t.Fatalf("MarkStatus isolated: %v", err)
	}
	if err := eq.MarkStatus(EquipmentStatusActive); err == nil {
		t.Fatalf("cannot go directly from isolated to active (needs reinspection)")
	}
	if err := eq.MarkStatus(EquipmentStatusRepairing); err != nil {
		t.Fatalf("MarkStatus repairing: %v", err)
	}
	if err := eq.MarkStatus(EquipmentStatusStandby); err != nil {
		t.Fatalf("MarkStatus standby: %v", err)
	}
	if err := eq.MarkStatus(EquipmentStatusActive); err != nil {
		t.Fatalf("MarkStatus active: %v", err)
	}
	if err := eq.MarkStatus(EquipmentStatusScrapped); err != nil {
		t.Fatalf("MarkStatus scrapped: %v", err)
	}
	if err := eq.MarkStatus(EquipmentStatusActive); err == nil {
		t.Fatalf("cannot transition from scrapped")
	}
}
