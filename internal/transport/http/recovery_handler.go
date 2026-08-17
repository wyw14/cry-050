package httptransport

import (
	"net/http"

	"github.com/cry050/community-kitchen/internal/application"
	"github.com/cry050/community-kitchen/internal/domain"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type RecoveryHandler struct {
	svc *application.RecoveryService
	val *validator.Validate
}

type evidenceInput struct {
	IncidentID domain.ID `json:"incident_id" binding:"required"`
	Notes      string    `json:"notes" binding:"max=2000"`
	PhotoPath  string    `json:"photo_path" binding:"max=500"`
}

func (h *RecoveryHandler) AddEvidence(c *gin.Context) {
	var in evidenceInput
	if err := c.ShouldBindJSON(&in); err != nil {
		respondValidationError(c, err)
		return
	}
	ev, err := h.svc.AddEvidence(c.Request.Context(), application.AddEvidenceInput{
		IncidentID: in.IncidentID,
		Notes:      in.Notes,
		PhotoPath:  in.PhotoPath,
	}, actorFromContext(c.Request.Context()))
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.JSON(http.StatusCreated, ev)
}

func (h *RecoveryHandler) ListEvidence(c *gin.Context) {
	id := domain.ID(c.Param("id"))
	items, err := h.svc.ListEvidence(c.Request.Context(), id)
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *RecoveryHandler) ListInbox(c *gin.Context) {
	items := h.svc.ListInbox(c.Request.Context())
	c.JSON(http.StatusOK, gin.H{"data": items})
}
