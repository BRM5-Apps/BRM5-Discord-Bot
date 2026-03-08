package service

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/faction-hub/api/internal/models"
	"github.com/faction-hub/api/internal/repository"
	"github.com/google/uuid"
)

// TemplateService contains template business logic and validation.
type TemplateService interface {
	CreateEmbedTemplate(ctx context.Context, template *models.EmbedTemplate) (*models.EmbedTemplate, error)
	UpdateEmbedTemplate(ctx context.Context, template *models.EmbedTemplate) (*models.EmbedTemplate, error)
	DeleteEmbedTemplate(ctx context.Context, id uuid.UUID) error
	ListEmbedTemplatesByFactionID(ctx context.Context, factionID uuid.UUID) ([]models.EmbedTemplate, error)

	CreateContainerTemplate(ctx context.Context, template *models.ContainerTemplate) (*models.ContainerTemplate, error)
	UpdateContainerTemplate(ctx context.Context, template *models.ContainerTemplate) (*models.ContainerTemplate, error)
	DeleteContainerTemplate(ctx context.Context, id uuid.UUID) error
	ListContainerTemplatesByFactionID(ctx context.Context, factionID uuid.UUID) ([]models.ContainerTemplate, error)

	CreateTextTemplate(ctx context.Context, template *models.TextTemplate) (*models.TextTemplate, error)
	UpdateTextTemplate(ctx context.Context, template *models.TextTemplate) (*models.TextTemplate, error)
	DeleteTextTemplate(ctx context.Context, id uuid.UUID) error
	ListTextTemplatesByFactionID(ctx context.Context, factionID uuid.UUID) ([]models.TextTemplate, error)

	ValidateEmbedData(data map[string]interface{}) error
	ValidateContainerData(data map[string]interface{}) error
	RenderTextTemplate(ctx context.Context, templateID uuid.UUID, variables map[string]string) (string, error)
}

type templateService struct {
	templateRepo repository.TemplateRepository
}

func NewTemplateService(templateRepo repository.TemplateRepository) TemplateService {
	return &templateService{templateRepo: templateRepo}
}

func (s *templateService) CreateEmbedTemplate(ctx context.Context, template *models.EmbedTemplate) (*models.EmbedTemplate, error) {
	if template == nil {
		return nil, BadRequest("TEMPLATE_REQUIRED", "template is required")
	}
	if err := s.validateJSONPayload(template.TemplateData); err != nil {
		return nil, err
	}
	created, err := s.templateRepo.CreateEmbedTemplate(ctx, template)
	if err != nil {
		return nil, Internal("EMBED_TEMPLATE_CREATE_FAILED", fmt.Sprintf("create embed template: %v", err))
	}
	return created, nil
}

func (s *templateService) UpdateEmbedTemplate(ctx context.Context, template *models.EmbedTemplate) (*models.EmbedTemplate, error) {
	if template == nil {
		return nil, BadRequest("TEMPLATE_REQUIRED", "template is required")
	}
	if err := s.validateJSONPayload(template.TemplateData); err != nil {
		return nil, err
	}
	updated, err := s.templateRepo.UpdateEmbedTemplate(ctx, template)
	if err != nil {
		return nil, Internal("EMBED_TEMPLATE_UPDATE_FAILED", fmt.Sprintf("update embed template: %v", err))
	}
	return updated, nil
}

func (s *templateService) DeleteEmbedTemplate(ctx context.Context, id uuid.UUID) error {
	if err := s.templateRepo.DeleteEmbedTemplate(ctx, id); err != nil {
		return Internal("EMBED_TEMPLATE_DELETE_FAILED", fmt.Sprintf("delete embed template: %v", err))
	}
	return nil
}

func (s *templateService) ListEmbedTemplatesByFactionID(ctx context.Context, factionID uuid.UUID) ([]models.EmbedTemplate, error) {
	templates, err := s.templateRepo.ListEmbedTemplatesByFactionID(ctx, factionID)
	if err != nil {
		return nil, Internal("EMBED_TEMPLATE_LIST_FAILED", fmt.Sprintf("list embed templates: %v", err))
	}
	return templates, nil
}

func (s *templateService) CreateContainerTemplate(ctx context.Context, template *models.ContainerTemplate) (*models.ContainerTemplate, error) {
	if template == nil {
		return nil, BadRequest("TEMPLATE_REQUIRED", "template is required")
	}
	if err := s.validateJSONPayload(template.TemplateData); err != nil {
		return nil, err
	}
	created, err := s.templateRepo.CreateContainerTemplate(ctx, template)
	if err != nil {
		return nil, Internal("CONTAINER_TEMPLATE_CREATE_FAILED", fmt.Sprintf("create container template: %v", err))
	}
	return created, nil
}

func (s *templateService) UpdateContainerTemplate(ctx context.Context, template *models.ContainerTemplate) (*models.ContainerTemplate, error) {
	if template == nil {
		return nil, BadRequest("TEMPLATE_REQUIRED", "template is required")
	}
	if err := s.validateJSONPayload(template.TemplateData); err != nil {
		return nil, err
	}
	updated, err := s.templateRepo.UpdateContainerTemplate(ctx, template)
	if err != nil {
		return nil, Internal("CONTAINER_TEMPLATE_UPDATE_FAILED", fmt.Sprintf("update container template: %v", err))
	}
	return updated, nil
}

