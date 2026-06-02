package config

import "os"

type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	Port       string
	SessionKey string
}

func Load() *Config {
	return &Config{
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "3306"),
		DBUser:     getEnv("DB_USER", "bloguser"),
		DBPassword: getEnv("DB_PASSWORD", "blogpass"),
		DBName:     getEnv("DB_NAME", "blogdb"),
		Port:       getEnv("PORT", "8080"),
		SessionKey: getEnv("SESSION_KEY", "ucWUmDHzzOL6oLLIonzmr37DUutiNj9TEY42PQV1XdYZpt2kTKSCmSb1j+xPgMQW"),
	}
}

// DSN 拼成 MySQL 连接字符串
// parseTime=true 让 DATETIME 自动扫描为 time.Time，否则报错
func (c *Config) DSN() string {
	return c.DBUser + ":" + c.DBPassword +
		"@tcp(" + c.DBHost + ":" + c.DBPort + ")/" + c.DBName + "?parseTime=true&multiStatements=true"
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
