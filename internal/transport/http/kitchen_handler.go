package httptransport

import (
	"net/http"

	"github.com/cry050/community-kitchen/internal/application"
	"github.com/cry050/community-kitchen/internal/domain"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type KitchenHandler struct {
	svc *application.KitchenService
	val *validator.Validate
}

type kitchenCreateInput struct {
	Name        string `json:"name" binding:"required,max=100"`
	Address     string `json:"address" binding:"max=500"`
	ManagerName string `json:"manager_name" binding:"max=100"`
}

type teamCreateInput struct {
	Name       string `json:"name" binding:"required,max=100"`
	LeaderName string `json:"leader_name" binding:"max=100"`
	Phone      string `json:"phone" binding:"max=50"`
}

var kitchenSortWhitelist = map[string]struct{}{
	"name":       {},
	"created_at": {},
	"":           {},
}

var kitchenFilterWhitelist = []string{"name", "manager"}

func (h *KitchenHandler) Create(c *gin.Context) {
	var in kitchenCreateInput
	if err := c.ShouldBindJSON(&in); err != nil {
		respondValidationError(c, err)
		return
	}
	k, err := h.svc.Create(c.Request.Context(), application.CreateKitchenInput{
		Name:        in.Name,
		Address:     in.Address,
		ManagerName: in.ManagerName,
	}, actorFromContext(c.Request.Context()))
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.JSON(http.StatusCreated, k)
}

func (h *KitchenHandler) Update(c *gin.Context) {
	id := domain.ID(c.Param("id"))
	var in kitchenCreateInput
	if err := c.ShouldBindJSON(&in); err != nil {
		respondValidationError(c, err)
		return
	}
	k, err := h.svc.Update(c.Request.Context(), id, application.CreateKitchenInput{
		Name:        in.Name,
		Address:     in.Address,
		ManagerName: in.ManagerName,
	}, actorFromContext(c.Request.Context()))
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.JSON(http.StatusOK, k)
}

func (h *KitchenHandler) Get(c *gin.Context) {
	id := domain.ID(c.Param("id"))
	k, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.JSON(http.StatusOK, k)
}

func (h *KitchenHandler) List(c *gin.Context) {
	c.Set("allowed_filters", kitchenFilterWhitelist)
	page, sort, filters := parsePageSort(c, kitchenSortWhitelist)
	items, total, err := h.svc.List(c.Request.Context(), page, sort, filters)
	if err != nil {
		respondDomainError(c, err)
		return
	}
	respondList(c, items, page, total)
}

func (h *KitchenHandler) Delete(c *gin.Context) {
	id := domain.ID(c.Param("id"))
	if err := h.svc.Delete(c.Request.Context(), id, actorFromContext(c.Request.Context())); err != nil {
		respondDomainError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *KitchenHandler) ListTeams(c *gin.Context) {
	id := domain.ID(c.Param("id"))
	teams, err := h.svc.ListTeams(c.Request.Context(), id)
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": teams})
}

func (h *KitchenHandler) CreateTeam(c *gin.Context) {
	id := domain.ID(c.Param("id"))
	var in teamCreateInput
	if err := c.ShouldBindJSON(&in); err != nil {
		respondValidationError(c, err)
		return
	}
	t, err := h.svc.CreateTeam(c.Request.Context(), application.CreateTeamInput{
		KitchenID:  id,
		Name:       in.Name,
		LeaderName: in.LeaderName,
		Phone:      in.Phone,
	}, actorFromContext(c.Request.Context()))
	if err != nil {
		respondDomainError(c, err)
		return
	}
	c.JSON(http.StatusCreated, t)
}
