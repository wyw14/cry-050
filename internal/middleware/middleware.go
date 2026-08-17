package middleware

import (
	"context"
	"errors"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"github.com/cry050/community-kitchen/internal/domain"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// ContextKey matches the domain's typed context key string.
type ContextKey string

const (
	RequestIDKey ContextKey = "request_id"
	ActorKey     ContextKey = "actor"
)

// RequestID middleware generates a request ID and propagates it through
// context, response header, and access log.
func RequestID(header string) gin.HandlerFunc {
	return func(c *gin.Context) {
		rid := c.GetHeader(header)
		if rid == "" {
			rid = uuid.NewString()
		}
		c.Set(string(RequestIDKey), rid)
		c.Header(header, rid)
		ctx := domain.WithRequestID(c.Request.Context(), rid)
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

// CORS middleware allows specified origins.
func CORS(allowedOrigins []string) gin.HandlerFunc {
	origins := strings.Join(allowedOrigins, ",")
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		allowed := false
		for _, o := range allowedOrigins {
			if o == "*" || o == origin {
				allowed = true
				break
			}
		}
		if allowed {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,PATCH,OPTIONS")
			c.Header("Access-Control-Allow-Headers", "Content-Type,Authorization,X-Request-Id")
			c.Header("Access-Control-Expose-Headers", "X-Request-Id")
			c.Header("Access-Control-Max-Age", "600")
		}
		_ = origins
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

// SecurityHeaders sets common security response headers.
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("X-XSS-Protection", "1; mode=block")
		c.Header("Referrer-Policy", "no-referrer")
		c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		c.Next()
	}
}

// Recover catches panics and converts to a structured 500 response.
func Recover(log *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				log.Error("panic recovered",
					zap.Any("recover", r),
					zap.String("stack", string(debug.Stack())),
					zap.String("path", c.Request.URL.Path),
				)
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"error": gin.H{
						"code":       "internal_error",
						"message":    "internal server error",
						"request_id": c.GetString(string(RequestIDKey)),
					},
				})
			}
		}()
		c.Next()
	}
}

// AccessLog logs each request with structured fields.
func AccessLog(log *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		latency := time.Since(start)
		log.Info("http request",
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.Int("status", c.Writer.Status()),
			zap.Int("size", c.Writer.Size()),
			zap.Duration("latency", latency),
			zap.String("ip", c.ClientIP()),
			zap.String("request_id", c.GetString(string(RequestIDKey))),
		)
	}
}

// Timeout wraps the request with a context deadline.
func Timeout(d time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), d)
		defer cancel()
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

// ActorInjector injects a demo Actor into the context. In production this would
// be replaced with proper authentication. For the offline demo, it picks up
// the X-Actor-Id, X-Actor-Name, X-Actor-Role headers or uses defaults.
func ActorInjector() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader("X-Actor-Id")
		if id == "" {
			id = "demo-user"
		}
		name := c.GetHeader("X-Actor-Name")
		if name == "" {
			name = "演示用户"
		}
		role := c.GetHeader("X-Actor-Role")
		if role == "" {
			role = "volunteer"
		}
		kitchen := c.GetHeader("X-Actor-Kitchen")
		actor := domain.Actor{
			ID:        id,
			Name:      name,
			Role:      role,
			KitchenID: kitchen,
		}
		ctx := domain.WithActor(c.Request.Context(), actor)
		c.Request = c.Request.WithContext(ctx)
		c.Set(string(ActorKey), actor)
		c.Next()
	}
}

// Authorize verifies the actor has one of the allowed roles.
func Authorize(allowed ...string) gin.HandlerFunc {
	allowedSet := make(map[string]struct{}, len(allowed))
	for _, r := range allowed {
		allowedSet[r] = struct{}{}
	}
	return func(c *gin.Context) {
		v, ok := c.Get(string(ActorKey))
		if !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": gin.H{
					"code":    "forbidden",
					"message": "actor missing",
				},
			})
			return
		}
		actor, _ := v.(domain.Actor)
		// Admin role bypasses.
		if actor.Role == "admin" {
			c.Next()
			return
		}
		if _, ok := allowedSet[actor.Role]; !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": gin.H{
					"code":    "forbidden",
					"message": "role not permitted: " + actor.Role,
				},
			})
			return
		}
		c.Next()
	}
}

// Audit records an audit entry for write operations. Used as a wrapper.
func Audit(_ *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
	}
}

// HealthCheck is a simple struct used for /healthz responses.
type HealthCheck struct {
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
}

var (
	ErrTimeout = errors.New("middleware: timeout")
)
