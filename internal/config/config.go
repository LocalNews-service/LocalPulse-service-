package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	ServiceName    string
	HTTPAddr       string
	DatabaseURL    string
	AuthServiceURL string
	ContentURL     string
	ModerationURL  string
	MarketplaceURL string
	AllowedOrigins []string
	SessionTTL      time.Duration
	CookieSecure    bool
	RecaptchaKey    string
	RecaptchaScore  float64
	EditorSignupKey string
	OpenRouterKey   string
	OpenRouterMdl   string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	StaticDir       string
	Seed            bool

	PublicSiteURL   string
	ResendAPIKey    string
	NewsletterFromName  string
	NewsletterFromEmail string
	NewsletterConfirmPath string
	NewsletterUnsubscribePath string
	NewsletterRatePerHour int

	SMTPHost     string
	SMTPPort     int
	SMTPUsername string
	SMTPPassword string

	PushPublicKey  string
	PushPrivateKey string
	PushSubject    string

	AggregatorEnabled          bool
	AggregatorAutoPublish      bool
	AggregatorAutoTrust        []string
	AggregatorAuthorID         string
	AggregatorDefaultCategory  string
	AggregatorDefaultLocality  string
}

const (
	defaultReadTimeout  = 15 * time.Second
	defaultWriteTimeout = 30 * time.Second
	defaultSessionTTL   = 7 * 24 * time.Hour
	defaultRecaptcha    = 0.5
	defaultOpenRouter   = "openai/gpt-4.1-mini"
)

func Load(serviceName string) (Config, error) {
	cfg := Config{
		ServiceName:    serviceName,
		HTTPAddr:       env("HTTP_ADDR", ":8080"),
		DatabaseURL:    env("DATABASE_URL", ""),
		AuthServiceURL: env("AUTH_SERVICE_URL", "http://127.0.0.1:8081"),
		ContentURL:     env("CONTENT_SERVICE_URL", "http://127.0.0.1:8082"),
		ModerationURL:  env("MODERATION_SERVICE_URL", "http://127.0.0.1:8083"),
		MarketplaceURL: env("MARKETPLACE_SERVICE_URL", "http://127.0.0.1:8084"),
		AllowedOrigins: splitList(env("ALLOWED_ORIGINS", "http://localhost:5173,http://127.0.0.1:5173")),
		SessionTTL:      envDuration("SESSION_TTL", defaultSessionTTL),
		CookieSecure:    envBool("SESSION_COOKIE_SECURE", false),
		RecaptchaKey:    env("RECAPTCHA_SECRET_KEY", ""),
		RecaptchaScore:  envFloat("RECAPTCHA_MIN_SCORE", defaultRecaptcha),
		EditorSignupKey: env("EDITOR_SIGNUP_KEY", ""),
		OpenRouterKey:   env("OPENROUTER_API_KEY", ""),
		OpenRouterMdl:   env("OPENROUTER_MODEL", defaultOpenRouter),
		ReadTimeout:     envDuration("HTTP_READ_TIMEOUT", defaultReadTimeout),
		WriteTimeout:    envDuration("HTTP_WRITE_TIMEOUT", defaultWriteTimeout),
		StaticDir:       env("STATIC_DIR", ""),
		Seed:            envBool("SEED_DATA", false),

		PublicSiteURL:             env("PUBLIC_SITE_URL", "https://panoramakraju.pl"),
		ResendAPIKey:              env("RESEND_API_KEY", ""),
		NewsletterFromName:        env("NEWSLETTER_FROM_NAME", "Panorama Kraju"),
		NewsletterFromEmail:       env("NEWSLETTER_FROM_EMAIL", "newsletter@panoramakraju.pl"),
		NewsletterConfirmPath:     env("NEWSLETTER_CONFIRM_PATH", "/newsletter/potwierdz"),
		NewsletterUnsubscribePath: env("NEWSLETTER_UNSUBSCRIBE_PATH", "/newsletter/wypisz"),
		NewsletterRatePerHour:     envInt("NEWSLETTER_RATE_PER_HOUR", 5),

		SMTPHost:     env("SMTP_HOST", ""),
		SMTPPort:     envInt("SMTP_PORT", 587),
		SMTPUsername: env("SMTP_USERNAME", ""),
		SMTPPassword: env("SMTP_PASSWORD", ""),

		PushPublicKey:  env("WEBPUSH_PUBLIC_KEY", ""),
		PushPrivateKey: env("WEBPUSH_PRIVATE_KEY", ""),
		PushSubject:    env("WEBPUSH_SUBJECT", "mailto:redakcja@panoramakraju.pl"),

		AggregatorEnabled:         envBool("AGGREGATOR_ENABLED", true),
		AggregatorAutoPublish:     envBool("AGGREGATOR_AUTO_PUBLISH", true),
		AggregatorAutoTrust:       splitList(env("AGGREGATOR_AUTO_TRUST", "LICENSED,OWN")),
		AggregatorAuthorID:        env("AGGREGATOR_AUTHOR_ID", ""),
		AggregatorDefaultCategory: env("AGGREGATOR_DEFAULT_CATEGORY", "wiadomosci"),
		AggregatorDefaultLocality: env("AGGREGATOR_DEFAULT_LOCALITY", ""),
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) Validate() error {
	if strings.TrimSpace(c.ServiceName) == "" {
		return fmt.Errorf("config: nazwa usługi jest wymagana")
	}
	if strings.TrimSpace(c.HTTPAddr) == "" {
		return fmt.Errorf("config: HTTP_ADDR jest wymagany")
	}
	return nil
}

func env(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && strings.TrimSpace(value) != "" {
		return strings.TrimSpace(value)
	}
	return fallback
}

func envDuration(key string, fallback time.Duration) time.Duration {
	value, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(value) == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(strings.TrimSpace(value))
	if err != nil {
		return fallback
	}
	return parsed
}

func envInt(key string, fallback int) int {
	value, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(value) == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		return fallback
	}
	return parsed
}

func envFloat(key string, fallback float64) float64 {
	value, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(value) == "" {
		return fallback
	}
	parsed, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil {
		return fallback
	}
	return parsed
}

func envBool(key string, fallback bool) bool {
	value, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(value) == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(strings.TrimSpace(value))
	if err != nil {
		return fallback
	}
	return parsed
}

func splitList(value string) []string {
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}
