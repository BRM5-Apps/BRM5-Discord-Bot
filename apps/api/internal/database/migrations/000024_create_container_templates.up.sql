CREATE TABLE container_templates (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    faction_id UUID NOT NULL,
    name TEXT NOT NULL,
    layout JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_by_id UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT fk_container_templates_faction_id FOREIGN KEY (faction_id) REFERENCES factions(id) ON DELETE CASCADE,
    CONSTRAINT fk_container_templates_created_by_id FOREIGN KEY (created_by_id) REFERENCES users(id) ON DELETE SET NULL,
    CONSTRAINT uq_container_templates_faction_name UNIQUE (faction_id, name)
);

CREATE INDEX idx_container_templates_faction_id ON container_templates(faction_id);
CREATE INDEX idx_container_templates_created_by_id ON container_templates(created_by_id);
CREATE INDEX idx_container_templates_deleted_at ON container_templates(deleted_at);
