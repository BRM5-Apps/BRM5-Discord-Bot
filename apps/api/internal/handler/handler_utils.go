package handler

import (
	"net/http"

	"github.com/faction-hub/api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	apiresponse "github.com/faction-hub/api/pkg/response"
)

func writeServiceError(c *gin.Context, err error, fallbackCode, fallbackMessage string) {
	if err == nil {
		return
	}
	if appErr, ok := err.(*service.AppError); ok {
		apiresponse.Error(c, appErr.HTTPStatus, appErr.Code, appErr.Message)
		return
	}
	apiresponse.Error(c, http.StatusInternalServerError, fallbackCode, fallbackMessage)
}

func userIDFromContext(c *gin.Context) (uuid.UUID, error) {
	val, exists := c.Get("user_id")
	if !exists {
		return uuid.Nil, service.Forbidden("AUTH_USER_MISSING", "authenticated user is missing from context")
	}
	str, ok := val.(string)
	if !ok || str == "" {
		return uuid.Nil, service.BadRequest("AUTH_USER_INVALID", "invalid user_id in context")
	}
	id, err := uuid.Parse(str)
	if err != nil {
		return uuid.Nil, service.BadRequest("AUTH_USER_INVALID", "invalid user_id format")
	}
	return id, nil
}
