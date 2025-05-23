package service

import (
	"context"
	"errors"
	"pigeon/internal/model"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// UserService 用戶服務介面
type UserService interface {
	Create(ctx context.Context, username, email, password string) (*model.User, error)
	List(ctx context.Context) ([]model.User, error)
	Get(ctx context.Context, id string) (*model.User, error)
	Update(ctx context.Context, id string, username, email, password string) (*model.User, error)
	Delete(ctx context.Context, id string) error
}

// userService 用戶服務實作
type userService struct {
	db *gorm.DB
}

// NewUserService 創建用戶服務實例
func NewUserService(db *gorm.DB) UserService {
	return &userService{db: db}
}

// Create 創建用戶
func (s *userService) Create(ctx context.Context, username, email, password string) (*model.User, error) {
	// 檢查用戶名是否已存在
	var existingUser model.User
	if err := s.db.WithContext(ctx).Where("username = ?", username).First(&existingUser).Error; err == nil {
		return nil, errors.New("username already exists")
	}

	// 加密密碼
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		Username: username,
		Email:    email,
		Password: string(hashedPassword),
	}

	if err := s.db.WithContext(ctx).Create(user).Error; err != nil {
		return nil, err
	}

	return user, nil
}

// List 獲取用戶列表
func (s *userService) List(ctx context.Context) ([]model.User, error) {
	var users []model.User
	if err := s.db.WithContext(ctx).Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

// Get 獲取用戶詳情
func (s *userService) Get(ctx context.Context, id string) (*model.User, error) {
	var user model.User
	if err := s.db.WithContext(ctx).First(&user, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.New("user not found")
		}
		return nil, err
	}
	return &user, nil
}

// Update 更新用戶
func (s *userService) Update(ctx context.Context, id string, username, email, password string) (*model.User, error) {
	var user model.User
	if err := s.db.WithContext(ctx).First(&user, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	updates := make(map[string]interface{})
	if username != "" {
		// 檢查新用戶名是否已存在
		var existingUser model.User
		if err := s.db.WithContext(ctx).Where("username = ? AND id != ?", username, id).First(&existingUser).Error; err == nil {
			return nil, errors.New("username already exists")
		}
		updates["username"] = username
	}
	if email != "" {
		updates["email"] = email
	}
	if password != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		updates["password"] = string(hashedPassword)
	}

	if err := s.db.WithContext(ctx).Model(&user).Updates(updates).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

// Delete 刪除用戶
func (s *userService) Delete(ctx context.Context, id string) error {
	result := s.db.WithContext(ctx).Delete(&model.User{}, id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return errors.New("user not found")
	}
	return nil
}
