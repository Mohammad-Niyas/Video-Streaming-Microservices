package config

import "os"

// Config holds all environment values
type AppConfig struct {
    Port       string
    HLSStorage string
}

func LoadConfig() AppConfig {
    return AppConfig{
        Port:       getEnv("PORT", "8081"),
        HLSStorage: getEnv("HLS_STORAGE", "./storage/hls"),
    }
}

func getEnv(key, defaultVal string) string {
    if val := os.Getenv(key); val != "" {
        return val
    }
    return defaultVal
}