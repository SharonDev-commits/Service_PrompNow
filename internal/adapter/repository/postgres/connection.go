package postgres

import (
	"fmt"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type Config struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
}

// NewConnection abre o pool de conexões com o Postgres. SSLMode nunca deve
// ser "disable" fora do ambiente local — exija TLS em staging/produção.
func NewConnection(cfg Config) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName, cfg.SSLMode,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger:                   logger.Default.LogMode(logger.Warn),
		PrepareStmt:              true, // força prepared statements (mitigação SQLi)
		DisableNestedTransaction: true,
	})
	if err != nil {
		return nil, fmt.Errorf("connecting to postgres: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(20)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)

	return db, nil
}

// AutoMigrate cria/atualiza o schema. Em produção, prefira migrations
// versionadas (ex: golang-migrate) em vez de AutoMigrate.
func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(&ProjectModel{}, &SpecModel{})
}
