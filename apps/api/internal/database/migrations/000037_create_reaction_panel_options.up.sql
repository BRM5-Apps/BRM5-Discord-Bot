CREATE TABLE reaction_panel_options (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    panel_id UUID NOT NULL,
    emoji TEXT NOT NULL,
    role_id TEXT NOT NULL,
    label TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_reaction_panel_options_panel_id FOREIGN KEY (panel_id) REFERENCES reaction_panels(id) ON DELETE CASCADE,
    CONSTRAINT uq_reaction_panel_options_panel_emoji UNIQUE (panel_id, emoji)
);

CREATE INDEX idx_reaction_panel_options_panel_id ON reaction_panel_options(panel_id);
