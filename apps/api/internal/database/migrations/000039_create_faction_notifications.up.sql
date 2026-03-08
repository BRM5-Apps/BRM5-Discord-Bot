CREATE TABLE faction_notifications (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    faction_id UUID NOT NULL,
    type TEXT NOT NULL,
    channel_id TEXT,
    config JSONB NOT NULL DEFAULT '{}'::jsonb,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_faction_notifications_faction_id FOREIGN KEY (faction_id) REFERENCES factions(id) ON DELETE CASCADE,
    CONSTRAINT uq_faction_notifications_faction_type UNIQUE (faction_id, type)
);

CREATE INDEX idx_faction_notifications_faction_id ON faction_notifications(faction_id);
CREATE INDEX idx_faction_notifications_type ON faction_notifications(type);
