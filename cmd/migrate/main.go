package main

import (
	"flag"
	"fmt"
	"os"

	"gorm.io/gorm"

	"pigeon/internal/config"
	"pigeon/internal/db"
	"pigeon/internal/model"
)

func main() {
	// 解析命令行參數
	configPath := flag.String("config", "config/config.yaml", "配置文件路徑")
	action := flag.String("action", "up", "migrate動作: up/down")
	flag.Parse()

	// 加載配置
	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Printf("Failed to load config: %v\n", err)
		os.Exit(1)
	}

	// 獲取默認數據庫配置
	dbConfig := cfg.Database["default"]
	if dbConfig.Database == "" {
		fmt.Println("No database configuration found")
		os.Exit(1)
	}

	// 創建數據庫配置
	databaseConfig := &db.Config{
		Host:            dbConfig.Host,
		Port:            dbConfig.Port,
		User:            dbConfig.User,
		Password:        dbConfig.Password,
		Database:        dbConfig.Database,
		Charset:         dbConfig.Charset,
		Collation:       dbConfig.Collation,
		MaxIdleConns:    dbConfig.MaxIdleConns,
		MaxOpenConns:    dbConfig.MaxOpenConns,
		ConnMaxLifetime: int(dbConfig.ConnMaxLifetime.Seconds()),
		ConnMaxIdletime: int(dbConfig.ConnMaxIdletime.Seconds()),
	}

	// 創建數據庫連接
	database, err := db.New(databaseConfig)
	if err != nil {
		fmt.Printf("Failed to connect to database: %v\n", err)
		os.Exit(1)
	}
	defer database.Close()

	// 執行遷移
	switch *action {
	case "up":
		if err := runMigrations(database.DB); err != nil {
			fmt.Printf("Failed to run migrations: %v\n", err)
			os.Exit(1)
		}
	case "down":
		if err := rollbackMigrations(database.DB); err != nil {
			fmt.Printf("Failed to rollback migrations: %v\n", err)
			os.Exit(1)
		}
	default:
		fmt.Printf("Unknown action: %s\n", *action)
		os.Exit(1)
	}
}

// runMigrations 執行所有遷移
func runMigrations(db *gorm.DB) error {
	// 自動遷移所有 model
	if err := db.AutoMigrate(
		&model.User{},
		// 在這裡添加更多 model...
	); err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	fmt.Println("Successfully ran all migrations")
	return nil
}

// rollbackMigrations 回滾所有遷移
func rollbackMigrations(db *gorm.DB) error {
	// 刪除所有表
	if err := db.Migrator().DropTable(
		&model.User{},
		// 在這裡添加更多 model...
	); err != nil {
		return fmt.Errorf("failed to rollback migrations: %w", err)
	}

	fmt.Println("Successfully rolled back all migrations")
	return nil
}
