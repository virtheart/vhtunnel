package handlers

import (
	"net/http"
	"time"
	"vhtunnel/console/response"
	"vhtunnel/console/services"

	"github.com/gin-gonic/gin"
)

type MembershipHandler struct {
	planService        *services.MembershipPlanService
	membershipService  *services.MembershipService
	concurrencyService *services.ConcurrencyService
}

func NewMembershipHandler() *MembershipHandler {
	return &MembershipHandler{
		planService:        services.NewMembershipPlanService(),
		membershipService:  services.NewMembershipService(),
		concurrencyService: services.NewConcurrencyService(),
	}
}

func (h *MembershipHandler) ListPlans(c *gin.Context) {
	plans, err := h.planService.ListPlans()
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	response.Success(c, plans)
}

func (h *MembershipHandler) Me(c *gin.Context) {
	userID := c.GetUint("userID")
	plan, expireAt, err := h.membershipService.GetEffectivePlanByUserID(userID)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	currentConcurrency, _ := h.concurrencyService.GetUserConcurrency(userID)

	tunnelService := services.NewTunnelService()
	tunnels, err := tunnelService.GetUserTunnels(userID)
	if err != nil {
		response.ErrorWithStatus(c, http.StatusInternalServerError, 500, err.Error())
		return
	}
	currentTunnels := len(tunnels)

	var exp *time.Time
	if expireAt != nil {
		t := *expireAt
		exp = &t
	}

	response.Success(c, gin.H{
		"plan":      plan,
		"expire_at": exp,
		"usage":     gin.H{"tunnels": currentTunnels, "concurrency": currentConcurrency},
		"quota":     gin.H{"max_tunnels": plan.MaxTunnels, "max_total_concurrency": plan.MaxTotalConcurrency, "max_tunnel_concurrency": plan.MaxTunnelConcurrency},
	})
}
