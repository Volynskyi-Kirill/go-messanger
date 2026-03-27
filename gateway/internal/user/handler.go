package user

import (
	"net/http"

	"github.com/StradaOne/messenger/gateway/internal/handlerutil"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) GetMe(c *gin.Context) {
	userID := handlerutil.GetUserID(c)

	user, err := h.service.GetProfile(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": user})
}

type UpdateProfileRequest struct {
	Name string `json:"name" binding:"required"`
}

func (h *Handler) UpdateProfile(c *gin.Context) {
	userID := handlerutil.GetUserID(c)

	var req UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := h.service.UpdateProfile(userID, req.Name)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": user})
}

func (h *Handler) Search(c *gin.Context) {
	name := c.Query("name")
	email := c.Query("email")

	if name == "" && email == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "name or email parameter required"})
		return
	}

	var users []*User
	var err error

	if name != "" {
		users, err = h.service.SearchByName(name)
	} else {
		users, err = h.service.SearchByEmail(email)
	}

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"users": users})
}
