CREATE TABLE reaction_panels (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    faction_id UUID NOT NULL,
    channel_id TEXT NOT NULL,
    message_id TEXT,
    title TEXT,
    created_by_id UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT fk_reaction_panels_faction_id FOREIGN KEY (faction_id) REFERENCES factions(id) ON DELETE CASCADE,
    CONSTRAINT fk_reaction_panels_created_by_id FOREIGN KEY (created_by_id) REFERENCES users(id) ON DELETE SET NULL
);

CREATE INDEX idx_reaction_panels_faction_id ON reaction_panels(faction_id);
CREATE INDEX idx_reaction_panels_created_by_id ON reaction_panels(created_by_id);
CREATE INDEX idx_reaction_panels_deleted_at ON reaction_panels(deleted_at);
