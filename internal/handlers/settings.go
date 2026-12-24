package handlers

import (
	"github.com/alvor-technologies/iag-platform-go/settings"

	"iag-ai-platform/backend/internal/config"
)

// hiddenSettings are variables this service reads that IAG Admin does not
// list: secrets it must never show and platform plumbing (ports, auth trust,
// database, migrations, provider API key and version) nobody should change
// from a settings page. settings_test.go fails when config reads a variable
// that is in neither list.
var hiddenSettings = []string{
	"ENVIRONMENT", "SERVICE_NAME", "PORT", "LOG_LEVEL", "DATABASE_URL", "AUTO_MIGRATE",
	"AUTH_MODE", "JWT_ISSUER", "JWKS_URL", "AUDIENCE", "SERVICE_CLIENT_ID", "SERVICE_CLIENT_SECRET",
	"TRUSTED_PROXIES", "ANTHROPIC_API_KEY", "ANTHROPIC_VERSION", "AI_SERVICES_JSON",
}

// SettingsRegistry describes the AI platform's settings for IAG Admin
// (GET /api/v1/admin/settings).
func SettingsRegistry(c config.Config) *settings.Registry {
	return settings.New("iag-ai-platform",
		// Model
		settings.Setting{
			Key: "AI_DEFAULT_MODEL", Group: "Model", Kind: settings.Text, Default: "claude-sonnet-4-6",
			Label:   "Model used when a request names none",
			Current: func() any { return c.DefaultModel },
		},
		settings.Setting{
			Key: "AI_MAX_OUTPUT_TOKENS", Group: "Model", Kind: settings.Int, Default: "1024",
			Label:       "Longest answer the model may write (tokens)",
			Description: "A higher value allows longer answers and costs more.",
			Current:     func() any { return c.MaxOutputTokens },
		},
		settings.Setting{
			Key: "AI_EMBEDDING_DIM", Group: "Model", Kind: settings.Int, Default: "256",
			Label:   "Size of the search vectors",
			Current: func() any { return c.EmbeddingDim },
		},

		// Agents
		settings.Setting{
			Key: "AI_ALLOW_SERVICE_WRITES", Group: "Agents", Kind: settings.Bool, Default: "false",
			Label:       "Let agents change data in other tools",
			Description: "Off: agents can only read from other tools. On: they may also create and update records there.",
			Critical:    true,
			ConnectsTo:  "platform",
			Current:     func() any { return c.AllowServiceWrites },
		},
		settings.Setting{
			Key: "AI_MAX_AGENT_STEPS", Group: "Agents", Kind: settings.Int, Default: "8",
			Label:   "Most steps an agent may take for one request",
			Current: func() any { return c.MaxAgentSteps },
		},
		settings.Setting{
			Key: "AI_MAX_DELEGATION_DEPTH", Group: "Agents", Kind: settings.Int, Default: "3",
			Label:   "How many agents may hand work on to one another",
			Current: func() any { return c.MaxDelegationDepth },
		},
		settings.Setting{
			Key: "AI_SEED_AGENTS", Group: "Agents", Kind: settings.Bool, Default: "true",
			Label:       "Install the standard agents on start-up",
			Description: "On: the default coordinator and specialist agents are added when missing. Off: the catalogue is managed only through the API.",
			Current:     func() any { return c.SeedAgents },
		},

		// Limits
		settings.Setting{
			Key: "RATE_LIMIT_PER_MIN", Group: "Limits", Kind: settings.Int, Default: "120",
			Label:       "Requests allowed per minute from one caller",
			Description: "Inference is costly, so this also caps spend.",
			Current:     func() any { return c.RateLimitPerMin },
		},
		settings.Setting{
			Key: "RATE_LIMIT_STORE", Group: "Limits", Kind: settings.Choice, Choices: []string{"memory", "postgres"}, Default: "memory",
			Label:       "Where request counts are kept",
			Description: "memory: each server counts on its own. postgres: all servers share one budget.",
			Current:     func() any { return c.RateLimitStore },
		},

		// Connections
		settings.Setting{
			Key: "ANTHROPIC_BASE_URL", Group: "Connections", Kind: settings.Address, Default: "https://api.anthropic.com",
			Label:   "Model provider address",
			Current: func() any { return c.AnthropicBaseURL },
		},
		settings.Setting{
			Key: "OPS_API_URL", Group: "Connections", Kind: settings.Address,
			Label:       "Platform operations address",
			Description: "Where agents look up operational data. Unset: those agent tools are unavailable.",
			ConnectsTo:  "platform",
			Current:     func() any { return c.OpsAPIURL },
		},
		settings.Setting{
			Key: "CORS_ALLOWED_ORIGINS", Group: "Connections", Kind: settings.List,
			Label:       "Web apps allowed to call the AI platform",
			Description: "Also read from CORS_ALLOW_ORIGIN, CORS_ORIGIN, ALLOWED_ORIGINS and CORS_ORIGINS.",
			Current:     func() any { return c.CORSOrigins },
		},
	)
}
