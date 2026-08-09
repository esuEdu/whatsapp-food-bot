package config

import (
	"fmt"
	"os"
	"strings"
)

type Config struct {
	DatabaseURL           string
	Port                  string
	WhatsAppToken         string
	WhatsAppPhoneNumberID string
	WebhookVerifyToken    string
}

// Load reads required env vars and returns an error listing any that are missing.
// PORT defaults to "8080" when not set.
func Load() (*Config, error) {
	var missing []string

	get := func(key string) string {
		v := os.Getenv(key)
		if v == "" {
			missing = append(missing, key)
		}
		return v
	}

	cfg := &Config{
		DatabaseURL:           get("DATABASE_URL"),
		WhatsAppToken:         get("WHATSAPP_TOKEN"),
		WhatsAppPhoneNumberID: get("WHATSAPP_PHONE_NUMBER_ID"),
		WebhookVerifyToken:    get("WEBHOOK_VERIFY_TOKEN"),
		Port:                  os.Getenv("PORT"),
	}

	if len(missing) > 0 {
		return nil, fmt.Errorf("missing required env vars: %s", strings.Join(missing, ", "))
	}

	if cfg.Port == "" {
		cfg.Port = "8080"
	}

	return cfg, nil
}
