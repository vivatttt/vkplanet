package handler

import (
	"net/http"
	"planet/internal/domain"
	"planet/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

type CharityHandler struct {
	charityService *service.CharityService
	userService    *service.UserService
}

func NewCharityHandler(charityService *service.CharityService, userService *service.UserService) *CharityHandler {
	return &CharityHandler{
		charityService: charityService,
		userService:    userService,
	}
}

func (h *CharityHandler) GetFunds(c *gin.Context) {
	category := c.Query("category")
	status := c.Query("status")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	var categoryPtr, statusPtr *string
	if category != "" {
		categoryPtr = &category
	}
	if status != "" {
		statusPtr = &status
	}

	funds, err := h.charityService.GetFunds(categoryPtr, statusPtr, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, funds)
}

func (h *CharityHandler) GetFund(c *gin.Context) {
	fundID := c.Param("fund_id")

	fund, err := h.charityService.GetFund(fundID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "fund not found", "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, fund)
}

func (h *CharityHandler) Donate(c *gin.Context) {
	userID := c.Param("user_id")

	var req domain.DonateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request", "message": err.Error()})
		return
	}

	_, err := h.userService.GetOrCreateUser(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get or create user", "message": err.Error()})
		return
	}

	response, err := h.charityService.Donate(userID, req.FundID, req.Amount)
	if err != nil {
		if err.Error() == "insufficient charity balance or user not found" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "insufficient balance", "message": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "donation failed", "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

func (h *CharityHandler) TopUpCharityBalance(c *gin.Context) {
	userID := c.Param("user_id")

	var req domain.TopUpRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request", "message": err.Error()})
		return
	}

	_, err := h.userService.GetOrCreateUser(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get or create user", "message": err.Error()})
		return
	}

	response, err := h.charityService.TopUpCharityBalance(userID, req.Amount)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "top up failed", "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}


