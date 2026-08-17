package httptransport

import (
	"net/http"

	"github.com/cry050/community-kitchen/internal/application"
	"github.com/cry050/community-kitchen/internal/domain"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type EquipmentHandler struct {
	svc     *application.EquipmentService
	incSvc  *application.IncidentService
	profSvc *application.ProfileService
	val     *validator.Validate
}

type equipmentCreateInput struct {
	KitchenID    domain.ID            `json:"kitchen_id" binding:"required"`
	TeamID       domain.ID            `json:"team_id"`
	Name         string               `json:"name" binding:"required,max=100"`
	Type         domain.EquipmentType `json:"type" binding:"required,equipmenttype"`
	SerialNumber string               `json:"serial_number" binding:"max=100"`
	RiskLevel    domain.RiskLevel     `json:"risk_level" binding:"risklevel"`
	Location     string               `json:"location" binding:"max=200"`
	Manufacturer string               `json:"manufacturer" binding:"max=100"`
	Notes        string               `json:"notes" binding:"max=2000"`
}

type equipmentUpdateInput struct {
	Name         string `json:"name" binding:"required,max=100"`
	Location     string `json:"location" binding:"max=200"`
	Manufacturer string `json:"manufacturer" binding:"max=100"`
	Notes        string `json:"notes" binding:"max=2000"`
}

type profileUpsertInput struct {
	Manufacturer   string            `json:"manufacturer" binding:"max=100"`
	ModelNumber    string            `json:"model_number" binding:"max=100"`
	PurchasePrice  float64           `json:"purchase_price"`
	Currency       string            `json:"currency" binding:"max=10"`
	WarrantyExpiry string            `json:"warranty_expiry"`
	Metadata       map[string]string `json:"metadata"`
}

var equipmentSortWhitelist = map[string]struct{}{
	"name":       {},
	"created_at": {},
	"status":     {},
	"":           {},
}

var equipmentFilterWhitelist = []string{"kitchen_id", "status", "type", "risk", "name"}

func (h *EquipmentHandler) Create(c *gin.Context) {
	var in equipmentCreateInput
	if err := c.ShouldBindJSON(&in); err != nil {
		respondValidationError(c, err)
		return
	}
	e, err := h.svc.Create(c.Request.Context(), application.CreateEquipmentInput{
		KitchenID:    in.KitchenID,
		TeamID:       in.TeamID,
		Name:         in.Name,
		Type:         in.Type,
		SerialNumber: in.SerialNumber,
		RiskLevel:    in.RiskLevel,
		Location:     in.Location,
		Manufacturer: in.Manufacturer,
		Notes:        in.Notes,
	}, actorFromContext(c.Request.Context()))
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.JSON(http.StatusCreated, e)
}

func (h *EquipmentHandler) Update(c *gin.Context) {
	id := domain.ID(c.Param("id"))
	var in equipmentUpdateInput
	if err := c.ShouldBindJSON(&in); err != nil {
		respondValidationError(c, err)
		return
	}
	e, err := h.svc.Update(c.Request.Context(), id, application.UpdateEquipmentInput{
		Name:         in.Name,
		Location:     in.Location,
		Manufacturer: in.Manufacturer,
		Notes:        in.Notes,
	}, actorFromContext(c.Request.Context()))
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.JSON(http.StatusOK, e)
}

func (h *EquipmentHandler) Get(c *gin.Context) {
	id := domain.ID(c.Param("id"))
	e, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.JSON(http.StatusOK, e)
}

func (h *EquipmentHandler) List(c *gin.Context) {
	c.Set("allowed_filters", equipmentFilterWhitelist)
	page, sort, filters := parsePageSort(c, equipmentSortWhitelist)
	items, total, err := h.svc.List(c.Request.Context(), page, sort, filters)
	if err != nil {
		respondDomainError(c, err)
		return
	}
	respondList(c, items, page, total)
}

func (h *EquipmentHandler) Delete(c *gin.Context) {
	id := domain.ID(c.Param("id"))
	if err := h.svc.Delete(c.Request.Context(), id, actorFromContext(c.Request.Context())); err != nil {
		respondDomainError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *EquipmentHandler) GetProfile(c *gin.Context) {
	id := domain.ID(c.Param("id"))
	p, err := h.profSvc.Get(c.Request.Context(), id)
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.JSON(http.StatusOK, p)
}

func (h *EquipmentHandler) UpsertProfile(c *gin.Context) {
	id := domain.ID(c.Param("id"))
	var in profileUpsertInput
	if err := c.ShouldBindJSON(&in); err != nil {
		respondValidationError(c, err)
		return
	}
	p, err := h.profSvc.Upsert(c.Request.Context(), application.UpsertProfileInput{
		EquipmentID:    id,
		Manufacturer:   in.Manufacturer,
		ModelNumber:    in.ModelNumber,
		PurchasePrice:  in.PurchasePrice,
		Currency:       in.Currency,
		WarrantyExpiry: in.WarrantyExpiry,
		Metadata:       in.Metadata,
	}, actorFromContext(c.Request.Context()))
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.JSON(http.StatusOK, p)
}

func (h *EquipmentHandler) ListSuspensions(c *gin.Context) {
	id := domain.ID(c.Param("id"))
	items, err := h.incSvc.ListSuspensions(c.Request.Context(), id)
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}
