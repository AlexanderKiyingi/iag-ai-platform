package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"testing"

	"github.com/alvor-technologies/iag-platform-go/settings"

	"iag-ai-platform/backend/internal/config"
)

// Every variable the service reads is either listed on IAG Admin's AI page or
// deliberately hidden. A new variable in config.go fails this test until it is
// declared in settings.go.
func TestEverySettingIsDeclaredOrHidden(t *testing.T) {
	declared := map[string]bool{}
	for _, k := range SettingsRegistry(config.Config{}).Keys() {
		declared[k] = true
	}
	for _, k := range hiddenSettings {
		if declared[k] {
			t.Errorf("%s is both declared and hidden", k)
		}
		declared[k] = true
	}
	re := regexp.MustCompile(`(?:os\.Getenv|os\.LookupEnv|getenv|getInt)\("([A-Z][A-Z0-9_]+)"`)
	src, err := os.ReadFile("../config/config.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range re.FindAllSubmatch(src, -1) {
		if !declared[string(m[1])] {
			t.Errorf("config.go reads %s, which is neither declared in settings.go nor in hiddenSettings", m[1])
		}
	}
}

func TestSettingsReportHidesSecrets(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "very-secret-key-123")
	t.Setenv("OPS_API_URL", "http://u:p@ops.railway.internal:3010")
	c := config.Config{
		AnthropicAPIKey: "very-secret-key-123", ServiceClientSecret: "very-secret-svc",
		OpsAPIURL: os.Getenv("OPS_API_URL"), AllowServiceWrites: true, MaxAgentSteps: 8,
	}
	w := httptest.NewRecorder()
	SettingsRegistry(c).Handler()(w, httptest.NewRequest(http.MethodGet, "/api/v1/admin/settings", nil))
	var rep settings.Report
	if err := json.Unmarshal(w.Body.Bytes(), &rep); err != nil {
		t.Fatal(err)
	}
	if regexp.MustCompile(`very-secret|u:p@`).MatchString(w.Body.String()) {
		t.Fatalf("report leaks a secret: %s", w.Body.String())
	}
	seen := 0
	for _, v := range rep.Settings {
		switch v.Key {
		case "AI_ALLOW_SERVICE_WRITES":
			seen++
			if v.Value != true || !v.Critical {
				t.Fatalf("%+v", v)
			}
		case "OPS_API_URL":
			seen++
			if v.Value != "http://ops.railway.internal:3010" || v.Source != "deployment" {
				t.Fatalf("%+v", v)
			}
		}
	}
	if seen != 2 {
		t.Fatalf("expected 2 checked settings, saw %d", seen)
	}
}
