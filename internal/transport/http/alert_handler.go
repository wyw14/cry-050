package httptransport

import (
	"net/http"

	"github.com/cry050/community-kitchen/internal/application"
	"github.com/cry050/community-kitchen/internal/domain"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type AlertHandler struct {
	svc *application.AlertService
	val *validator.Validate
}

var alertSortWhitelist = map[string]struct{}{
	"created_at": {},
	"severity":   {},
	"":           {},
}

var alertFilterWhitelist = []string{"assigned_to", "status", "type", "severity"}

func (h *AlertHandler) List(c *gin.Context) {
	c.Set("allowed_filters", alertFilterWhitelist)
	page, sort, filters := parsePageSort(c, alertSortWhitelist)
	items, total, err := h.svc.List(c.Request.Context(), page, sort, filters)
	if err != nil {
		respondDomainError(c, err)
		return
	}
	respondList(c, items, page, total)
}

func (h *AlertHandler) ListOpen(c *gin.Context) {
	items, err := h.svc.ListOpen(c.Request.Context())
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *AlertHandler) ListMine(c *gin.Context) {
	actor := actorFromContext(c.Request.Context())
	items, err := h.svc.ListByAssignee(c.Request.Context(), actor.ID)
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *AlertHandler) Acknowledge(c *gin.Context) {
	id := domain.ID(c.Param("id"))
	a, err := h.svc.Acknowledge(c.Request.Context(), id, actorFromContext(c.Request.Context()))
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.JSON(http.StatusOK, a)
}

func (h *AlertHandler) Resolve(c *gin.Context) {
	id := domain.ID(c.Param("id"))
	a, err := h.svc.Resolve(c.Request.Context(), id, actorFromContext(c.Request.Context()))
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.JSON(http.StatusOK, a)
}
