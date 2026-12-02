package security

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"slices"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
)

type SecurityConfig struct {
	AuthRequired        bool              `json:"authRequired"`
	APIKeysEnv          string            `json:"apiKeysEnv"`
	TrustedOrigins      []string          `json:"trustedOrigins"`
	AllowPrivateNetwork bool              `json:"allowPrivateNetwork"`
	RateLimit           RateLimitConfig   `json:"rateLimit"`
	Concurrency         ConcurrencyConfig `json:"concurrency"`
}

type RateLimitConfig struct {
	RequestsPerMinute  int `json:"requestsPerMinute"`
	Burst              int `json:"burst"`
	LimiterIdleMinutes int `json:"limiterIdleMinutes"`
}

type ConcurrencyConfig struct {
	Global       int `json:"global"`
	PerPrincipal int `json:"perPrincipal"`
}

func DefaultSecurityConfig() *SecurityConfig {
	return &SecurityConfig{
		AuthRequired: true,
		APIKeysEnv:   "TRYON_API_KEYS",
		TrustedOrigins: []string{
			"http://localhost:3000",
			"http://127.0.0.1:3000",
		},
		AllowPrivateNetwork: false,
		RateLimit: RateLimitConfig{
			RequestsPerMinute:  10,
			Burst:              3,
			LimiterIdleMinutes: 30,
		},
		Concurrency: ConcurrencyConfig{
			Global:       2,
			PerPrincipal: 1,
		},
	}
}

func LoadSecurityConfig(ctx context.Context) (*SecurityConfig, error) {
	cfg := DefaultSecurityConfig()
	val, err := g.Cfg().Get(ctx, "security")
	if err != nil {
		return nil, err
	}
	if val.IsEmpty() {
		return nil, fmt.Errorf("配置模板缺少 security 配置")
	}

	if err := val.Scan(cfg); err != nil {
		return nil, err
	}

	if cfg.APIKeysEnv == "" {
		cfg.APIKeysEnv = "TRYON_API_KEYS"
	}
	if len(cfg.TrustedOrigins) == 0 {
		cfg.TrustedOrigins = []string{
			"http://localhost:3000",
			"http://127.0.0.1:3000",
		}
	}
	trustedOrigins, err := mergeProductionDomainOrigin(cfg.TrustedOrigins, os.Getenv("VOWMIRROR_DOMAIN"))
	if err != nil {
		return nil, err
	}
	cfg.TrustedOrigins = trustedOrigins
	if cfg.RateLimit.RequestsPerMinute <= 0 {
		cfg.RateLimit.RequestsPerMinute = 10
	}
	if cfg.RateLimit.Burst <= 0 {
		cfg.RateLimit.Burst = 3
	}
	if cfg.RateLimit.LimiterIdleMinutes <= 0 {
		cfg.RateLimit.LimiterIdleMinutes = 30
	}
	if cfg.Concurrency.Global <= 0 {
		cfg.Concurrency.Global = 2
	}
	if cfg.Concurrency.PerPrincipal <= 0 {
		cfg.Concurrency.PerPrincipal = 1
	}

	return cfg, nil
}

func mergeProductionDomainOrigin(origins []string, rawDomain string) ([]string, error) {
	domain := strings.TrimSpace(rawDomain)
	if domain == "" {
		return origins, nil
	}
	if strings.Contains(domain, "://") || strings.ContainsAny(domain, "/*?#@ \t\r\n") {
		return nil, fmt.Errorf("VOWMIRROR_DOMAIN 只能填写主机名，不能包含协议或路径")
	}
	parsed, err := url.Parse("https://" + domain)
	if err != nil || parsed.User != nil || parsed.Path != "" || parsed.RawQuery != "" || parsed.Fragment != "" || parsed.Host != domain {
		return nil, fmt.Errorf("VOWMIRROR_DOMAIN 格式无效")
	}
	host := parsed.Hostname()
	if host == "" || strings.HasPrefix(host, ".") || strings.HasSuffix(host, ".") {
		return nil, fmt.Errorf("VOWMIRROR_DOMAIN 格式无效")
	}
	origin := "https://" + domain
	if slices.Contains(origins, origin) {
		return origins, nil
	}
	return append(origins, origin), nil
}
