package chat

import (
	"chat-service/internal/handlerutil"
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
}

func NewHandler(s *Service) *Handler {
	return &Handler{service: s}
}

func (h *Handler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
		"db":     h.service.HealthStatus(),
	})
}

func (h *Handler) GetByID(c *gin.Context) {
	idStr := c.Param("chat_id")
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
		slog.Error("failed to get chat by id",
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
		slog.Error("failed to get chats by name",
			"err", err,
			"chat_name", name,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": ErrMsgInternalError})
		return
	}

	c.JSON(http.StatusOK, gin.H{"chats": chats})
}

func (h *Handler) SearchByUser(c *gin.Context) {
	userID := handlerutil.GetUserID(c)
	query := c.Query("q")

	chats, err := h.service.SearchByUser(userID, query)
	if err != nil {
		slog.Error("failed to get chats by user",
			"err", err,
			"user_id", userID,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": ErrMsgInternalError})
		return
	}

	c.JSON(http.StatusOK, gin.H{"chats": chats})
}

func (h *Handler) Create(c *gin.Context) {
	userID := handlerutil.GetUserID(c)

	var req CreateChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	input := createChatRequestToInput(&req, userID)
	chat, err := h.service.Create(input)
	if err != nil {
		var validationErr *ValidationError
		if errors.As(err, &validationErr) {
			c.JSON(http.StatusBadRequest, gin.H{"error": validationErr.Message})
			return
		}
		slog.Error("failed to create new chat",
			"err", err,
			"input", input,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": ErrMsgInternalError})
		return
	}

	c.JSON(http.StatusOK, gin.H{"chat": chat})
}

func (h *Handler) DeleteByID(c *gin.Context) {
	idStr := c.Param("chat_id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrMsgInvalidUuid})
		return
	}
	userID := handlerutil.GetUserID(c)

	err = h.service.DeleteByID(id, userID)
	if err != nil {
		slog.Error("failed to delete chat by id",
			"err", err,
			"chat_id", id,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": ErrMsgInternalError})
		return
	}
	c.JSON(http.StatusOK, gin.H{})
}

func (h *Handler) Read(c *gin.Context) {
	userID := handlerutil.GetUserID(c)

	idStr := c.Param("chat_id")
	chatID, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrMsgInvalidUuid})
		return
	}

	err = h.service.Read(c.Request.Context(), chatID, userID)
	if err != nil {
		slog.Error("failed to read chat by id",
			"err", err,
			"chat_id", chatID,
			"user_id", userID,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": ErrMsgInternalError})
		return
	}
	c.JSON(http.StatusOK, gin.H{})
}
