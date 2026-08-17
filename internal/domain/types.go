package domain

import "time"

// Timestamps bundle the common time columns persisted by aggregates.
type Timestamps struct {
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// RiskLevel categorises the severity of an incident or equipment.
type RiskLevel string

const (
	RiskLevelLow    RiskLevel = "low"
	RiskLevelMedium RiskLevel = "medium"
	RiskLevelHigh   RiskLevel = "high"
	RiskLevelNone   RiskLevel = "none"
)

func (r RiskLevel) Valid() bool {
	switch r {
	case RiskLevelLow, RiskLevelMedium, RiskLevelHigh, RiskLevelNone:
		return true
	}
	return false
}

// IncidentCategory classifies the type of failure.
type IncidentCategory string

const (
	CategoryGas           IncidentCategory = "gas"
	CategoryHighTemp      IncidentCategory = "high_temp"
	CategorySmoke         IncidentCategory = "smoke"
	CategoryRefrigeration IncidentCategory = "refrigeration"
	CategoryElectrical    IncidentCategory = "electrical"
	CategoryOther         IncidentCategory = "other"
)

func (c IncidentCategory) Valid() bool {
	switch c {
	case CategoryGas, CategoryHighTemp, CategorySmoke, CategoryRefrigeration, CategoryElectrical, CategoryOther:
		return true
	}
	return false
}

// IsHighRiskCategory reports whether the category implies gas or high temperature hazards
// which must transit through Isolated state and cannot be reopened without re-inspection.
func (c IncidentCategory) IsHighRisk() bool {
	return c == CategoryGas || c == CategoryHighTemp
}

// EquipmentType enumerates the main categories of shared kitchen equipment.
type EquipmentType string

const (
	EquipmentOven         EquipmentType = "oven"
	EquipmentFreezer      EquipmentType = "freezer"
	EquipmentSmokeHood    EquipmentType = "smoke_hood"
	EquipmentGasStove     EquipmentType = "gas_stove"
	EquipmentRefrigerator EquipmentType = "refrigerator"
)

func (e EquipmentType) Valid() bool {
	switch e {
	case EquipmentOven, EquipmentFreezer, EquipmentSmokeHood, EquipmentGasStove, EquipmentRefrigerator:
		return true
	}
	return false
}

// IsHighRiskType reports whether the equipment type is gas/high-temp, which forces
// incidents into isolation first.
func (e EquipmentType) IsHighRisk() bool {
	return e == EquipmentOven || e == EquipmentGasStove
}
