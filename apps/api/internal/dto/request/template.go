package request

type EmbedTemplateRequest struct {
	Name         string                 `json:"name" validate:"required,min=2,max=255"`
	TemplateData map[string]interface{} `json:"template_data" validate:"required"`
	IsDefault    bool                   `json:"is_default"`
}

type ContainerTemplateRequest struct {
	Name         string                 `json:"name" validate:"required,min=2,max=255"`
	TemplateData map[string]interface{} `json:"template_data" validate:"required"`
}

type TextTemplateRequest struct {
	Name      string   `json:"name" validate:"required,min=2,max=255"`
	Content   string   `json:"content" validate:"required"`
	Variables []string `json:"variables"`
}
