package httptransport

import (
	"encoding/csv"

	"github.com/cry050/community-kitchen/internal/application"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type ProfileHandler struct {
	svc *application.ProfileService
	val *validator.Validate
}

var auditSortWhitelist = map[string]struct{}{
	"occurred_at": {},
	"action":      {},
	"":            {},
}

var auditFilterWhitelist = []string{"actor_id", "action", "resource", "resource_id"}

func (h *ProfileHandler) ListAudit(c *gin.Context) {
	c.Set("allowed_filters", auditFilterWhitelist)
	page, sort, filters := parsePageSort(c, auditSortWhitelist)
	items, total, err := h.svc.AuditList(c.Request.Context(), page, sort, filters)
	if err != nil {
		respondDomainError(c, err)
		return
	}
	respondList(c, items, page, total)
}

func (h *ProfileHandler) ExportAudit(c *gin.Context) {
	c.Set("allowed_filters", auditFilterWhitelist)
	_, _, filters := parsePageSort(c, auditSortWhitelist)
	rows, err := h.svc.ExportAudit(c.Request.Context(), filters)
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.Header("Content-Disposition", `attachment; filename="audit_export.csv"`)
	c.Header("Content-Type", "text/csv; charset=utf-8")
	w := csv.NewWriter(c.Writer)
	if err := w.Write([]string{"occurred_at", "actor_id", "actor_name", "actor_role", "action", "resource", "resource_id", "kitchen_id", "before", "after", "request_id"}); err != nil {
		respondDomainError(c, err)
		return
	}
	for _, r := range rows {
		rec := []string{
			r.OccurredAt.Format("2006-01-02T15:04:05Z07:00"),
			r.ActorID,
			r.ActorName,
			r.ActorRole,
			r.Action,
			r.Resource,
			r.ResourceID,
			r.KitchenID,
			r.Before,
			r.After,
			r.RequestID,
		}
		if err := w.Write(rec); err != nil {
			respondDomainError(c, err)
			return
		}
	}
	w.Flush()
}

func (h *ProfileHandler) ListProfiles(c *gin.Context) {
	page, _, _ := parsePageSort(c, map[string]struct{}{"": {}})
	items, total, err := h.svc.List(c.Request.Context(), page)
	if err != nil {
		respondDomainError(c, err)
		return
	}
	respondList(c, items, page, total)
}
