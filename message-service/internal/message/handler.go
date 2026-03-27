package message

import (
	"message-service/internal/handlerutil"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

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

	input := createMessageToInput(&req, userID)

	message, err := h.service.Create(c.Request.Context(), input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": message})
}

func (h *Handler) Update(c *gin.Context) {
	userID := handlerutil.GetUserID(c)

	id := c.Param("id")
	messageID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrInvalidUUIDFormatMessage})
		return
	}

	var req UpdateRequest
	if err = c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	input := updateMessageToInput(&req, userID, messageID)

	message, err := h.service.Update(input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": message})
}

func (h *Handler) Delete(c *gin.Context) {
	userID := handlerutil.GetUserID(c)

	id := c.Param("id")
	messageID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrInvalidUUIDFormatMessage})
		return
	}

	err = h.service.Delete(userID, messageID)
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

	createdAt := c.DefaultQuery("created_at", "")

	messages, err := h.service.GetByChatID(chatID, normalizeTimeQuery(createdAt))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"count": len(messages), "messages": messages})
}

func (h *Handler) Search(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var req SearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	input := searchMessageToInput(&req, userID.(uuid.UUID))

	createdAt := c.DefaultQuery("created_at", "")

	messages, err := h.service.Search(input, normalizeTimeQuery(createdAt))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"count": len(messages), "messages": messages})
}
