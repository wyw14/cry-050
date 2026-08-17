package httptransport

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/cry050/community-kitchen/internal/domain"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

// ErrorBody is the unified error response shape. The error code is stable so
// clients can switch on it.
type ErrorBody struct {
	Code        string                 `json:"code"`
	Message     string                 `json:"message"`
	FieldErrors []FieldError           `json:"field_errors,omitempty"`
	RequestID   string                 `json:"request_id,omitempty"`
	Details     map[string]interface{} `json:"details,omitempty"`
}

type FieldError struct {
	Field   string `json:"field"`
	Tag     string `json:"tag"`
	Message string `json:"message"`
}

// Pagination is the standard pagination envelope returned by list endpoints.
type Pagination struct {
	Page       int   `json:"page"`
	PerPage    int   `json:"per_page"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

type ListResponse struct {
	Data       interface{} `json:"data"`
	Pagination Pagination  `json:"pagination"`
}

// respondError writes a structured error response.
func respondError(c *gin.Context, status int, body ErrorBody) {
	if body.RequestID == "" {
		body.RequestID = c.GetString("request_id")
	}
	c.AbortWithStatusJSON(status, gin.H{"error": body})
}

// respondDomainError maps a domain error to a status code and a stable code.
func respondDomainError(c *gin.Context, err error) {
	if err == nil {
		c.Status(http.StatusNoContent)
		return
	}
	switch {
	case errors.Is(err, domain.ErrNotFound):
		respondError(c, http.StatusNotFound, ErrorBody{Code: "not_found", Message: err.Error()})
	case errors.Is(err, domain.ErrConflict), errors.Is(err, domain.ErrDuplicate):
		respondError(c, http.StatusConflict, ErrorBody{Code: "conflict", Message: err.Error()})
	case errors.Is(err, domain.ErrInvalidArgument):
		respondError(c, http.StatusBadRequest, ErrorBody{Code: "invalid_argument", Message: err.Error()})
	case errors.Is(err, domain.ErrPermissionDenied):
		respondError(c, http.StatusForbidden, ErrorBody{Code: "forbidden", Message: err.Error()})
	case errors.Is(err, domain.ErrStateTransition):
		respondError(c, http.StatusConflict, ErrorBody{Code: "invalid_state_transition", Message: err.Error()})
	case errors.Is(err, domain.ErrInvariantViolated):
		respondError(c, http.StatusUnprocessableEntity, ErrorBody{Code: "invariant_violated", Message: err.Error()})
	case errors.Is(err, domain.ErrTimeout):
		respondError(c, http.StatusGatewayTimeout, ErrorBody{Code: "timeout", Message: err.Error()})
	default:
		respondError(c, http.StatusInternalServerError, ErrorBody{Code: "internal_error", Message: err.Error()})
	}
}

// respondValidationError converts a validator error into a structured 400.
func respondValidationError(c *gin.Context, err error) {
	body := ErrorBody{
		Code:    "validation_failed",
		Message: "请求参数校验失败",
	}
	var ve validator.ValidationErrors
	if errors.As(err, &ve) {
		for _, fe := range ve {
			body.FieldErrors = append(body.FieldErrors, FieldError{
				Field:   fe.Namespace(),
				Tag:     fe.Tag(),
				Message: translateTag(fe),
			})
		}
	}
	respondError(c, http.StatusBadRequest, body)
}

func translateTag(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return fe.Field() + " 是必填字段"
	case "min":
		return fe.Field() + " 不满足最小长度"
	case "max":
		return fe.Field() + " 超过最大长度"
	case "oneof":
		return fe.Field() + " 取值不合法"
	default:
		return fe.Field() + " 校验失败"
	}
}

// parsePageSort extracts pagination and sort from query parameters.
func parsePageSort(c *gin.Context, allowedSort map[string]struct{}) (domain.Page, domain.Sort, domain.Filter) {
	page := domain.Page{Limit: 20, Offset: 0}
	// Process limit/per_page first so page (1-based) uses the right limit.
	if v := c.Query("per_page"); v != "" {
		n := atoi(v)
		if n > 0 && n <= 200 {
			page.Limit = n
		}
	}
	if v := c.Query("limit"); v != "" {
		n := atoi(v)
		if n > 0 && n <= 200 {
			page.Limit = n
		}
	}
	if v := c.Query("page"); v != "" {
		p := atoi(v)
		if p > 0 {
			page.Offset = (p - 1) * page.Limit
		}
	}
	if v := c.Query("offset"); v != "" {
		n := atoi(v)
		if n >= 0 {
			page.Offset = n
		}
	}
	sort := domain.Sort{Field: "created_at", Direction: "asc"}
	if v := c.Query("sort"); v != "" {
		parts := strings.SplitN(v, ":", 2)
		if len(parts) > 0 {
			if _, ok := allowedSort[parts[0]]; ok {
				sort.Field = parts[0]
			}
		}
		if len(parts) > 1 && parts[1] == "desc" {
			sort.Direction = "desc"
		}
	}
	filters := domain.Filter{}
	allowedFilters := c.GetStringSlice("allowed_filters")
	for _, k := range allowedFilters {
		if v := c.Query(k); v != "" {
			filters[k] = v
		}
	}
	// Also pull any filter[k]=value form
	for k, vs := range c.Request.URL.Query() {
		if strings.HasPrefix(k, "filter.") && len(vs) > 0 {
			key := strings.TrimPrefix(k, "filter.")
			if _, ok := allowedSort[key]; ok {
				filters[key] = vs[0]
				continue
			}
			for _, af := range allowedFilters {
				if af == key {
					filters[key] = vs[0]
					break
				}
			}
		}
	}
	return page, sort, filters
}

func atoi(s string) int {
	n := 0
	neg := false
	if strings.HasPrefix(s, "-") {
		neg = true
		s = s[1:]
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0
		}
		n = n*10 + int(r-'0')
		if n > 1_000_000_000 {
			return 0
		}
	}
	if neg {
		return -n
	}
	return n
}

// respondList writes a paginated list response.
func respondList(c *gin.Context, data interface{}, page domain.Page, total int64) {
	totalPages := 0
	if page.Limit > 0 {
		totalPages = int((total + int64(page.Limit) - 1) / int64(page.Limit))
	}
	currentPage := 1
	if page.Limit > 0 {
		currentPage = page.Offset/page.Limit + 1
	}
	c.JSON(http.StatusOK, ListResponse{
		Data: data,
		Pagination: Pagination{
			Page:       currentPage,
			PerPage:    page.Limit,
			Total:      total,
			TotalPages: totalPages,
		},
	})
}

// actorFromContext returns the Actor injected by middleware.
func actorFromContext(ctx context.Context) domain.Actor {
	a, _ := domain.ActorFromContext(ctx)
	if a.ID == "" {
		return domain.Actor{ID: "anonymous", Name: "匿名", Role: "volunteer"}
	}
	return a
}
