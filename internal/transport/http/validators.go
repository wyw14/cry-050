package httptransport

import (
	"strings"

	"github.com/go-playground/validator/v10"
)

// registerCustomValidators wires the domain-specific validators into a
// validator.Validate. Used both for the gin binding and direct validation.
func registerCustomValidators(v *validator.Validate) {
	_ = v.RegisterValidation("risklevel", func(fl validator.FieldLevel) bool {
		val := fl.Field().String()
		switch strings.ToLower(val) {
		case "low", "medium", "high", "none":
			return true
		}
		return false
	})
	_ = v.RegisterValidation("incidentstatus", func(fl validator.FieldLevel) bool {
		val := fl.Field().String()
		switch val {
		case "pending_confirmation", "isolated", "repairing", "pending_reinspect", "recovered", "scrapped":
			return true
		}
		return false
	})
	_ = v.RegisterValidation("equipmentstatus", func(fl validator.FieldLevel) bool {
		val := fl.Field().String()
		switch val {
		case "active", "isolated", "repairing", "standby", "scrapped":
			return true
		}
		return false
	})
	_ = v.RegisterValidation("equipmenttype", func(fl validator.FieldLevel) bool {
		val := fl.Field().String()
		switch val {
		case "oven", "freezer", "smoke_hood", "gas_stove", "refrigerator":
			return true
		}
		return false
	})
	_ = v.RegisterValidation("incidentcategory", func(fl validator.FieldLevel) bool {
		val := fl.Field().String()
		switch val {
		case "gas", "high_temp", "smoke", "refrigeration", "electrical", "other":
			return true
		}
		return false
	})
	_ = v.RegisterValidation("idemkey", func(fl validator.FieldLevel) bool {
		val := fl.Field().String()
		if val == "" {
			return false
		}
		if len(val) > 128 {
			return false
		}
		for _, r := range val {
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == ':' {
				continue
			}
			return false
		}
		return true
	})
}
