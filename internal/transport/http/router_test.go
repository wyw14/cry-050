package httptransport

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/cry050/community-kitchen/internal/application"
	"github.com/cry050/community-kitchen/internal/config"
	"github.com/cry050/community-kitchen/internal/domain"
	"github.com/cry050/community-kitchen/internal/platform/logger"
	"github.com/gin-gonic/gin"
)

// localFiles shim removed; tests use the production storage in the deps.

var (
	errMime     = &testErr{"mime type not allowed"}
	errTooLarge = &testErr{"file too large"}
	errNotFound = &testErr{"not found"}
)

type testErr struct{ msg string }

func (e *testErr) Error() string { return e.msg }

func newTestRouter(t *testing.T) (*gin.Engine, *application.Services, *application.Deps) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	lg, _ := logger.New("error", "console", "stderr")
	deps := application.NewInMemoryDeps(lg)
	services := application.NewServices(deps)
	cfg := &config.Config{
		Server:   config.ServerConfig{AllowedOrigins: []string{"*"}},
		Storage:  config.StorageConfig{RootDir: t.TempDir(), MaxUploadBytes: 1024 * 1024, AllowedTypes: []string{"image/jpeg", "image/png", "image/webp", "application/pdf"}},
		Security: config.SecurityConfig{RequestIDHeader: "X-Request-Id"},
	}
	r := NewRouter(cfg, services, deps, lg)
	return r, services, deps
}

func TestRouter_KitchenLifecycle(t *testing.T) {
	r, _, _ := newTestRouter(t)

	body := map[string]string{"name": "厨房#1", "address": "上海", "manager_name": "李芳"}
	rec := doPost(r, "/api/v1/kitchens", body, "admin")
	if rec.Code != http.StatusCreated {
		t.Fatalf("create kitchen status %d body %s", rec.Code, rec.Body.String())
	}
	var k domain.Kitchen
	if err := json.Unmarshal(rec.Body.Bytes(), &k); err != nil {
		t.Fatal(err)
	}
	if k.Name != "厨房#1" {
		t.Fatalf("got %v want 厨房#1", k.Name)
	}

	// List
	rec = doGet(r, "/api/v1/kitchens?page=1&per_page=10")
	if rec.Code != http.StatusOK {
		t.Fatalf("list status %d body %s", rec.Code, rec.Body.String())
	}
	// Healthz
	rec = doGet(r, "/healthz")
	if rec.Code != http.StatusOK {
		t.Fatalf("healthz %d", rec.Code)
	}
	// readyz
	rec = doGet(r, "/readyz")
	if rec.Code != http.StatusOK {
		t.Fatalf("readyz %d", rec.Code)
	}
}

func TestRouter_PermissionBoundary(t *testing.T) {
	r, _, _ := newTestRouter(t)

	// volunteer role should not be allowed to create kitchens.
	body := map[string]string{"name": "厨房#2"}
	rec := doPost(r, "/api/v1/kitchens", body, "volunteer")
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d body %s", rec.Code, rec.Body.String())
	}
}

