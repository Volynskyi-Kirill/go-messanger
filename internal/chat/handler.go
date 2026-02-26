package chat

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const (
	ErrMsgInvalidUuid   = "invalid uuid format"
	ErrMsgInternalError = "internal error"
)

type Handler struct {
	service *Service
	logger  *slog.Logger
}

func NewHandler(s *Service, l *slog.Logger) *Handler {
	return &Handler{service: s, logger: l}
}

func (h *Handler) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrMsgInvalidUuid})
		return
	}

	chat, err := h.service.GetByID(id)
	if err != nil {
		if errors.Is(err, ErrChatNotFound) {
			c.JSON(http.StatusNotFound, gin.H{})
			return
		}
		h.logger.Error("failed to get chat by id",
			"err", err,
			"chat_id", id,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": ErrMsgInternalError})
		return
	}

	c.JSON(http.StatusOK, gin.H{"chat": chat})
}

func (h *Handler) GetByName(c *gin.Context) {
	name := c.Param("name")
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "chat name is required"})
		return
	}

	chats, err := h.service.GetByName(name)
	if err != nil {
		h.logger.Error("failed to get chats by name",
			"err", err,
			"chat_name", name,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": ErrMsgInternalError})
		return
	}

	c.JSON(http.StatusOK, gin.H{"chats": chats})
}

func (h *Handler) Create(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req CreateChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	input := createChatRequestToInput(&req, userID.(uuid.UUID))
	chat, err := h.service.Create(input)
	if err != nil {
		h.logger.Error("failed to create new chat",
			"err", err,
			"input", input,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": ErrMsgInternalError})
		return
	}

	c.JSON(http.StatusOK, gin.H{"chat": chat})
}

func (h *Handler) DeleteByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrMsgInvalidUuid})
		return
	}

	err = h.service.DeleteByID(id)
	if err != nil {
		h.logger.Error("failed to delete chat by id",
			"err", err,
			"chat_id", id,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": ErrMsgInternalError})
		return
	}
	c.JSON(http.StatusOK, gin.H{})
}
