package model

import "time"

// User 用戶模型
type User struct {
	// 用戶 ID
	ID uint `json:"id" gorm:"primaryKey" example:"1"`
	// 用戶名
	Username string `json:"username" gorm:"uniqueIndex;size:32" validate:"required,min=3,max=32" example:"johndoe"`
	// 電子郵件
	Email string `json:"email" gorm:"uniqueIndex;size:128" validate:"required,email" example:"john@example.com"`
	// 密碼
	Password string `json:"password" gorm:"size:128" validate:"required,min=6,max=32" example:"123456"`
	// 創建時間
	CreatedAt time.Time `json:"created_at" gorm:"autoCreateTime"`
	// 更新時間
	UpdatedAt time.Time `json:"updated_at" gorm:"autoUpdateTime"`
}
