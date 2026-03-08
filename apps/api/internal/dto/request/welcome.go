package request

type UpdateWelcomeConfigRequest struct {
	Enabled         bool    `json:"enabled"`
	ChannelID       string  `json:"channel_id"`
	EmbedTemplateID *string `json:"embed_template_id"`
	MessageText     string  `json:"message_text"`
	AssignRankID    *string `json:"assign_rank_id"`
}
