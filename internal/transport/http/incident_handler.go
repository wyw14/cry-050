package httptransport

import (
	"net/http"
	"time"

	"github.com/cry050/community-kitchen/internal/application"
	"github.com/cry050/community-kitchen/internal/domain"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type IncidentHandler struct {
	svc *application.IncidentService
	rec *application.RecoveryService
	val *validator.Validate
}

type incidentCreateInput struct {
	EquipmentID    domain.ID               `json:"equipment_id" binding:"required"`
	Category       domain.IncidentCategory `json:"category" binding:"required,incidentcategory"`
	RiskLevel      domain.RiskLevel        `json:"risk_level" binding:"risklevel"`
	Title          string                  `json:"title" binding:"required,max=200"`
	Description    string                  `json:"description" binding:"max=2000"`
	OccurredAt     time.Time               `json:"occurred_at"`
	IdempotencyKey string                  `json:"idempotency_key" binding:"required,idemkey"`
	PhotoFilenames []string                `json:"photo_filenames"`
	PhotoMimeTypes []string                `json:"photo_mime_types"`
	PhotoPaths     []string                `json:"photo_paths"`
}

var incidentSortWhitelist = map[string]struct{}{
	"title":       {},
	"reported_at": {},
	"status":      {},
	"":            {},
}

var incidentFilterWhitelist = []string{"kitchen_id", "equipment_id", "status", "category", "risk", "title"}

func (h *IncidentHandler) Create(c *gin.Context) {
	var in incidentCreateInput
	if err := c.ShouldBindJSON(&in); err != nil {
		respondValidationError(c, err)
		return
	}
	inc, err := h.svc.Create(c.Request.Context(), application.CreateIncidentInput{
		EquipmentID:    in.EquipmentID,
		Category:       in.Category,
		RiskLevel:      in.RiskLevel,
		Title:          in.Title,
		Description:    in.Description,
		OccurredAt:     in.OccurredAt,
		IdempotencyKey: in.IdempotencyKey,
		PhotoFilenames: in.PhotoFilenames,
		PhotoMimeTypes: in.PhotoMimeTypes,
		PhotoPaths:     in.PhotoPaths,
	}, actorFromContext(c.Request.Context()))
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.JSON(http.StatusCreated, inc)
}

func (h *IncidentHandler) Get(c *gin.Context) {
	id := domain.ID(c.Param("id"))
	inc, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.JSON(http.StatusOK, inc)
}

func (h *IncidentHandler) List(c *gin.Context) {
	c.Set("allowed_filters", incidentFilterWhitelist)
	page, sort, filters := parsePageSort(c, incidentSortWhitelist)
	items, total, err := h.svc.List(c.Request.Context(), page, sort, filters)
	if err != nil {
		respondDomainError(c, err)
		return
	}
	respondList(c, items, page, total)
}

func (h *IncidentHandler) Confirm(c *gin.Context) {
	id := domain.ID(c.Param("id"))
	inc, err := h.svc.Confirm(c.Request.Context(), id, actorFromContext(c.Request.Context()))
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.JSON(http.StatusOK, inc)
}

func (h *IncidentHandler) ForceIsolate(c *gin.Context) {
	id := domain.ID(c.Param("id"))
	inc, err := h.svc.ForceIsolate(c.Request.Context(), id, actorFromContext(c.Request.Context()))
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.JSON(http.StatusOK, inc)
}

func (h *IncidentHandler) StartRepair(c *gin.Context) {
	id := domain.ID(c.Param("id"))
	inc, err := h.svc.StartRepair(c.Request.Context(), id, actorFromContext(c.Request.Context()))
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.JSON(http.StatusOK, inc)
}

func (h *IncidentHandler) CompleteRepair(c *gin.Context) {
	id := domain.ID(c.Param("id"))
	inc, err := h.svc.CompleteRepair(c.Request.Context(), id, actorFromContext(c.Request.Context()))
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.JSON(http.StatusOK, inc)
}

func (h *IncidentHandler) Recover(c *gin.Context) {
	id := domain.ID(c.Param("id"))
	inc, err := h.svc.Recover(c.Request.Context(), id, actorFromContext(c.Request.Context()))
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.JSON(http.StatusOK, inc)
}

func (h *IncidentHandler) Scrap(c *gin.Context) {
	id := domain.ID(c.Param("id"))
	inc, err := h.svc.Scrap(c.Request.Context(), id, actorFromContext(c.Request.Context()))
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.JSON(http.StatusOK, inc)
}

func (h *IncidentHandler) Timeline(c *gin.Context) {
	id := domain.ID(c.Param("id"))
	items, err := h.svc.Timeline(c.Request.Context(), id)
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

type alternativeInput struct {
	OriginalID   domain.ID `json:"original_id" binding:"required"`
	SubstituteID domain.ID `json:"substitute_id" binding:"required"`
	Notes        string    `json:"notes"`
}

func (h *IncidentHandler) ListAlternatives(c *gin.Context) {
	id := domain.ID(c.Param("id"))
	items, err := h.rec.ListAlternatives(c.Request.Context(), id)
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *IncidentHandler) AddAlternative(c *gin.Context) {
	id := domain.ID(c.Param("id"))
	var in alternativeInput
	if err := c.ShouldBindJSON(&in); err != nil {
		respondValidationError(c, err)
		return
	}
	a, err := h.rec.AddAlternative(c.Request.Context(), application.AddAlternativeInput{
		IncidentID:   id,
		OriginalID:   in.OriginalID,
		SubstituteID: in.SubstituteID,
		Notes:        in.Notes,
	}, actorFromContext(c.Request.Context()))
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.JSON(http.StatusCreated, a)
}

type impactInput struct {
	ActivityName string `json:"activity_name" binding:"required,max=100"`
	ImpactType   string `json:"impact_type" binding:"required,oneof=suspended delayed cancelled replaced"`
	Description  string `json:"description"`
}

func (h *IncidentHandler) ListImpacts(c *gin.Context) {
	id := domain.ID(c.Param("id"))
	items, err := h.rec.ListImpacts(c.Request.Context(), id)
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *IncidentHandler) AddImpact(c *gin.Context) {
	id := domain.ID(c.Param("id"))
	var in impactInput
	if err := c.ShouldBindJSON(&in); err != nil {
		respondValidationError(c, err)
		return
	}
	a, err := h.rec.AddImpact(c.Request.Context(), application.AddImpactInput{
		IncidentID:   id,
		ActivityName: in.ActivityName,
		ImpactType:   in.ImpactType,
		Description:  in.Description,
	}, actorFromContext(c.Request.Context()))
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.JSON(http.StatusCreated, a)
}

func (h *IncidentHandler) ListNotifications(c *gin.Context) {
	id := domain.ID(c.Param("id"))
	items, err := h.rec.ListNotifications(c.Request.Context(), id)
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}
