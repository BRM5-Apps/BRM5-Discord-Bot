package handler

import (
    "net/http"

    dtoreq "github.com/faction-hub/api/internal/dto/request"
    dtoresp "github.com/faction-hub/api/internal/dto/response"
    "github.com/faction-hub/api/internal/service"
    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
    apiresponse "github.com/faction-hub/api/pkg/response"
)

type UserHandler struct {
    userService service.UserService
}

func NewUserHandler(userService service.UserService) *UserHandler {
    return &UserHandler{userService: userService}
}

func (h *UserHandler) RegisterRoutes(group *gin.RouterGroup) {
    group.GET(":userId", h.GetUser)
    group.PATCH(":userId", h.UpdateUser)
}

// GetUser godoc
// @Summary Get user profile
// @Tags users
// @Produce json
// @Param userId path string true "User ID"
// @Success 200 {object} response.Envelope
// @Router /api/v1/users/{userId} [get]
func (h *UserHandler) GetUser(c *gin.Context) {
    userID, err := uuid.Parse(c.Param("userId"))
    if err != nil {
        apiresponse.Error(c, http.StatusBadRequest, "USER_ID_INVALID", "invalid user id")
        return
    }

    user, svcErr := h.userService.GetUser(c.Request.Context(), userID)
    if svcErr != nil {
        writeServiceError(c, svcErr, "USER_GET_FAILED", "failed to get user")
        return
    }

    apiresponse.Success(c, http.StatusOK, dtoresp.UserResponse{User: user})
}

// UpdateUser godoc
// @Summary Update user profile
// @Tags users
// @Accept json
// @Produce json
// @Param userId path string true "User ID"
// @Param body body request.UpdateUserRequest true "Update user request"
// @Success 200 {object} response.Envelope
// @Router /api/v1/users/{userId} [patch]
func (h *UserHandler) UpdateUser(c *gin.Context) {
    userID, err := uuid.Parse(c.Param("userId"))
    if err != nil {
        apiresponse.Error(c, http.StatusBadRequest, "USER_ID_INVALID", "invalid user id")
        return
    }

    var req dtoreq.UpdateUserRequest
    if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
        apiresponse.Error(c, http.StatusBadRequest, "USER_BAD_REQUEST", "invalid request body")
        return
    }

    updated, svcErr := h.userService.UpdateUser(c.Request.Context(), userID, service.UpdateUserInput{
        Username:  req.Username,
        AvatarURL: req.AvatarURL,
    })
    if svcErr != nil {
        writeServiceError(c, svcErr, "USER_UPDATE_FAILED", "failed to update user")
        return
    }

    apiresponse.Success(c, http.StatusOK, dtoresp.UserResponse{User: updated})
}
