package httptransport

import (
	"net/http"
	"time"

	"github.com/cry050/community-kitchen/internal/application"
	"github.com/cry050/community-kitchen/internal/domain"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type InspectionHandler struct {
	svc *application.InspectionService
	val *validator.Validate
}

type templateCreateInput struct {
	Name       string                `json:"name" binding:"required,max=100"`
	Items      []checklistItemInput  `json:"items" binding:"required,min=1,dive"`
	Thresholds []thresholdValueInput `json:"thresholds"`
}

type checklistItemInput struct {
	Name     string `json:"name" binding:"required,max=100"`
	Required bool   `json:"required"`
}

type thresholdValueInput struct {
	Name string  `json:"name" binding:"required,max=50"`
	Min  float64 `json:"min"`
	Max  float64 `json:"max"`
	Unit string  `json:"unit" binding:"max=20"`
}

type taskCreateInput struct {
	EquipmentID domain.ID `json:"equipment_id" binding:"required"`
	TeamID      domain.ID `json:"team_id"`
	TemplateID  domain.ID `json:"template_id" binding:"required"`
	ScheduledAt time.Time `json:"scheduled_at" binding:"required"`
	DueAt       time.Time `json:"due_at" binding:"required"`
	AssigneeID  string    `json:"assignee_id" binding:"max=100"`
}

type taskResultInput struct {
	Values     map[string]float64    `json:"values"`
	Booleans   map[string]bool       `json:"booleans"`
	Notes      string                `json:"notes" binding:"max=2000"`
	Thresholds []thresholdValueInput `json:"thresholds"`
}

type planCreateInput struct {
	EquipmentID domain.ID `json:"equipment_id" binding:"required"`
	Name        string    `json:"name" binding:"required,max=100"`
	IntervalSec int       `json:"interval_sec" binding:"required,min=1"`
	NextRunAt   time.Time `json:"next_run_at" binding:"required"`
}

var taskSortWhitelist = map[string]struct{}{
	"scheduled_at": {},
	"status":       {},
	"":             {},
}

var taskFilterWhitelist = []string{"kitchen_id", "equipment_id", "status"}

func (h *InspectionHandler) CreateTemplate(c *gin.Context) {
	var in templateCreateInput
	if err := c.ShouldBindJSON(&in); err != nil {
		respondValidationError(c, err)
		return
	}
	items := make([]domain.ChecklistItem, 0, len(in.Items))
	for _, i := range in.Items {
		items = append(items, domain.ChecklistItem{Name: i.Name, Required: i.Required})
	}
	ths := make([]domain.ThresholdValue, 0, len(in.Thresholds))
	for _, t := range in.Thresholds {
		ths = append(ths, domain.ThresholdValue{Name: t.Name, Min: t.Min, Max: t.Max, Unit: t.Unit})
	}
	t, err := h.svc.CreateTemplate(c.Request.Context(), application.CreateTemplateInput{
		Name:       in.Name,
		Items:      items,
		Thresholds: ths,
	}, actorFromContext(c.Request.Context()))
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.JSON(http.StatusCreated, t)
}

func (h *InspectionHandler) GetTemplate(c *gin.Context) {
	id := domain.ID(c.Param("id"))
	t, err := h.svc.GetTemplate(c.Request.Context(), id)
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.JSON(http.StatusOK, t)
}

func (h *InspectionHandler) ListTemplates(c *gin.Context) {
	page, _, _ := parsePageSort(c, map[string]struct{}{"": {}})
	items, total, err := h.svc.ListTemplates(c.Request.Context(), page)
	if err != nil {
		respondDomainError(c, err)
		return
	}
	respondList(c, items, page, total)
}

func (h *InspectionHandler) CreateTask(c *gin.Context) {
	var in taskCreateInput
	if err := c.ShouldBindJSON(&in); err != nil {
		respondValidationError(c, err)
		return
	}
	t, err := h.svc.CreateTask(c.Request.Context(), application.CreateTaskInput{
		EquipmentID: in.EquipmentID,
		TeamID:      in.TeamID,
		TemplateID:  in.TemplateID,
		ScheduledAt: in.ScheduledAt,
		DueAt:       in.DueAt,
		AssigneeID:  in.AssigneeID,
	}, actorFromContext(c.Request.Context()))
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.JSON(http.StatusCreated, t)
}

func (h *InspectionHandler) GetTask(c *gin.Context) {
	id := domain.ID(c.Param("id"))
	// Inspection service does not expose GetTask separately; we list and filter.
	page := domain.Page{Limit: 10000}
	tasks, _, err := h.svc.ListTasks(c.Request.Context(), page, domain.Sort{}, domain.Filter{})
	if err != nil {
		respondDomainError(c, err)
		return
	}
	for _, t := range tasks {
		if t.ID == id {
			c.JSON(http.StatusOK, t)
			return
		}
	}
	respondDomainError(c, domain.ErrNotFound)
}

func (h *InspectionHandler) ListTasks(c *gin.Context) {
	c.Set("allowed_filters", taskFilterWhitelist)
	page, sort, filters := parsePageSort(c, taskSortWhitelist)
	items, total, err := h.svc.ListTasks(c.Request.Context(), page, sort, filters)
	if err != nil {
		respondDomainError(c, err)
		return
	}
	respondList(c, items, page, total)
}

func (h *InspectionHandler) StartTask(c *gin.Context) {
	id := domain.ID(c.Param("id"))
	t, err := h.svc.StartTask(c.Request.Context(), id, actorFromContext(c.Request.Context()))
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.JSON(http.StatusOK, t)
}

func (h *InspectionHandler) SubmitResult(c *gin.Context) {
	id := domain.ID(c.Param("id"))
	var in taskResultInput
	if err := c.ShouldBindJSON(&in); err != nil {
		respondValidationError(c, err)
		return
	}
	ths := make([]domain.ThresholdValue, 0, len(in.Thresholds))
	for _, t := range in.Thresholds {
		ths = append(ths, domain.ThresholdValue{Name: t.Name, Min: t.Min, Max: t.Max, Unit: t.Unit})
	}
	res, err := h.svc.SubmitResult(c.Request.Context(), application.SubmitResultInput{
		TaskID:     id,
		Values:     in.Values,
		Booleans:   in.Booleans,
		Notes:      in.Notes,
		Thresholds: ths,
	}, actorFromContext(c.Request.Context()))
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.JSON(http.StatusCreated, res)
}

func (h *InspectionHandler) CreatePlan(c *gin.Context) {
	var in planCreateInput
	if err := c.ShouldBindJSON(&in); err != nil {
		respondValidationError(c, err)
		return
	}
	p, err := h.svc.CreatePlan(c.Request.Context(), in.EquipmentID, in.Name, time.Duration(in.IntervalSec)*time.Second, in.NextRunAt, actorFromContext(c.Request.Context()))
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.JSON(http.StatusCreated, p)
}

func (h *InspectionHandler) ListPlans(c *gin.Context) {
	page, _, _ := parsePageSort(c, map[string]struct{}{"": {}})
	items, total, err := h.svc.ListPlans(c.Request.Context(), page)
	if err != nil {
		respondDomainError(c, err)
		return
	}
	respondList(c, items, page, total)
}
