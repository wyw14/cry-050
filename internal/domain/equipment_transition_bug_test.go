package domain

import "testing"

func TestEquipmentCannotSkipRepairFromIsolatedToStandby(t *testing.T) {
	equipment := &Equipment{Status: EquipmentStatusIsolated}
	if err := equipment.MarkStatus(EquipmentStatusStandby); err == nil {
		t.Fatal("isolated equipment must enter repairing before standby")
	}
	if equipment.Status != EquipmentStatusIsolated {
		t.Fatalf("rejected transition changed status: %s", equipment.Status)
	}
}
