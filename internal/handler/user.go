package handler

import (
	"pigeon/internal/di"
	"pigeon/internal/service"
	"pigeon/internal/util"

	"github.com/gin-gonic/gin"
)

// CreateUserRequest 創建用戶請求
type CreateUserRequest struct {
	// 用戶名
	Username string `json:"username" validate:"required,min=3,max=32" example:"johndoe"`
	// 電子郵件
	Email string `json:"email" validate:"required,email" example:"john@example.com"`
	// 密碼
	Password string `json:"password" validate:"required,min=6,max=32" example:"123456"`
}

// UpdateUserRequest 更新用戶請求
type UpdateUserRequest struct {
	// 用戶名
	Username string `json:"username" validate:"omitempty,min=3,max=32" example:"johndoe"`
	// 電子郵件
	Email string `json:"email" validate:"omitempty,email" example:"john@example.com"`
	// 密碼
	Password string `json:"password" validate:"omitempty,min=6,max=32" example:"123456"`
}

// @Summary 創建用戶
// @Description 創建新用戶
// @Tags users
// @Accept json
// @Produce json
// @Param user body CreateUserRequest true "用戶資訊"
// @Success 200 {object} util.Response{data=model.User}
// @Failure 400 {object} util.Response
// @Failure 500 {object} util.Response
// @Router /users [post]
func CreateUser(c *gin.Context) {
	container := di.FromContext(c.Request.Context())
	if container == nil {
		util.InternalServerError(c, "Container not found")
		return
	}
	var req CreateUserRequest
	if err := util.Validate(c, &req); err != nil {
		util.BadRequest(c, err.Error())
		return
	}

	userService := service.NewUserService(container.GetDB("default").DB)
	user, err := userService.Create(c.Request.Context(), req.Username, req.Email, req.Password)
	if err != nil {
		util.InternalServerError(c, err.Error())
		return
	}

	util.Success(c, user)
}

// @Summary 獲取用戶列表 
// @Description 獲取所有用戶列表
// @Tags users
// @Produce json
// @Success 200 {object} util.Response{data=[]model.User}
// @Failure 500 {object} util.Response
// @Router /users [get]
func ListUsers(c *gin.Context) {
	container := di.FromContext(c.Request.Context())
	if container == nil {
		util.InternalServerError(c, "Container not found")
		return
	}
	userService := service.NewUserService(container.GetDB("default").DB)

	users, err := userService.List(c.Request.Context())
	if err != nil {
		util.InternalServerError(c, err.Error())
		return
	}

	util.Success(c, users)
}

// @Summary 獲取用戶詳情
// @Description 根據 ID 獲取用戶詳情
// @Tags users
// @Produce json
// @Param id path string true "用戶 ID"
// @Success 200 {object} util.Response{data=model.User}
// @Failure 500 {object} util.Response
// @Router /users/{id} [get]
func GetUser(c *gin.Context) {
	container := di.FromContext(c.Request.Context())
	if container == nil {
		util.InternalServerError(c, "Container not found")
		return
	}
	id := c.Param("id")
	userService := service.NewUserService(container.GetDB("default").DB)

	user, err := userService.Get(c.Request.Context(), id)
	if err != nil {
		util.InternalServerError(c, err.Error())
		return
	}

	util.Success(c, user)
}

// @Summary 更新用戶
// @Description 根據 ID 更新用戶資訊
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "用戶 ID"
// @Param user body UpdateUserRequest true "用戶資訊"
// @Success 200 {object} util.Response{data=model.User}
// @Failure 400 {object} util.Response
// @Failure 500 {object} util.Response
// @Router /users/{id} [put]
func UpdateUser(c *gin.Context) {
	container := di.FromContext(c.Request.Context())
	if container == nil {
		util.InternalServerError(c, "Container not found")
		return
	}
	id := c.Param("id")
	var req UpdateUserRequest
	if err := util.Validate(c, &req); err != nil {
		util.BadRequest(c, err.Error())
		return
	}

	userService := service.NewUserService(container.GetDB("default").DB)
	user, err := userService.Update(c.Request.Context(), id, req.Username, req.Email, req.Password)
	if err != nil {
		util.InternalServerError(c, err.Error())
		return
	}

	util.Success(c, user)
}

// @Summary 刪除用戶
// @Description 根據 ID 刪除用戶
// @Tags users
// @Produce json
// @Param id path string true "用戶 ID"
// @Success 200 {object} util.Response
// @Failure 500 {object} util.Response
// @Router /users/{id} [delete]
func DeleteUser(c *gin.Context) {
	container := di.FromContext(c.Request.Context())
	if container == nil {
		util.InternalServerError(c, "Container not found")
		return
	}
	id := c.Param("id")
	userService := service.NewUserService(container.GetDB("default").DB)

	if err := userService.Delete(c.Request.Context(), id); err != nil {
		util.InternalServerError(c, err.Error())
		return
	}

	util.Success(c, nil)
}
