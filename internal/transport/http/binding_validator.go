package httptransport

import (
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

// bindingValidator wraps a *validator.Validate to implement gin's
// binding.StructValidator interface. It exists so we can keep our custom
// validators registered on the same instance that gin uses to validate
// request bodies.
type bindingValidator struct {
	v *validator.Validate
}

func newBindingValidator(v *validator.Validate) *bindingValidator {
	return &bindingValidator{v: v}
}

// Ensure the gin default binding.Validator is replaced with our wrapper so
// custom validators (risklevel, equipmenttype, etc.) are recognised by
// ShouldBindJSON.
var _ binding.StructValidator = (*bindingValidator)(nil)

// ValidateStruct routes the call to the underlying validator.Validate.
func (b *bindingValidator) ValidateStruct(obj interface{}) error {
	if obj == nil {
		return nil
	}
	return b.v.Struct(obj)
}

// Engine returns the underlying validator engine for callers that want to
// register additional validators.
func (b *bindingValidator) Engine() interface{} {
	return b.v
}
