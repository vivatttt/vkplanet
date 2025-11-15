package handler

import (
	"net/http"
	"planet/internal/domain"
	"planet/internal/service"

	"github.com/gin-gonic/gin"
)

type PurchaseHandler struct {
	purchaseService *service.PurchaseService
	userService     *service.UserService
}

func NewPurchaseHandler(purchaseService *service.PurchaseService, userService *service.UserService) *PurchaseHandler {
	return &PurchaseHandler{
		purchaseService: purchaseService,
		userService:     userService,
	}
}

func (h *PurchaseHandler) PurchaseSubscription(c *gin.Context) {
	userID := c.Param("user_id")

	var req domain.PurchaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request", "message": err.Error()})
		return
	}

	_, err := h.userService.GetOrCreateUser(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get or create user", "message": err.Error()})
		return
	}

	response, err := h.purchaseService.PurchaseSubscription(userID, req.ServiceType, req.DurationMonths, req.Amount)
	if err != nil {
		if err.Error() == "insufficient personal balance or user not found" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "insufficient balance", "message": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "purchase failed", "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}


