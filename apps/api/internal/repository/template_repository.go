package repository

import (
	"context"

	"github.com/faction-hub/api/internal/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// TemplateRepository defines template data access methods
type TemplateRepository interface {
	// Embed Templates
	FindEmbedTemplateByID(ctx context.Context, id uuid.UUID) (*models.EmbedTemplate, error)
	ListEmbedTemplatesByFactionID(ctx context.Context, factionID uuid.UUID) ([]models.EmbedTemplate, error)
	CreateEmbedTemplate(ctx context.Context, template *models.EmbedTemplate) (*models.EmbedTemplate, error)
	UpdateEmbedTemplate(ctx context.Context, template *models.EmbedTemplate) (*models.EmbedTemplate, error)
	DeleteEmbedTemplate(ctx context.Context, id uuid.UUID) error
	FindDefaultEmbedTemplate(ctx context.Context, factionID uuid.UUID) (*models.EmbedTemplate, error)

	// Container Templates
	FindContainerTemplateByID(ctx context.Context, id uuid.UUID) (*models.ContainerTemplate, error)
	ListContainerTemplatesByFactionID(ctx context.Context, factionID uuid.UUID) ([]models.ContainerTemplate, error)
	CreateContainerTemplate(ctx context.Context, template *models.ContainerTemplate) (*models.ContainerTemplate, error)
	UpdateContainerTemplate(ctx context.Context, template *models.ContainerTemplate) (*models.ContainerTemplate, error)
	DeleteContainerTemplate(ctx context.Context, id uuid.UUID) error

	// Text Templates
	FindTextTemplateByID(ctx context.Context, id uuid.UUID) (*models.TextTemplate, error)
	ListTextTemplatesByFactionID(ctx context.Context, factionID uuid.UUID) ([]models.TextTemplate, error)
	CreateTextTemplate(ctx context.Context, template *models.TextTemplate) (*models.TextTemplate, error)
	UpdateTextTemplate(ctx context.Context, template *models.TextTemplate) (*models.TextTemplate, error)
	DeleteTextTemplate(ctx context.Context, id uuid.UUID) error
}

type templateRepository struct {
	db *gorm.DB
}

// NewTemplateRepository creates a new template repository
func NewTemplateRepository(db *gorm.DB) TemplateRepository {
	return &templateRepository{db: db}
}

// --- Embed Template Methods ---

func (r *templateRepository) FindEmbedTemplateByID(ctx context.Context, id uuid.UUID) (*models.EmbedTemplate, error) {
	var template models.EmbedTemplate
	if err := r.db.WithContext(ctx).Preload("Faction").Where("id = ?", id).First(&template).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &template, nil
}

func (r *templateRepository) ListEmbedTemplatesByFactionID(ctx context.Context, factionID uuid.UUID) ([]models.EmbedTemplate, error) {
	var templates []models.EmbedTemplate
	if err := r.db.WithContext(ctx).Preload("Faction").Where("faction_id = ?", factionID).Find(&templates).Error; err != nil {
		return nil, err
	}
	return templates, nil
}

func (r *templateRepository) CreateEmbedTemplate(ctx context.Context, template *models.EmbedTemplate) (*models.EmbedTemplate, error) {
	if err := r.db.WithContext(ctx).Create(template).Error; err != nil {
		return nil, err
	}
	return template, nil
}

func (r *templateRepository) UpdateEmbedTemplate(ctx context.Context, template *models.EmbedTemplate) (*models.EmbedTemplate, error) {
	if err := r.db.WithContext(ctx).Save(template).Error; err != nil {
		return nil, err
	}
	return template, nil
}

func (r *templateRepository) DeleteEmbedTemplate(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.EmbedTemplate{}, "id = ?", id).Error
}

func (r *templateRepository) FindDefaultEmbedTemplate(ctx context.Context, factionID uuid.UUID) (*models.EmbedTemplate, error) {
	var template models.EmbedTemplate
	if err := r.db.WithContext(ctx).Preload("Faction").Where("faction_id = ? AND is_default = true", factionID).First(&template).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &template, nil
}

// --- Container Template Methods ---

func (r *templateRepository) FindContainerTemplateByID(ctx context.Context, id uuid.UUID) (*models.ContainerTemplate, error) {
	var template models.ContainerTemplate
	if err := r.db.WithContext(ctx).Preload("Faction").Where("id = ?", id).First(&template).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &template, nil
}

func (r *templateRepository) ListContainerTemplatesByFactionID(ctx context.Context, factionID uuid.UUID) ([]models.ContainerTemplate, error) {
	var templates []models.ContainerTemplate
	if err := r.db.WithContext(ctx).Preload("Faction").Where("faction_id = ?", factionID).Find(&templates).Error; err != nil {
		return nil, err
	}
	return templates, nil
}

func (r *templateRepository) CreateContainerTemplate(ctx context.Context, template *models.ContainerTemplate) (*models.ContainerTemplate, error) {
	if err := r.db.WithContext(ctx).Create(template).Error; err != nil {
		return nil, err
	}
	return template, nil
}

func (r *templateRepository) UpdateContainerTemplate(ctx context.Context, template *models.ContainerTemplate) (*models.ContainerTemplate, error) {
	if err := r.db.WithContext(ctx).Save(template).Error; err != nil {
		return nil, err
	}
	return template, nil
}

func (r *templateRepository) DeleteContainerTemplate(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.ContainerTemplate{}, "id = ?", id).Error
}

// --- Text Template Methods ---

func (r *templateRepository) FindTextTemplateByID(ctx context.Context, id uuid.UUID) (*models.TextTemplate, error) {
	var template models.TextTemplate
	if err := r.db.WithContext(ctx).Preload("Faction").Where("id = ?", id).First(&template).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &template, nil
}

func (r *templateRepository) ListTextTemplatesByFactionID(ctx context.Context, factionID uuid.UUID) ([]models.TextTemplate, error) {
	var templates []models.TextTemplate
	if err := r.db.WithContext(ctx).Preload("Faction").Where("faction_id = ?", factionID).Find(&templates).Error; err != nil {
		return nil, err
	}
	return templates, nil
}

func (r *templateRepository) CreateTextTemplate(ctx context.Context, template *models.TextTemplate) (*models.TextTemplate, error) {
	if err := r.db.WithContext(ctx).Create(template).Error; err != nil {
		return nil, err
	}
	return template, nil
}

func (r *templateRepository) UpdateTextTemplate(ctx context.Context, template *models.TextTemplate) (*models.TextTemplate, error) {
	if err := r.db.WithContext(ctx).Save(template).Error; err != nil {
		return nil, err
	}
	return template, nil
}

func (r *templateRepository) DeleteTextTemplate(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.TextTemplate{}, "id = ?", id).Error
}
