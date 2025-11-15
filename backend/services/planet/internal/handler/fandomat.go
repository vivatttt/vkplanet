package handler

import (
	"net/http"
	"planet/internal/client"

	"github.com/gin-gonic/gin"
)

type FandomatHandler struct {
	ecoServicesClient *client.EcoServicesClient
}

func NewFandomatHandler(ecoServicesClient *client.EcoServicesClient) *FandomatHandler {
	return &FandomatHandler{
		ecoServicesClient: ecoServicesClient,
	}
}

func (h *FandomatHandler) GetFandomats(c *gin.Context) {
	fandomats, err := h.ecoServicesClient.GetFandomats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, fandomats)
}

