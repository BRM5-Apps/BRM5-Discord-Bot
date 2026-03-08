CREATE TABLE faction_settings (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    faction_id UUID NOT NULL,
    key TEXT NOT NULL,
    value JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_faction_settings_faction_id FOREIGN KEY (faction_id) REFERENCES factions(id) ON DELETE CASCADE,
    CONSTRAINT uq_faction_settings_faction_key UNIQUE (faction_id, key)
);

CREATE INDEX idx_faction_settings_faction_id ON faction_settings(faction_id);
CREATE INDEX idx_faction_settings_key ON faction_settings(key);
