package response

import "github.com/gin-gonic/gin"

type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type Envelope struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   *APIError   `json:"error,omitempty"`
}

func Success(c *gin.Context, statusCode int, data interface{}) {
	c.JSON(statusCode, Envelope{
		Success: true,
		Data:    data,
	})
}

func Error(c *gin.Context, statusCode int, code string, message string) {
	c.JSON(statusCode, Envelope{
		Success: false,
		Error: &APIError{
			Code:    code,
			Message: message,
		},
	})
}

// PaginatedEnvelope wraps a paginated API response
type PaginatedEnvelope struct {
	Success    bool        `json:"success"`
	Data       interface{} `json:"data,omitempty"`
	Pagination interface{} `json:"pagination,omitempty"`
	Error      *APIError   `json:"error,omitempty"`
}

// SuccessWithPagination returns a paginated success response
func SuccessWithPagination(c *gin.Context, statusCode int, data interface{}, pagination interface{}) {
	c.JSON(statusCode, PaginatedEnvelope{
		Success:    true,
		Data:       data,
		Pagination: pagination,
	})
}
