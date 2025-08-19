package config


import (
"fmt"
"os"
)


type Config struct {
Env string
HTTPHost string
HTTPPort string
DBHost string
DBPort string
DBUser string
DBPass string
DBName string
JWTSecret string
TokenTTLHours int
}


func Load() Config {
cfg := Config{
Env: getEnv("APP_ENV", "dev"),
HTTPHost: getEnv("HTTP_HOST", "0.0.0.0"),
HTTPPort: getEnv("HTTP_PORT", "8080"),
DBHost: getEnv("DB_HOST", "db"),
DBPort: getEnv("DB_PORT", "5432"),
DBUser: getEnv("DB_USER", "postgres"),
DBPass: getEnv("DB_PASSWORD", "postgres"),
DBName: getEnv("DB_NAME", "otp_auth"),
JWTSecret: getEnv("JWT_SECRET", "dev-secret-change"),
TokenTTLHours: getEnvInt("TOKEN_TTL_HOURS", 24),
}
return cfg
}


func (c Config) HTTPAddr() string {
return fmt.Sprintf("%s:%s", c.HTTPHost, c.HTTPPort)
}


func getEnv(k, def string) string {
if v := os.Getenv(k); v != "" { return v }
return def
}


func getEnvInt(k string, def int) int {
if v := os.Getenv(k); v != "" {
var out int
_, err := fmt.Sscanf(v, "%d", &out)
if err == nil { return out }
}
return def
}