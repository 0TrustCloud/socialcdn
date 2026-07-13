package socialcdn

import (
	"os"
	"strings"
)

// Config points a product at the 0trust.social content delivery node.
type Config struct {
	CDNURL     string // e.g. https://0trust.social
	ConsumerID string // motionkb | williwaw | defcon | bandy
}

func LoadFromEnv(prefix, consumerID, defaultCDN string) Config {
	key := strings.ToUpper(strings.TrimSpace(prefix))
	if key == "" {
		key = "SOCIAL"
	}
	cdn := strings.TrimRight(envOr(key+"_CDN_URL", defaultCDN), "/")
	if cdn == "" {
		cdn = "https://0trust.social"
	}
	id := strings.TrimSpace(envOr(key+"_CDN_CONSUMER", consumerID))
	if id == "" {
		id = consumerID
	}
	return Config{CDNURL: cdn, ConsumerID: id}
}

func (c Config) Origin() string {
	return strings.TrimRight(strings.TrimSpace(c.CDNURL), "/")
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}