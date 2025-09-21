package db

import (
    "log"
    "time"

    "backend/internal/config"

    "gorm.io/driver/mysql"
    "gorm.io/gorm"
    "gorm.io/gorm/logger"
)

// Connect opens a GORM connection to MySQL with sane defaults.
func Connect(cfg config.Config) (*gorm.DB, error) {
    gcfg := &gorm.Config{
        Logger: logger.Default.LogMode(logger.Warn),
    }
    gdb, err := gorm.Open(mysql.Open(cfg.DSN()), gcfg)
    if err != nil {
        return nil, err
    }

    sqlDB, err := gdb.DB()
    if err != nil {
        return nil, err
    }

    sqlDB.SetMaxOpenConns(cfg.DBMaxOpenConns)
    sqlDB.SetMaxIdleConns(cfg.DBMaxIdleConns)
    sqlDB.SetConnMaxLifetime(cfg.DBConnMaxLifetime)

    // Quick ping with small timeout to validate connectivity
    pingCh := make(chan error, 1)
    go func() { pingCh <- sqlDB.Ping() }()

    select {
    case err := <-pingCh:
        if err != nil {
            return nil, err
        }
    case <-time.After(2 * time.Second):
        log.Println("db: ping timed out; continuing")
    }

    return gdb, nil
}

// Migrate runs auto-migrations on provided models.
func Migrate(gdb *gorm.DB, models ...interface{}) error {
    return gdb.AutoMigrate(models...)
}

