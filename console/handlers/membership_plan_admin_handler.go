package handlers

import (
	"net/http"
	"strconv"
	"vhtunnel/console/models"
	"vhtunnel/console/response"
	"vhtunnel/console/services"

	"github.com/gin-gonic/gin"
)

type MembershipPlanAdminHandler struct {
	service *services.MembershipPlanService
}

func NewMembershipPlanAdminHandler() *MembershipPlanAdminHandler {
	return &MembershipPlanAdminHandler{service: services.NewMembershipPlanService()}
}

func (h *MembershipPlanAdminHandler) Create(c *gin.Context) {
	var plan models.MembershipPlan
	if err := c.ShouldBindJSON(&plan); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	if err := h.service.CreatePlan(&plan); err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.Success(c, plan)
}

func (h *MembershipPlanAdminHandler) Update(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, "invalid id")
		return
	}
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, err.Error())
		return
	}
	if err := h.service.UpdatePlan(uint(id), updates); err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.Success(c, gin.H{"message": "ok"})
}

func (h *MembershipPlanAdminHandler) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusBadRequest, 400, "invalid id")
		return
	}
	if err := h.service.DeletePlan(uint(id)); err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.Success(c, gin.H{"message": "ok"})
}
