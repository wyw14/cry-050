package domain

import (
	"testing"
	"time"
)

func TestIncidentStatusTransitionAdvancesVersion(t *testing.T) {
	incident, err := NewIncident(ID("equipment-1"), ID("kitchen-1"), Actor{ID: "volunteer-1", Name: "volunteer"}, IncidentCategory("other"), RiskLevel("medium"), "temperature alarm", "details", time.Now().UTC(), "idem-version")
	if err != nil { t.Fatal(err) }
	before := incident.Version
	if err := incident.Confirm(Actor{ID: "lead-1", Name: "lead"}); err != nil { t.Fatal(err) }
	if incident.Version != before+1 {
		t.Fatalf("status changed without optimistic version advance: before=%d after=%d", before, incident.Version)
	}
}
