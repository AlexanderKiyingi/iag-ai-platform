package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alvor-technologies/iag-platform-go/authclient"
	"github.com/gin-gonic/gin"

	"iag-ai-platform/backend/internal/ctxkeys"
)

func runPerm(t *testing.T, claims *authclient.Claims, code string) int {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(StrictRBAC(), func(c *gin.Context) {
		if claims != nil {
			c.Set(ctxkeys.Claims, claims)
			c.Set(ctxkeys.Permissions, claims.Permissions)
		}
		c.Next()
	})
	r.POST("/x", RequirePermission(code), func(c *gin.Context) { c.Status(http.StatusOK) })
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/x", nil))
	return w.Code
}

func serviceClaims(perms ...string) *authclient.Claims {
	return &authclient.Claims{PrincipalType: authclient.PrincipalService, ClientID: "iag-crm", Permissions: perms}
}

func TestServiceTokenMayRunInferenceAndAgents(t *testing.T) {
	for _, code := range []string{"ai.use_inference", "ai.run_agents"} {
		if got := runPerm(t, serviceClaims("service.invoke"), code); got != http.StatusOK {
			t.Fatalf("%s: got %d, want 200", code, got)
		}
	}
}

func TestServiceTokenMayNotManageOrReadUsage(t *testing.T) {
	for _, code := range []string{"ai.manage_agents", "ai.manage_prompts", "ai.view_usage"} {
		if got := runPerm(t, serviceClaims("service.invoke"), code); got != http.StatusForbidden {
			t.Fatalf("%s: got %d, want 403", code, got)
		}
	}
}

func TestServiceTokenNeedsInvokeAndClientID(t *testing.T) {
	if got := runPerm(t, serviceClaims(), "ai.use_inference"); got != http.StatusForbidden {
		t.Fatalf("no service.invoke: got %d, want 403", got)
	}
	noClient := serviceClaims("service.invoke")
	noClient.ClientID = ""
	if got := runPerm(t, noClient, "ai.use_inference"); got != http.StatusForbidden {
		t.Fatalf("no client_id: got %d, want 403", got)
	}
}

func TestUserTokenWithInvokeIsNotAService(t *testing.T) {
	user := &authclient.Claims{PrincipalType: authclient.PrincipalUser, ClientID: "x", Permissions: []string{"service.invoke"}}
	if got := runPerm(t, user, "ai.use_inference"); got != http.StatusForbidden {
		t.Fatalf("got %d, want 403", got)
	}
	user.Permissions = []string{"ai.use_inference"}
	if got := runPerm(t, user, "ai.use_inference"); got != http.StatusOK {
		t.Fatalf("user with permission: got %d, want 200", got)
	}
}