func (s *templateService) DeleteContainerTemplate(ctx context.Context, id uuid.UUID) error {
	if err := s.templateRepo.DeleteContainerTemplate(ctx, id); err != nil {
		return Internal("CONTAINER_TEMPLATE_DELETE_FAILED", fmt.Sprintf("delete container template: %v", err))
	}
	return nil
}

func (s *templateService) ListContainerTemplatesByFactionID(ctx context.Context, factionID uuid.UUID) ([]models.ContainerTemplate, error) {
	templates, err := s.templateRepo.ListContainerTemplatesByFactionID(ctx, factionID)
	if err != nil {
		return nil, Internal("CONTAINER_TEMPLATE_LIST_FAILED", fmt.Sprintf("list container templates: %v", err))
	}
	return templates, nil
}

func (s *templateService) CreateTextTemplate(ctx context.Context, template *models.TextTemplate) (*models.TextTemplate, error) {
	if template == nil {
		return nil, BadRequest("TEMPLATE_REQUIRED", "template is required")
	}
	created, err := s.templateRepo.CreateTextTemplate(ctx, template)
	if err != nil {
		return nil, Internal("TEXT_TEMPLATE_CREATE_FAILED", fmt.Sprintf("create text template: %v", err))
	}
	return created, nil
}

func (s *templateService) UpdateTextTemplate(ctx context.Context, template *models.TextTemplate) (*models.TextTemplate, error) {
	if template == nil {
		return nil, BadRequest("TEMPLATE_REQUIRED", "template is required")
	}
	updated, err := s.templateRepo.UpdateTextTemplate(ctx, template)
	if err != nil {
		return nil, Internal("TEXT_TEMPLATE_UPDATE_FAILED", fmt.Sprintf("update text template: %v", err))
	}
	return updated, nil
}

func (s *templateService) DeleteTextTemplate(ctx context.Context, id uuid.UUID) error {
	if err := s.templateRepo.DeleteTextTemplate(ctx, id); err != nil {
		return Internal("TEXT_TEMPLATE_DELETE_FAILED", fmt.Sprintf("delete text template: %v", err))
	}
	return nil
}

func (s *templateService) ListTextTemplatesByFactionID(ctx context.Context, factionID uuid.UUID) ([]models.TextTemplate, error) {
	templates, err := s.templateRepo.ListTextTemplatesByFactionID(ctx, factionID)
	if err != nil {
		return nil, Internal("TEXT_TEMPLATE_LIST_FAILED", fmt.Sprintf("list text templates: %v", err))
	}
	return templates, nil
}

func (s *templateService) ValidateEmbedData(payload map[string]interface{}) error {
	if payload == nil {
		return BadRequest("EMBED_TEMPLATE_INVALID", "embed payload is required")
	}
	if title, ok := payload["title"]; ok {
		if str, valid := title.(string); !valid || strings.TrimSpace(str) == "" {
			return BadRequest("EMBED_TITLE_INVALID", "embed title must be a non-empty string")
		}
	}
	if fields, ok := payload["fields"]; ok {
		if _, valid := fields.([]interface{}); !valid {
			return BadRequest("EMBED_FIELDS_INVALID", "embed fields must be an array")
		}
	}
	return nil
}

func (s *templateService) ValidateContainerData(payload map[string]interface{}) error {
	if payload == nil {
		return BadRequest("CONTAINER_TEMPLATE_INVALID", "container payload is required")
	}
	components, ok := payload["components"]
	if !ok {
		return BadRequest("CONTAINER_COMPONENTS_REQUIRED", "container components are required")
	}
	if _, valid := components.([]interface{}); !valid {
		return BadRequest("CONTAINER_COMPONENTS_INVALID", "components must be an array")
	}
	return nil
}

func (s *templateService) RenderTextTemplate(ctx context.Context, templateID uuid.UUID, variables map[string]string) (string, error) {
	tpl, err := s.templateRepo.FindTextTemplateByID(ctx, templateID)
	if err != nil {
		return "", Internal("TEXT_TEMPLATE_GET_FAILED", fmt.Sprintf("get text template: %v", err))
	}
	if tpl == nil {
		return "", NotFound("TEXT_TEMPLATE_NOT_FOUND", "text template not found")
	}

	rendered := tpl.Content
	for key, val := range variables {
		rendered = strings.ReplaceAll(rendered, "{{"+key+"}}", val)
	}

	pattern := regexp.MustCompile(`\{\{[^}]+\}\}`)
	if pattern.MatchString(rendered) {
		return "", BadRequest("TEXT_TEMPLATE_VARIABLES_MISSING", "not all placeholders were provided")
	}

	return rendered, nil
}

func (s *templateService) validateJSONPayload(data interface{}) error {
	if data == nil {
		return BadRequest("TEMPLATE_DATA_REQUIRED", "template_data is required")
	}
	if _, err := json.Marshal(data); err != nil {
		return BadRequest("TEMPLATE_DATA_INVALID", "template_data must be valid json")
	}
	return nil
}
