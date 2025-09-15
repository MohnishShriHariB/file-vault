package config

import (
    "fmt"
    "os"
    "strconv"
    "strings"

    "github.com/joho/godotenv"
)

type Config struct {
    Server   ServerConfig
    Database DatabaseConfig
    JWT      JWTConfig
    Storage  StorageConfig
    Redis    RedisConfig
    Security SecurityConfig
}

type ServerConfig struct {
    Port    string
    GinMode string
}

type DatabaseConfig struct {
    Host     string
    Port     int
    User     string
    Password string
    DBName   string
    SSLMode  string
}

type JWTConfig struct {
    PrivateKeyPath string
    PublicKeyPath  string
}

type StorageConfig struct {
    UploadPath         string
    MaxFileSize        int64
    AllowedExtensions  []string
}

type RedisConfig struct {
    Host     string
    Port     string
    Password string
}

type SecurityConfig struct {
    BcryptCost  int
    CORSOrigins []string
}

func Load(envFile string) (*Config, error) {
    if err := godotenv.Load(envFile); err != nil {
        return nil, fmt.Errorf("error loading env file: %w", err)
    }

    config := &Config{
        Server: ServerConfig{
            Port:    getEnv("PORT", "8080"),
            GinMode: getEnv("GIN_MODE", "debug"),
        },
        Database: DatabaseConfig{
            Host:     getEnv("DB_HOST", "localhost"),
            Port:     getEnvAsInt("DB_PORT", 5432),
            User:     getEnv("DB_USER", ""),
            Password: getEnv("DB_PASSWORD", ""),
            DBName:   getEnv("DB_NAME", ""),
            SSLMode:  getEnv("DB_SSL_MODE", "disable"),
        },
        JWT: JWTConfig{
            PrivateKeyPath: getEnv("JWT_PRIVATE_KEY_PATH", "./keys/private.pem"),
            PublicKeyPath:  getEnv("JWT_PUBLIC_KEY_PATH", "./keys/public.pem"),
        },
        Storage: StorageConfig{
            UploadPath:        getEnv("UPLOAD_PATH", "./uploads"),
            MaxFileSize:       getEnvAsInt64("MAX_FILE_SIZE", 10485760),
            AllowedExtensions: strings.Split(getEnv("ALLOWED_EXTENSIONS", ""), ","),
        },
        Redis: RedisConfig{
            Host:     getEnv("REDIS_HOST", "localhost"),
            Port:     getEnv("REDIS_PORT", "6379"),
            Password: getEnv("REDIS_PASSWORD", ""),
        },
        Security: SecurityConfig{
            BcryptCost:  getEnvAsInt("BCRYPT_COST", 12),
            CORSOrigins: strings.Split(getEnv("CORS_ORIGINS", ""), ","),
        },
    }

    return config, nil
}

func getEnv(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
    if value := os.Getenv(key); value != "" {
        if intValue, err := strconv.Atoi(value); err == nil {
            return intValue
        }
    }
    return defaultValue
}

func getEnvAsInt64(key string, defaultValue int64) int64 {
    if value := os.Getenv(key); value != "" {
        if int64Value, err := strconv.ParseInt(value, 10, 64); err == nil {
            return int64Value
        }
    }
    return defaultValue
}