package response

import "github.com/faction-hub/api/internal/models"

type EventResponse struct {
	Event interface{} `json:"event"`
}

type EventsResponse struct {
	Events []models.Event `json:"events"`
}
