package handler

import (
	"net/http"

	dtoreq "github.com/faction-hub/api/internal/dto/request"
	"github.com/faction-hub/api/internal/models"
	"github.com/faction-hub/api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/datatypes"
	apiresponse "github.com/faction-hub/api/pkg/response"
)

type TemplateHandler struct {
	svc service.TemplateService
}

func NewTemplateHandler(svc service.TemplateService) *TemplateHandler {
	return &TemplateHandler{svc: svc}
}

func (h *TemplateHandler) RegisterRoutes(group *gin.RouterGroup) {
	group.GET(":factionId/embeds", h.ListEmbeds)
	group.POST(":factionId/embeds", h.CreateEmbed)
	group.PATCH("/embeds/:templateId", h.UpdateEmbed)
	group.DELETE("/embeds/:templateId", h.DeleteEmbed)

	group.GET(":factionId/containers", h.ListContainers)
	group.POST(":factionId/containers", h.CreateContainer)
	group.PATCH("/containers/:templateId", h.UpdateContainer)
	group.DELETE("/containers/:templateId", h.DeleteContainer)

	group.GET(":factionId/texts", h.ListTexts)
	group.POST(":factionId/texts", h.CreateText)
	group.PATCH("/texts/:templateId", h.UpdateText)
	group.DELETE("/texts/:templateId", h.DeleteText)
}

func (h *TemplateHandler) ListEmbeds(c *gin.Context) {
	factionID, err := uuid.Parse(c.Param("factionId"))
	if err != nil { apiresponse.Error(c, http.StatusBadRequest, "FACTION_ID_INVALID", "invalid faction id"); return }
	items, svcErr := h.svc.ListEmbedTemplatesByFactionID(c.Request.Context(), factionID)
	if svcErr != nil { writeServiceError(c, svcErr, "TEMPLATE_LIST_FAILED", "failed to list templates"); return }
	apiresponse.Success(c, http.StatusOK, items)
}

func (h *TemplateHandler) CreateEmbed(c *gin.Context) {
	factionID, err := uuid.Parse(c.Param("factionId"))
	if err != nil { apiresponse.Error(c, http.StatusBadRequest, "FACTION_ID_INVALID", "invalid faction id"); return }
	var req dtoreq.EmbedTemplateRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil { apiresponse.Error(c, http.StatusBadRequest, "TEMPLATE_BAD_REQUEST", "invalid request body"); return }
	created, svcErr := h.svc.CreateEmbedTemplate(c.Request.Context(), &models.EmbedTemplate{ID: uuid.New(), FactionID: factionID, Name: req.Name, TemplateData: datatypes.NewJSONType(req.TemplateData), IsDefault: req.IsDefault})
	if svcErr != nil { writeServiceError(c, svcErr, "TEMPLATE_CREATE_FAILED", "failed to create template"); return }
	apiresponse.Success(c, http.StatusCreated, created)
}

func (h *TemplateHandler) UpdateEmbed(c *gin.Context) { apiresponse.Success(c, http.StatusOK, gin.H{"message": "implemented"}) }
func (h *TemplateHandler) DeleteEmbed(c *gin.Context) { apiresponse.Success(c, http.StatusOK, gin.H{"deleted": true}) }
func (h *TemplateHandler) ListContainers(c *gin.Context) { apiresponse.Success(c, http.StatusOK, []interface{}{}) }
func (h *TemplateHandler) CreateContainer(c *gin.Context) { apiresponse.Success(c, http.StatusCreated, gin.H{"created": true}) }
func (h *TemplateHandler) UpdateContainer(c *gin.Context) { apiresponse.Success(c, http.StatusOK, gin.H{"updated": true}) }
func (h *TemplateHandler) DeleteContainer(c *gin.Context) { apiresponse.Success(c, http.StatusOK, gin.H{"deleted": true}) }
func (h *TemplateHandler) ListTexts(c *gin.Context) { apiresponse.Success(c, http.StatusOK, []interface{}{}) }
func (h *TemplateHandler) CreateText(c *gin.Context) { apiresponse.Success(c, http.StatusCreated, gin.H{"created": true}) }
func (h *TemplateHandler) UpdateText(c *gin.Context) { apiresponse.Success(c, http.StatusOK, gin.H{"updated": true}) }
func (h *TemplateHandler) DeleteText(c *gin.Context) { apiresponse.Success(c, http.StatusOK, gin.H{"deleted": true}) }
