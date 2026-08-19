package message

import (
	"log/slog"
	"message-service/internal/handlerutil"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
		"db":     h.service.HealthStatus(),
	})
}

func (h *Handler) Create(c *gin.Context) {
	userID := handlerutil.GetUserID(c)
	authHeader := c.GetHeader("X-User-ID")
	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	input := createMessageToInput(&req, userID)

	message, err := h.service.Create(c.Request.Context(), input, authHeader)
	if err != nil {
		if status, messageText, mapped := mapCreateError(err); mapped {
			c.JSON(status, gin.H{"error": messageText})
			return
		}

		slog.Error("failed to create message",
			"err", err,
			"chat_id", input.ChatID,
			"user_id", input.UserID,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": ErrMsgInternalError})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": message})
}

func (h *Handler) Update(c *gin.Context) {
	userID := handlerutil.GetUserID(c)

	id := c.Param("id")
	messageID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrMsgInvalidUUID})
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
		if status, messageText, mapped := mapUpdateError(err); mapped {
			c.JSON(status, gin.H{"error": messageText})
			return
		}

		slog.Error("failed to update message",
			"err", err,
			"message_id", messageID,
			"user_id", userID,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": ErrMsgInternalError})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": message})
}

func (h *Handler) Delete(c *gin.Context) {
	userID := handlerutil.GetUserID(c)

	id := c.Param("id")
	messageID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrMsgInvalidUUID})
		return
	}

	err = h.service.Delete(userID, messageID)
	if err != nil {
		if status, messageText, mapped := mapDeleteError(err); mapped {
			c.JSON(status, gin.H{"error": messageText})
			return
		}

		slog.Error("failed to delete message",
			"err", err,
			"message_id", messageID,
			"user_id", userID,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": ErrMsgInternalError})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"id":      id,
		"message": "deleted",
	})
}

func (h *Handler) GetByChatID(c *gin.Context) {
	userID := handlerutil.GetUserID(c)

	id := c.Param("chat_id")
	chatID, err := uuid.Parse(id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrMsgInvalidUUID})
		return
	}

	createdAt := c.DefaultQuery("created_at", "")
	authHeader := c.GetHeader("X-User-ID")
	limitStr := c.DefaultQuery("limit", "50")
	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "limit must be valid value!"})
		return
	}

	messages, nextCursor, err := h.service.GetByChatID(c.Request.Context(), chatID, userID, authHeader, normalizeTimeQuery(createdAt), limit)
	if err != nil {
		if status, messageText, mapped := mapGetByChatIDError(err); mapped {
			c.JSON(status, gin.H{"error": messageText})
			return
		}

		slog.Error("failed to get messages by chat id",
			"err", err,
			"chat_id", chatID,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": ErrMsgInternalError})
		return
	}

	c.JSON(http.StatusOK, gin.H{"count": len(messages), "cursor": nextCursor, "messages": messages})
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
		if status, messageText, mapped := mapSearchError(err); mapped {
			c.JSON(status, gin.H{"error": messageText})
			return
		}

		slog.Error("failed to search messages",
			"err", err,
			"user_id", input.UserID,
			"query", input.Query,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": ErrMsgInternalError})
		return
	}

	c.JSON(http.StatusOK, gin.H{"count": len(messages), "messages": messages})
}
