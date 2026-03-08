CREATE TABLE text_templates (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    faction_id UUID NOT NULL,
    name TEXT NOT NULL,
    content TEXT NOT NULL,
    variables JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_by_id UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT fk_text_templates_faction_id FOREIGN KEY (faction_id) REFERENCES factions(id) ON DELETE CASCADE,
    CONSTRAINT fk_text_templates_created_by_id FOREIGN KEY (created_by_id) REFERENCES users(id) ON DELETE SET NULL,
    CONSTRAINT uq_text_templates_faction_name UNIQUE (faction_id, name)
);

CREATE INDEX idx_text_templates_faction_id ON text_templates(faction_id);
CREATE INDEX idx_text_templates_created_by_id ON text_templates(created_by_id);
CREATE INDEX idx_text_templates_deleted_at ON text_templates(deleted_at);
