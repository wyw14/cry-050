package httptransport

import (
	"net/http"
	"sync/atomic"
	"time"

	"github.com/cry050/community-kitchen/internal/application"
	"github.com/cry050/community-kitchen/internal/config"
	"github.com/cry050/community-kitchen/internal/middleware"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"
)

// ginBindingValidator returns the *validator.Validate that gin's binding
// package will use. If binding.Validator is our wrapper, return its engine.
// Otherwise, build a new one (with the binding tag) and install it.
func ginBindingValidator() *validator.Validate {
	if bv, ok := binding.Validator.(*bindingValidator); ok {
		return bv.v
	}
	v := validator.New(validator.WithRequiredStructEnabled())
	v.SetTagName("binding")
	binding.Validator = newBindingValidator(v)
	return v
}

// NewRouter wires all routes and middleware for the HTTP API.
func NewRouter(cfg *config.Config, services *application.Services, deps *application.Deps, log *zap.Logger) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	// Use the existing gin binding validator if it's the default; otherwise
	// build a fresh one. Either way we register our custom validators on it.
	val := ginBindingValidator()
	registerCustomValidators(val)

	// middleware stack
	r.Use(middleware.RequestID(cfg.Security.RequestIDHeader))
	r.Use(middleware.AccessLog(log))
	r.Use(middleware.Recover(log))
	r.Use(middleware.SecurityHeaders())
	r.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.Server.AllowedOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"},
		AllowHeaders:     []string{"Content-Type", "Authorization", "X-Request-Id", "X-Actor-Id", "X-Actor-Name", "X-Actor-Role", "X-Actor-Kitchen"},
		ExposeHeaders:    []string{"X-Request-Id"},
		AllowCredentials: true,
		MaxAge:           600 * time.Second,
	}))
	r.Use(middleware.ActorInjector())

	// health endpoints
	r.GET("/healthz", healthzHandler())
	r.GET("/readyz", readyzHandler(deps))
	r.GET("/api/v1/openapi.json", openapiHandler())
	r.GET("/api/v1/version", versionHandler())

	v1 := r.Group("/api/v1")
	{
		// Kitchens
		k := v1.Group("/kitchens")
		{
			h := &KitchenHandler{svc: services.Kitchen, val: val}
			k.GET("", h.List)
			k.POST("", middleware.Authorize("admin", "manager"), h.Create)
			k.GET("/:id", h.Get)
			k.PUT("/:id", middleware.Authorize("admin", "manager"), h.Update)
			k.DELETE("/:id", middleware.Authorize("admin"), h.Delete)
			k.GET("/:id/teams", h.ListTeams)
			k.POST("/:id/teams", middleware.Authorize("admin", "manager"), h.CreateTeam)
		}

		// Equipment
		e := v1.Group("/equipment")
		{
			h := &EquipmentHandler{svc: services.Equipment, incSvc: services.Incident, profSvc: services.Profile, val: val}
			e.GET("", h.List)
			e.POST("", middleware.Authorize("admin", "manager"), h.Create)
			e.GET("/:id", h.Get)
			e.PUT("/:id", middleware.Authorize("admin", "manager"), h.Update)
			e.DELETE("/:id", middleware.Authorize("admin"), h.Delete)
			e.GET("/:id/profile", h.GetProfile)
			e.PUT("/:id/profile", middleware.Authorize("admin", "manager"), h.UpsertProfile)
			e.GET("/:id/suspensions", h.ListSuspensions)
		}

		// Incidents
		i := v1.Group("/incidents")
		{
			h := &IncidentHandler{svc: services.Incident, rec: services.Recovery, val: val}
			i.GET("", h.List)
			i.POST("", h.Create)
			i.GET("/:id", h.Get)
			i.POST("/:id/confirm", h.Confirm)
			i.POST("/:id/force_isolate", h.ForceIsolate)
			i.POST("/:id/start_repair", h.StartRepair)
			i.POST("/:id/complete_repair", h.CompleteRepair)
			i.POST("/:id/recover", h.Recover)
			i.POST("/:id/scrap", h.Scrap)
			i.GET("/:id/timeline", h.Timeline)
			i.GET("/:id/alternatives", h.ListAlternatives)
			i.POST("/:id/alternatives", h.AddAlternative)
			i.GET("/:id/impacts", h.ListImpacts)
			i.POST("/:id/impacts", h.AddImpact)
			i.GET("/:id/notifications", h.ListNotifications)
		}

		// Repairs
		rp := v1.Group("/repairs")
		{
			h := &RepairHandler{svc: services.Repair, val: val}
			rp.GET("", h.List)
			rp.POST("", h.Start)
			rp.GET("/:id", h.Get)
			rp.POST("/:id/steps", h.AddStep)
			rp.POST("/:id/parts", h.AddPart)
			rp.POST("/:id/external", h.AddExternal)
			rp.POST("/:id/complete", h.Complete)
			rp.POST("/:id/cancel", h.Cancel)
		}

		// Inspections
		ins := v1.Group("/inspections")
		{
			h := &InspectionHandler{svc: services.Inspection, val: val}
			ins.GET("/templates", h.ListTemplates)
			ins.POST("/templates", middleware.Authorize("admin", "manager"), h.CreateTemplate)
			ins.GET("/templates/:id", h.GetTemplate)
			ins.GET("/tasks", h.ListTasks)
			ins.POST("/tasks", middleware.Authorize("admin", "manager"), h.CreateTask)
			ins.GET("/tasks/:id", h.GetTask)
			ins.POST("/tasks/:id/start", h.StartTask)
			ins.POST("/tasks/:id/result", h.SubmitResult)
			ins.GET("/plans", h.ListPlans)
			ins.POST("/plans", middleware.Authorize("admin", "manager"), h.CreatePlan)
		}

		// Recovery
		rec := v1.Group("/recovery")
		{
			h := &RecoveryHandler{svc: services.Recovery, val: val}
			rec.POST("/evidence", h.AddEvidence)
			rec.GET("/incidents/:id/evidence", h.ListEvidence)
			rec.GET("/inbox", h.ListInbox)
		}

		// Alerts / risk center
		a := v1.Group("/alerts")
		{
			h := &AlertHandler{svc: services.Alert, val: val}
			a.GET("", h.List)
			a.GET("/open", h.ListOpen)
			a.GET("/mine", h.ListMine)
			a.POST("/:id/ack", h.Acknowledge)
			a.POST("/:id/resolve", h.Resolve)
		}

		// Audit / profiles / export
		aud := v1.Group("/audit")
		{
			h := &ProfileHandler{svc: services.Profile, val: val}
			aud.GET("", h.ListAudit)
			aud.GET("/export", h.ExportAudit)
			aud.GET("/profiles", h.ListProfiles)
		}

		// Attachments
		att := v1.Group("/attachments")
		{
			h := &AttachmentHandler{files: deps.Files}
			att.POST("", h.Upload)
			att.GET("/*path", h.Download)
		}
	}

	// OpenAPI spec is served from /api/v1/openapi.json above.
	_ = services
	return r
}

var ready = atomic.Bool{}

func healthzHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "time": time.Now().UTC()})
	}
}

func readyzHandler(deps *application.Deps) gin.HandlerFunc {
	return func(c *gin.Context) {
		// In-memory store is always ready.
		c.JSON(http.StatusOK, gin.H{"status": "ready", "time": time.Now().UTC()})
	}
}

func openapiHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Content-Type", "application/json")
		c.String(http.StatusOK, "%s", OpenAPISpec())
	}
}

func versionHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"app":     "community-kitchen",
			"version": "1.0.0",
			"time":    time.Now().UTC(),
		})
	}
}
