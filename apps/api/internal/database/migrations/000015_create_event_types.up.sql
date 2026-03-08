CREATE TABLE event_types (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    faction_id UUID NOT NULL,
    name TEXT NOT NULL,
    default_points INTEGER NOT NULL DEFAULT 0,
    color TEXT,
    icon TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_event_types_faction_id FOREIGN KEY (faction_id) REFERENCES factions(id) ON DELETE CASCADE,
    CONSTRAINT uq_event_types_faction_name UNIQUE (faction_id, name)
);

CREATE INDEX idx_event_types_faction_id ON event_types(faction_id);
