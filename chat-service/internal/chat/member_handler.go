package chat

import (
	"chat-service/internal/handlerutil"
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type MemberHandler struct {
	service *MemberService
}

func NewMemberHandler(s *MemberService) *MemberHandler {
	return &MemberHandler{service: s}
}

func (h *MemberHandler) GetChatMembers(c *gin.Context) {
	chatID, err := uuid.Parse(c.Param("chat_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrMsgInvalidUuid})
		return
	}

	members, err := h.service.GetChatMembersByChatID(chatID)
	if err != nil {
		slog.Error("failed to get chat members",
			"err", err,
			"chat_id", chatID,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": ErrMsgInternalError})
		return
	}
	c.JSON(http.StatusOK, gin.H{"members": members})
}

func (h *MemberHandler) AddMember(c *gin.Context) {
	chatID, err := uuid.Parse(c.Param("chat_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrMsgInvalidUuid})
		return
	}

	var req AddMemberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	requesterID := handlerutil.GetUserID(c)

	input := &AddMemberToChatInput{
		ChatID: chatID,
		UserID: req.UserID,
	}

	members, err := h.service.AddMemberToChat(input, requesterID)
	if err != nil {
		if errors.Is(err, ErrAddMemberToDirectChat) ||
			errors.Is(err, ErrUserAlreadyChatMember) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if errors.Is(err, ErrRequesterNotFound) || errors.Is(err, ErrNotAdmin) {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		if errors.Is(err, ErrChatNotFound) {
			c.JSON(http.StatusNotFound, gin.H{})
			return
		}
		slog.Error("failed to add member to chat",
			"err", err,
			"chat_id", chatID,
			"user_id", req.UserID,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": ErrMsgInternalError})
		return
	}

	c.JSON(http.StatusOK, gin.H{"members": members})
}

func (h *MemberHandler) DeleteMember(c *gin.Context) {
	chatID, err := uuid.Parse(c.Param("chat_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrMsgInvalidUuid})
		return
	}

	userID, err := uuid.Parse(c.Param("user_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrMsgInvalidUuid})
		return
	}

	requesterID := handlerutil.GetUserID(c)

	err = h.service.DeleteMemberFromChat(chatID, userID, requesterID)
	if err != nil {
		if errors.Is(err, ErrDeletingChatCreator) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if errors.Is(err, ErrRequesterNotFound) || errors.Is(err, ErrNotAdmin) {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		if errors.Is(err, ErrChatNotFound) {
			c.JSON(http.StatusNotFound, gin.H{})
			return
		}
		slog.Error("failed to delete member from chat",
			"err", err,
			"chat_id", chatID,
			"user_id", userID,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": ErrMsgInternalError})
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *MemberHandler) Leave(c *gin.Context) {
	chatID, err := uuid.Parse(c.Param("chat_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrMsgInvalidUuid})
		return
	}

	userID := handlerutil.GetUserID(c)

	err = h.service.LeaveFromChat(chatID, userID)
	if err != nil {
		if errors.Is(err, ErrLeaveFromDirectChat) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if errors.Is(err, ErrChatNotFound) {
			c.JSON(http.StatusNotFound, gin.H{})
			return
		}
		slog.Error("failed to leave chat",
			"err", err,
			"chat_id", chatID,
			"user_id", userID,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": ErrMsgInternalError})
		return
	}

	c.Status(http.StatusNoContent)
}

func (h *MemberHandler) Promote(c *gin.Context) {
	chatID, err := uuid.Parse(c.Param("chat_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrMsgInvalidUuid})
		return
	}

	memberID, err := uuid.Parse(c.Param("user_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrMsgInvalidUuid})
		return
	}

	requesterID := handlerutil.GetUserID(c)

	member, err := h.service.PromoteToAdmin(chatID, memberID, requesterID)
	if err != nil {
		if errors.Is(err, ErrPromoteMemberOnlyGroupChat) ||
			errors.Is(err, ErrMemberAlreadyAdmin) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if errors.Is(err, ErrRequesterNotFound) || errors.Is(err, ErrNotAdmin) {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		if errors.Is(err, ErrChatNotFound) || errors.Is(err, ErrChatMemberNotFound) {
			c.JSON(http.StatusNotFound, gin.H{})
			return
		}
		slog.Error("failed to promote member",
			"err", err,
			"chat_id", chatID,
			"member_id", memberID,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": ErrMsgInternalError})
		return
	}

	c.JSON(http.StatusOK, gin.H{"member": member})
}

func (h *MemberHandler) IsMember(c *gin.Context) {
	chatID, err := uuid.Parse(c.Param("chat_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrMsgInvalidUuid})
		return
	}

	userID, err := uuid.Parse(c.Param("user_id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": ErrMsgInvalidUuid})
		return
	}

	isMember, err := h.service.IsChatMember(chatID, userID)
	if err != nil {
		if errors.Is(err, ErrChatNotFound) {
			c.JSON(http.StatusNotFound, gin.H{})
			return
		}

		slog.Error("failed to check chat membership",
			"err", err,
			"chat_id", chatID,
			"user_id", userID,
		)
		c.JSON(http.StatusInternalServerError, gin.H{"error": ErrMsgInternalError})
		return
	}

	if !isMember {
		c.JSON(http.StatusForbidden, gin.H{"error": ErrUserNotChatMember.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"is_member": true})
}
