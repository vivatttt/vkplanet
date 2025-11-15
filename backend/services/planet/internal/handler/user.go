package handler

import (
	"net/http"
	"planet/internal/service"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	user, err := h.userService.CreateUser()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, user)
}

func (h *UserHandler) GetProfile(c *gin.Context) {
	userID := c.Param("user_id")

	_, err := h.userService.GetOrCreateUser(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	profile, err := h.userService.GetUserProfile(userID)
	if err != nil {
		if err.Error() == "user not found" {
			c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, profile)
}

func (h *UserHandler) GetExtendedProfile(c *gin.Context) {
	userID := c.Param("user_id")

	user, err := h.userService.GetOrCreateUser(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get or create user", "message": err.Error()})
		return
	}

	if user == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "user creation failed"})
		return
	}

	profile, err := h.userService.GetExtendedUserProfile(userID)
	if err != nil {
		if err.Error() == "user not found" {
			user, createErr := h.userService.GetOrCreateUser(userID)
			if createErr != nil || user == nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "user not found and creation failed", "message": err.Error()})
				return
			}
			profile, err = h.userService.GetExtendedUserProfile(userID)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get profile after creation", "message": err.Error()})
				return
			}
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get profile", "message": err.Error()})
			return
		}
	}

	c.JSON(http.StatusOK, profile)
}


