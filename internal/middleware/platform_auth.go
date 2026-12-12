package middleware

import (
	"net/http"
	"strings"

	"github.com/alvor-technologies/iag-platform-go/apierr"
	"github.com/alvor-technologies/iag-platform-go/authclient"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"iag-ai-platform/backend/internal/ctxkeys"
)

type PlatformAuth struct {
	authMode string
	verifier *authclient.Verifier
}

type PlatformAuthOptions struct {
	Mode     string
	Verifier *authclient.Verifier
}

func NewPlatformAuth(opts PlatformAuthOptions) *PlatformAuth {
	return &PlatformAuth{authMode: opts.Mode, verifier: opts.Verifier}
}

func SetAuthMode(c *gin.Context, mode string) { c.Set(ctxkeys.AuthMode, mode) }

func isPublicProbePath(path string) bool {
	switch path {
	case "/health", "/healthz", "/ready":
		return true
	default:
		return false
	}
}

func (m *PlatformAuth) AttachPrincipal() gin.HandlerFunc {
	return func(c *gin.Context) {
		SetAuthMode(c, m.authMode)
		if isPublicProbePath(c.Request.URL.Path) {
			c.Next()
			return
		}
		if m.authMode == "jwt" {
			m.fromJWT(c)
			return
		}
		c.Next()
	}
}

func (m *PlatformAuth) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		if isPublicProbePath(c.Request.URL.Path) {
			c.Next()
			return
		}
		if _, ok := PlatformClaims(c); !ok {
			apierr.Unauthorized(c, "authentication required")
			return
		}
		c.Next()
	}
}

func (m *PlatformAuth) fromJWT(c *gin.Context) {
	if m.verifier == nil {
		apierr.Write(c, http.StatusServiceUnavailable, apierr.CodeServiceUnavailable, "JWT verifier not configured")
		return
	}
	tokenStr := bearerToken(c)
	if tokenStr == "" {
		c.Next()
		return
	}
	claims, err := m.verifier.Verify(tokenStr)
	if err != nil {
		apierr.Unauthorized(c, "invalid or expired token")
		return
	}
	userID, _ := uuid.Parse(claims.Subject)
	setPrincipal(c, userID, claims, claims.Permissions)
	c.Next()
}

func setPrincipal(c *gin.Context, userID uuid.UUID, claims *authclient.Claims, perms []string) {
	c.Set(ctxkeys.UserID, userID)
	c.Set(ctxkeys.Claims, claims)
	c.Set(ctxkeys.Permissions, perms)
}

func UserID(c *gin.Context) (uuid.UUID, bool) {
	v, ok := c.Get(ctxkeys.UserID)
	if !ok {
		return uuid.Nil, false
	}
	id, ok := v.(uuid.UUID)
	return id, ok
}

func PlatformClaims(c *gin.Context) (*authclient.Claims, bool) {
	v, ok := c.Get(ctxkeys.Claims)
	if !ok {
		return nil, false
	}
	cl, ok := v.(*authclient.Claims)
	return cl, ok
}

// Caller returns a stable identifier for the principal making the request,
// used to attribute AI usage. Service tokens are attributed by client_id;
// users by "user:<subject>".
func Caller(c *gin.Context) string {
	claims, ok := PlatformClaims(c)
	if !ok || claims == nil {
		return "anonymous"
	}
	if claims.ClientID != "" {
		return claims.ClientID
	}
	if claims.Subject != "" {
		return "user:" + claims.Subject
	}
	return "anonymous"
}

// serviceCallerPermissions are the routes another IAG service may call with a
// client_credentials token. Authentication issues those tokens with a single
// permission, service.invoke, never ai.*: without this the strict check
// refused every service caller (CRM copilot, platform-ops diagnosis) with 403
// in production. The token is already bound to this service by its audience,
// and usage is attributed to the caller's client_id. Managing agents and
// prompts, and reading usage, stay user permissions.
var serviceCallerPermissions = map[string]bool{
	"ai.use_inference": true,
	"ai.run_agents":    true,
}

const permServiceInvoke = "service.invoke"

func servicePrincipalMay(claims *authclient.Claims, code string) bool {
	return claims != nil && claims.IsService() && claims.ClientID != "" &&
		claims.HasPermission(permServiceInvoke) && serviceCallerPermissions[code]
}

func RequirePermission(code string) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims, ok := PlatformClaims(c)
		if !ok {
			if isStrictRBAC(c) {
				apierr.WriteWith(c, http.StatusForbidden, apierr.CodeForbidden,
					"permission denied: "+code, gin.H{"required_permission": code})
				return
			}
			c.Next()
			return
		}
		if claims.IsSuperuser || claims.IsStaff || claims.HasPermission(code) {
			c.Next()
			return
		}
		if servicePrincipalMay(claims, code) {
			c.Next()
			return
		}
		perms, _ := c.Get(ctxkeys.Permissions)
		list, _ := perms.([]string)
		if len(list) == 0 && !isStrictRBAC(c) {
			c.Next()
			return
		}
		apierr.WriteWith(c, http.StatusForbidden, apierr.CodeForbidden,
			"permission denied: "+code, gin.H{"required_permission": code})
	}
}

func bearerToken(c *gin.Context) string {
	header := c.GetHeader("Authorization")
	if strings.HasPrefix(header, "Bearer ") {
		return strings.TrimPrefix(header, "Bearer ")
	}
	return ""
}
