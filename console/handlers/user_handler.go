package handlers

import (
	"net/http"
	"strconv"
	"vhtunnel/console/response"
	"vhtunnel/console/services"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userService *services.UserService
}

func NewUserHandler() *UserHandler {
	return &UserHandler{
		userService: services.NewUserService(),
	}
}

// List 获取用户列表
// @Summary 获取用户列表
// @Tags User
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param current query int false "页码" default(1)
// @Param size query int false "每页数量" default(10)
// @Success 200 {object} response.Response{data=map[string]interface{}}
// @Router /users [get]
func (h *UserHandler) List(c *gin.Context) {
	// 优先尝试获取 current/size，如果没有则尝试获取 page/page_size
	pageStr := c.Query("current")
	if pageStr == "" {
		pageStr = c.DefaultQuery("page", "1")
	}

	sizeStr := c.Query("size")
	if sizeStr == "" {
		sizeStr = c.DefaultQuery("page_size", "10")
	}

	page, _ := strconv.Atoi(pageStr)
	pageSize, _ := strconv.Atoi(sizeStr)

	users, total, err := h.userService.ListUsers(page, pageSize)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}

	response.Success(c, gin.H{
		"records": users,
		"total":   total,
		"current": page,
		"size":    pageSize,
	})
}

// Get 获取用户详情
// @Summary 获取用户详情
// @Tags User
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "用户ID"
// @Success 200 {object} response.Response{data=models.User}
// @Router /users/{id} [get]
func (h *UserHandler) Get(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, "invalid user id")
		return
	}

	user, err := h.userService.GetUser(uint(id))
	if err != nil {
		response.ErrorWithStatus(c, http.StatusNotFound, 404, "user not found")
		return
	}

	response.Success(c, user)
}

// UpdateUserRequest 更新用户请求
type UpdateUserRequest struct {
	Email  string `json:"email"`
	Type   string `json:"type"`
	Status string `json:"status"`
}

// Update 更新用户
// @Summary 更新用户
// @Tags User
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "用户ID"
// @Param request body UpdateUserRequest true "更新信息"
// @Success 200 {object} response.Response{data=map[string]string}
// @Router /users/{id} [put]
func (h *UserHandler) Update(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, "invalid user id")
		return
	}

	var req UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, err.Error())
		return
	}

	updates := make(map[string]interface{})
	if req.Email != "" {
		updates["email"] = req.Email
	}
	if req.Type != "" {
		updates["type"] = req.Type
	}
	if req.Status != "" {
		updates["status"] = req.Status
	}

	if err := h.userService.UpdateUser(uint(id), updates); err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}

	response.Success(c, gin.H{"message": "user updated successfully"})
}

// Delete 删除用户
// @Summary 删除用户
// @Tags User
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "用户ID"
// @Success 200 {object} response.Response{data=map[string]string}
// @Router /users/{id} [delete]
func (h *UserHandler) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, "invalid user id")
		return
	}

	if err := h.userService.DeleteUser(uint(id)); err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}

	response.Success(c, gin.H{"message": "user deleted successfully"})
}

// GetInfo 获取当前登录用户信息
// @Summary 获取当前登录用户信息
// @Tags User
// @Security BearerAuth
// @Accept json
// @Produce json
// @Success 200 {object} response.Response{data=models.User}
// @Router /user/info [get]
func (h *UserHandler) GetInfo(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		response.ErrorWithStatus(c, http.StatusUnauthorized, 401, "unauthorized")
		return
	}

	user, err := h.userService.GetUser(userID.(uint))
	if err != nil {
		response.ErrorWithStatus(c, http.StatusNotFound, 404, "user not found")
		return
	}

	response.Success(c, user)
}
