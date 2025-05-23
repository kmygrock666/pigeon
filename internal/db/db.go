package db

import (
	"fmt"
	"time"

	"pigeon/internal/log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Config 數據庫配置
type Config struct {
	Host            string
	Port            int
	User            string
	Password        string
	Database        string
	Charset         string
	Collation       string
	MaxIdleConns    int
	MaxOpenConns    int
	ConnMaxLifetime int
	ConnMaxIdletime int
	// 新增 GORM 特定配置
	LogLevel      logger.LogLevel
	SlowThreshold time.Duration
	Colorful      bool
	PrepareStmt   bool
}

// DefaultConfig 返回預設配置
func DefaultConfig() *Config {
	return &Config{
		Host:            "localhost",
		Port:            3306,
		User:            "root",
		Password:        "",
		Database:        "",
		Charset:         "utf8mb4",
		Collation:       "utf8mb4_unicode_ci",
		MaxIdleConns:    10,
		MaxOpenConns:    100,
		ConnMaxLifetime: 3600,
		ConnMaxIdletime: 1800,
		LogLevel:        logger.Info,
		SlowThreshold:   time.Second,
		Colorful:        true,
		PrepareStmt:     true,
	}
}

// DB 數據庫實例
type DB struct {
	*gorm.DB
}

// New 創建數據庫實例
func New(cfg *Config) (*DB, error) {
	if cfg == nil {
		cfg = DefaultConfig()
	}

	// 構建DSN
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&collation=%s&parseTime=True&loc=Local",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.Database,
		cfg.Charset,
		cfg.Collation,
	)

	// 配置GORM
	config := &gorm.Config{
		Logger:      log.NewGormLogger(log.New(&log.Config{Level: "info"}), cfg.LogLevel),
		PrepareStmt: cfg.PrepareStmt,
	}

	// 連接數據庫
	db, err := gorm.Open(mysql.Open(dsn), config)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// 配置連接池
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get database instance: %w", err)
	}

	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetime) * time.Second)
	sqlDB.SetConnMaxIdleTime(time.Duration(cfg.ConnMaxIdletime) * time.Second)

	return &DB{db}, nil
}

// Transaction 事務處理
func (db *DB) Transaction(fc func(tx *gorm.DB) error) error {
	return db.DB.Transaction(fc)
}

// Close 關閉數據庫連接
func (db *DB) Close() error {
	sqlDB, err := db.DB.DB()
	if err != nil {
		return fmt.Errorf("failed to get database instance: %w", err)
	}
	return sqlDB.Close()
}
