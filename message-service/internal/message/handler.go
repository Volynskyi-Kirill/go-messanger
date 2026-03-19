package message

import (
	"message-service/internal/handlerutil"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const ErrInvalidUUIDFormatMessage = "invalid uuid format"

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Create(c *gin.Context) {
	userID := handlerutil.GetUserID(c)

	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	input := messageToInput(&req, userID)

	message, err := h.service.Create(c.Request.Context(), input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": message})
}

func (h *Handler) Delete(c *gin.Context) {
	id := c.Param("id")
	messageID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrInvalidUUIDFormatMessage})
		return
	}

	err = h.service.Delete(messageID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":      id,
		"message": "deleted",
	})
}

func (h *Handler) GetByChatID(c *gin.Context) {
	id := c.Param("chat_id")
	chatID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrInvalidUUIDFormatMessage})
		return
	}

	messages, err := h.service.GetByChatID(chatID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"messages": messages})

}
