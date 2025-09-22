package config

import (
    "os"
    "strconv"
    "time"
)

type Config struct {
    HTTPPort           string
    UploadDir          string
    APIPrefix          string
    DBHost             string
    DBPort             string
    DBUser             string
    DBPassword         string
    DBName             string
    DBParams           string
    DBMaxOpenConns     int
    DBMaxIdleConns     int
    DBConnMaxLifetime  time.Duration
    AutoMigrate        bool
    ShutdownGrace      time.Duration
}

func New() Config {
    return Config{
        HTTPPort:          getEnv("PORT", "8080"),
        UploadDir:         getEnv("UPLOAD_DIR", "storage"),
        APIPrefix:         getEnv("API_PREFIX", "/go"),
        DBHost:            getEnv("DB_HOST", "127.0.0.1"),
        DBPort:            getEnv("DB_PORT", "3306"),
        DBUser:            getEnv("DB_USER", "root"),
        DBPassword:        getEnv("DB_PASSWORD", "secret"),
        DBName:            getEnv("DB_NAME", "app"),
        DBParams:          getEnv("DB_PARAMS", "charset=utf8mb4&parseTime=True&loc=Local"),
        DBMaxOpenConns:    getEnvInt("DB_MAX_OPEN_CONNS", 25),
        DBMaxIdleConns:    getEnvInt("DB_MAX_IDLE_CONNS", 25),
        DBConnMaxLifetime: getEnvDuration("DB_CONN_MAX_LIFETIME", 5*time.Minute),
        AutoMigrate:       getEnvBool("MIGRATE", true),
        ShutdownGrace:     getEnvDuration("SHUTDOWN_GRACE", 10*time.Second),
    }
}

func (c Config) HTTPAddr() string {
    return ":" + c.HTTPPort
}

func (c Config) DSN() string {
    // user:pass@tcp(host:port)/dbname?params
    return c.DBUser + ":" + c.DBPassword + "@tcp(" + c.DBHost + ":" + c.DBPort + ")/" + c.DBName + "?" + c.DBParams
}

func getEnv(key, def string) string {
    if v := os.Getenv(key); v != "" {
        return v
    }
    return def
}

func getEnvInt(key string, def int) int {
    if v := os.Getenv(key); v != "" {
        if i, err := strconv.Atoi(v); err == nil {
            return i
        }
    }
    return def
}

func getEnvBool(key string, def bool) bool {
    if v := os.Getenv(key); v != "" {
        if v == "1" || v == "true" || v == "TRUE" || v == "True" || v == "yes" || v == "Y" {
            return true
        }
        if v == "0" || v == "false" || v == "FALSE" || v == "False" || v == "no" || v == "N" {
            return false
        }
    }
    return def
}

func getEnvDuration(key string, def time.Duration) time.Duration {
    if v := os.Getenv(key); v != "" {
        if d, err := time.ParseDuration(v); err == nil {
            return d
        }
    }
    return def
}
