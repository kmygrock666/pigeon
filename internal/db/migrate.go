package db

import (
	"fmt"
	"time"

	"gorm.io/gorm"
)

// Migration 遷移記錄
type Migration struct {
	ID        uint   `gorm:"primarykey"`
	Name      string `gorm:"type:varchar(255);not null;unique"`
	CreatedAt time.Time
}

// Migrator 遷移器
type Migrator struct {
	db *DB
}

// NewMigrator 創建遷移器
func NewMigrator(db *DB) *Migrator {
	return &Migrator{db: db}
}

// AutoMigrate 自動遷移
func (m *Migrator) AutoMigrate(models ...interface{}) error {
	return m.db.AutoMigrate(models...)
}

// CreateMigrationTable 創建遷移表
func (m *Migrator) CreateMigrationTable() error {
	return m.db.AutoMigrate(&Migration{})
}

// RunMigration 執行遷移
func (m *Migrator) RunMigration(name string, fn func(*gorm.DB) error) error {
	// 檢查是否已執行
	var count int64
	if err := m.db.Model(&Migration{}).Where("name = ?", name).Count(&count).Error; err != nil {
		return fmt.Errorf("failed to check migration: %w", err)
	}
	if count > 0 {
		return nil
	}

	// 執行遷移
	if err := fn(m.db.DB); err != nil {
		return fmt.Errorf("failed to run migration %s: %w", name, err)
	}

	// 記錄遷移
	if err := m.db.Create(&Migration{Name: name}).Error; err != nil {
		return fmt.Errorf("failed to record migration: %w", err)
	}

	return nil
}

// RollbackMigration 回滾遷移
func (m *Migrator) RollbackMigration(name string, fn func(*gorm.DB) error) error {
	// 檢查是否已執行
	var count int64
	if err := m.db.Model(&Migration{}).Where("name = ?", name).Count(&count).Error; err != nil {
		return fmt.Errorf("failed to check migration: %w", err)
	}
	if count == 0 {
		return nil
	}

	// 執行回滾
	if err := fn(m.db.DB); err != nil {
		return fmt.Errorf("failed to rollback migration %s: %w", name, err)
	}

	// 刪除遷移記錄
	if err := m.db.Where("name = ?", name).Delete(&Migration{}).Error; err != nil {
		return fmt.Errorf("failed to delete migration record: %w", err)
	}

	return nil
}