func TestRouter_HighRiskIncidentWorkflow(t *testing.T) {
	r, services, deps := newTestRouter(t)
	ctx := context.Background()

	// Seed data.
	admin := domain.Actor{ID: "admin", Name: "管理员", Role: "admin"}
	k, err := services.Kitchen.Create(ctx, application.CreateKitchenInput{Name: "k1"}, admin)
	if err != nil {
		t.Fatal(err)
	}
	eq, err := services.Equipment.Create(ctx, application.CreateEquipmentInput{
		KitchenID: k.ID,
		Name:      "烤箱",
		Type:      domain.EquipmentOven,
		RiskLevel: domain.RiskLevelHigh,
	}, admin)
	if err != nil {
		t.Fatal(err)
	}

	// Create incident via HTTP.
	body := map[string]interface{}{
		"equipment_id":    eq.ID,
		"category":        "gas",
		"risk_level":      "high",
		"title":           "燃气味",
		"description":     "上报",
		"occurred_at":     time.Now().UTC(),
		"idempotency_key": "http-idem-1",
	}
	rec := doPost(r, "/api/v1/incidents", body, "volunteer")
	if rec.Code != http.StatusCreated {
		t.Fatalf("create incident %d body %s", rec.Code, rec.Body.String())
	}
	var inc domain.Incident
	if err := json.Unmarshal(rec.Body.Bytes(), &inc); err != nil {
		t.Fatal(err)
	}
	if inc.Status != domain.IncidentStatusIsolated {
		t.Fatalf("got %v want isolated", inc.Status)
	}

	// Try to recover without evidence — should fail.
	rec = doPost(r, "/api/v1/incidents/"+string(inc.ID)+"/recover", nil, "volunteer")
	if rec.Code != http.StatusConflict {
		t.Fatalf("expected conflict, got %d body %s", rec.Code, rec.Body.String())
	}

	// Start repair (via HTTP).
	rec = doPost(r, "/api/v1/incidents/"+string(inc.ID)+"/start_repair", nil, "volunteer")
	if rec.Code != http.StatusOK {
		t.Fatalf("start_repair %d body %s", rec.Code, rec.Body.String())
	}
	rec = doPost(r, "/api/v1/incidents/"+string(inc.ID)+"/complete_repair", nil, "volunteer")
	if rec.Code != http.StatusOK {
		t.Fatalf("complete_repair %d body %s", rec.Code, rec.Body.String())
	}
	// Add evidence via service (would also work via HTTP).
	if _, err := services.Recovery.AddEvidence(ctx, application.AddEvidenceInput{
		IncidentID: inc.ID,
		Notes:      "复检通过",
	}, admin); err != nil {
		t.Fatal(err)
	}
	rec = doPost(r, "/api/v1/incidents/"+string(inc.ID)+"/recover", nil, "volunteer")
	if rec.Code != http.StatusOK {
		t.Fatalf("recover %d body %s", rec.Code, rec.Body.String())
	}
	// Verify inbox has the recovery notification.
	rec = doGet(r, "/api/v1/recovery/inbox")
	if rec.Code != http.StatusOK {
		t.Fatalf("inbox %d body %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "设备已恢复使用") {
		t.Fatalf("inbox does not contain recovery notification: %s", rec.Body.String())
	}
	_ = deps
}

func TestRouter_ValidationError(t *testing.T) {
	r, _, _ := newTestRouter(t)
	// Send a name that's too long to trigger max validation.
	body := map[string]string{"name": strings.Repeat("x", 200)}
	rec := doPost(r, "/api/v1/kitchens", body, "admin")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d body %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "validation_failed") {
		t.Fatalf("expected validation_failed code: %s", rec.Body.String())
	}
}

func TestRouter_Pagination(t *testing.T) {
	r, services, _ := newTestRouter(t)
	ctx := context.Background()
	admin := domain.Actor{ID: "admin", Name: "管理员", Role: "admin"}
	for i := 0; i < 25; i++ {
		_, _ = services.Kitchen.Create(ctx, application.CreateKitchenInput{Name: "k" + string(rune('a'+i%26)) + string(rune('0'+i/26))}, admin)
	}
	rec := doGet(r, "/api/v1/kitchens?page=2&per_page=10")
	if rec.Code != http.StatusOK {
		t.Fatalf("list %d body %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Data       []map[string]interface{} `json:"data"`
		Pagination struct {
			Page       int   `json:"page"`
			PerPage    int   `json:"per_page"`
			Total      int64 `json:"total"`
			TotalPages int   `json:"total_pages"`
		} `json:"pagination"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Pagination.Total != 25 {
		t.Fatalf("expected total 25, got %d", resp.Pagination.Total)
	}
	if resp.Pagination.Page != 2 {
		t.Fatalf("expected page 2, got %d", resp.Pagination.Page)
	}
	if len(resp.Data) != 10 {
		t.Fatalf("expected 10 items on page 2, got %d", len(resp.Data))
	}
}

func doGet(r *gin.Engine, path string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func doPost(r *gin.Engine, path string, body interface{}, role string) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			panic(err)
		}
	}
	req := httptest.NewRequest(http.MethodPost, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Actor-Id", "u1")
	req.Header.Set("X-Actor-Name", "测试")
	req.Header.Set("X-Actor-Role", role)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}
