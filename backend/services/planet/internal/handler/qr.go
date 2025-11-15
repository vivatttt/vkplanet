package handler

import (
	"encoding/base64"
	"encoding/json"
	"log"
	"net/http"
	"planet/internal/domain"
	"planet/internal/service"

	"github.com/gin-gonic/gin"
)

type QRHandler struct {
	qrService   *service.QRService
	userService *service.UserService
}

func NewQRHandler(qrService *service.QRService, userService *service.UserService) *QRHandler {
	return &QRHandler{
		qrService:   qrService,
		userService: userService,
	}
}

func (h *QRHandler) ScanQR(c *gin.Context) {
	userID := c.Param("user_id")

	var req domain.ScanQRRequest
	var rawReq map[string]interface{}
	
	if err := c.ShouldBindJSON(&rawReq); err != nil {
		log.Printf("QR scan error: failed to bind JSON for user %s: %v", userID, err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request", "message": err.Error()})
		return
	}

	log.Printf("QR scan request for user %s: rawReq keys: %v", userID, getMapKeys(rawReq))

	if qrCode, ok := rawReq["qr_code_base64"]; ok {
		switch v := qrCode.(type) {
		case string:
			req.QRCodeBase64 = v
		case map[string]interface{}:
			jsonData, err := json.Marshal(v)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request", "message": "failed to encode qr_code_base64 object"})
				return
			}
			req.QRCodeBase64 = base64.StdEncoding.EncodeToString(jsonData)
		default:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request", "message": "qr_code_base64 must be a string or object"})
			return
		}
	} else {
		log.Printf("QR scan error: qr_code_base64 is missing for user %s", userID)
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request", "message": "qr_code_base64 is required"})
		return
	}

	if req.QRCodeBase64 == "" {
		log.Printf("QR scan error: qr_code_base64 is empty for user %s", userID)
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request", "message": "qr_code_base64 cannot be empty"})
		return
	}

	log.Printf("QR scan: processing QR code for user %s, base64 length: %d", userID, len(req.QRCodeBase64))

	_, err := h.userService.GetOrCreateUser(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get or create user", "message": err.Error()})
		return
	}

	response, err := h.qrService.ScanQR(userID, req.QRCodeBase64)
	if err != nil {
		if err.Error() == "уже начислили" {
			c.JSON(http.StatusConflict, gin.H{"error": "already processed", "message": "уже начислили"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to scan QR", "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, response)
}

func getMapKeys(m map[string]interface{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}


