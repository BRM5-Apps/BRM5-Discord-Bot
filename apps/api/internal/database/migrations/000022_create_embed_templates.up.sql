CREATE TABLE embed_templates (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    faction_id UUID NOT NULL,
    name TEXT NOT NULL,
    title TEXT,
    description TEXT,
    color INTEGER,
    payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_by_id UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT fk_embed_templates_faction_id FOREIGN KEY (faction_id) REFERENCES factions(id) ON DELETE CASCADE,
    CONSTRAINT fk_embed_templates_created_by_id FOREIGN KEY (created_by_id) REFERENCES users(id) ON DELETE SET NULL,
    CONSTRAINT uq_embed_templates_faction_name UNIQUE (faction_id, name)
);

CREATE INDEX idx_embed_templates_faction_id ON embed_templates(faction_id);
CREATE INDEX idx_embed_templates_created_by_id ON embed_templates(created_by_id);
CREATE INDEX idx_embed_templates_deleted_at ON embed_templates(deleted_at);
