package domain

import "testing"

func TestReinspectionEvidenceRequiresNamedInspector(t *testing.T) {
	evidence, err := NewReinspectionEvidence(ID("incident-1"), ID("equipment-1"), Actor{}, "temperature returned to safe range", "")
	if err == nil && evidence != nil && evidence.Confirmed {
		t.Fatal("evidence from an unidentified inspector must not be immediately trusted")
	}
}
