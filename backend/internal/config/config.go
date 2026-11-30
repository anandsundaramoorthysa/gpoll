// Package config loads runtime configuration from environment variables / .env.
package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	MongoURI       string
	MongoDBName    string
	RedisURL       string
	JWTSecret      string
	FrontendOrigin string
	Port           string
	Env            string
}

// Load reads .env (if present) then environment variables, applying local-dev defaults.
func Load() Config {
	_ = godotenv.Load() // ok if missing in prod, real env vars take over

	return Config{
		MongoURI:       getenv("MONGO_URI", "mongodb://localhost:27017"),
		MongoDBName:    getenv("MONGO_DB_NAME", "guvi_vote_polling"),
		RedisURL:       getenv("REDIS_URL", "redis://localhost:6379/0"),
		JWTSecret:      getenv("JWT_SECRET", "dev-secret-change-me"),
		FrontendOrigin: getenv("FRONTEND_ORIGIN", "http://localhost:5173"),
		Port:           getenv("PORT", "8080"),
		Env:            getenv("APP_ENV", "development"),
	}
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
