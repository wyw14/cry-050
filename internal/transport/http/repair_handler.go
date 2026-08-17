package httptransport

import (
	"net/http"
	"time"

	"github.com/cry050/community-kitchen/internal/application"
	"github.com/cry050/community-kitchen/internal/domain"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type RepairHandler struct {
	svc *application.RepairService
	val *validator.Validate
}

type repairStartInput struct {
	IncidentID domain.ID `json:"incident_id" binding:"required"`
}

type repairStepInput struct {
	Description string        `json:"description" binding:"required,max=500"`
	Duration    time.Duration `json:"duration"`
}

type repairPartInput struct {
	PartName  string  `json:"part_name" binding:"required,max=100"`
	Quantity  int     `json:"quantity" binding:"required,min=1"`
	UnitPrice float64 `json:"unit_price"`
	Currency  string  `json:"currency" binding:"max=10"`
}

type repairExternalInput struct {
	Provider      string `json:"provider" binding:"required,max=100"`
	ReferenceCode string `json:"reference_code" binding:"max=100"`
	Note          string `json:"note" binding:"max=500"`
}

var repairSortWhitelist = map[string]struct{}{
	"started_at": {},
	"status":     {},
	"":           {},
}

var repairFilterWhitelist = []string{"incident_id", "equipment_id", "status"}

func (h *RepairHandler) Start(c *gin.Context) {
	var in repairStartInput
	if err := c.ShouldBindJSON(&in); err != nil {
		respondValidationError(c, err)
		return
	}
	rp, err := h.svc.Start(c.Request.Context(), in.IncidentID, actorFromContext(c.Request.Context()))
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.JSON(http.StatusCreated, rp)
}

func (h *RepairHandler) Get(c *gin.Context) {
	id := domain.ID(c.Param("id"))
	rp, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.JSON(http.StatusOK, rp)
}

func (h *RepairHandler) List(c *gin.Context) {
	c.Set("allowed_filters", repairFilterWhitelist)
	page, sort, filters := parsePageSort(c, repairSortWhitelist)
	items, total, err := h.svc.List(c.Request.Context(), page, sort, filters)
	if err != nil {
		respondDomainError(c, err)
		return
	}
	respondList(c, items, page, total)
}

func (h *RepairHandler) AddStep(c *gin.Context) {
	id := domain.ID(c.Param("id"))
	var in repairStepInput
	if err := c.ShouldBindJSON(&in); err != nil {
		respondValidationError(c, err)
		return
	}
	rp, err := h.svc.AddStep(c.Request.Context(), application.AddStepInput{
		RepairID:    id,
		Operator:    actorFromContext(c.Request.Context()),
		Description: in.Description,
		Duration:    in.Duration,
	})
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.JSON(http.StatusOK, rp)
}

func (h *RepairHandler) AddPart(c *gin.Context) {
	id := domain.ID(c.Param("id"))
	var in repairPartInput
	if err := c.ShouldBindJSON(&in); err != nil {
		respondValidationError(c, err)
		return
	}
	rp, err := h.svc.AddPart(c.Request.Context(), application.AddPartInput{
		RepairID:  id,
		PartName:  in.PartName,
		Quantity:  in.Quantity,
		UnitPrice: in.UnitPrice,
		Currency:  in.Currency,
		Actor:     actorFromContext(c.Request.Context()),
	})
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.JSON(http.StatusOK, rp)
}

func (h *RepairHandler) AddExternal(c *gin.Context) {
	id := domain.ID(c.Param("id"))
	var in repairExternalInput
	if err := c.ShouldBindJSON(&in); err != nil {
		respondValidationError(c, err)
		return
	}
	rp, err := h.svc.AddExternal(c.Request.Context(), application.AddExternalInput{
		RepairID:      id,
		Provider:      in.Provider,
		ReferenceCode: in.ReferenceCode,
		Note:          in.Note,
		Actor:         actorFromContext(c.Request.Context()),
	})
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.JSON(http.StatusOK, rp)
}

func (h *RepairHandler) Complete(c *gin.Context) {
	id := domain.ID(c.Param("id"))
	rp, err := h.svc.Complete(c.Request.Context(), id, actorFromContext(c.Request.Context()))
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.JSON(http.StatusOK, rp)
}

func (h *RepairHandler) Cancel(c *gin.Context) {
	id := domain.ID(c.Param("id"))
	rp, err := h.svc.Cancel(c.Request.Context(), id, actorFromContext(c.Request.Context()))
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.JSON(http.StatusOK, rp)
}
