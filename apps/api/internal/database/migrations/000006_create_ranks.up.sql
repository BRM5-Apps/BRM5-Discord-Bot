CREATE TABLE ranks (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    faction_id UUID,
    hub_id UUID,
    name TEXT NOT NULL,
    level INTEGER NOT NULL,
    color TEXT,
    icon_url TEXT,
    is_default BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT fk_ranks_faction_id FOREIGN KEY (faction_id) REFERENCES factions(id) ON DELETE CASCADE,
    CONSTRAINT fk_ranks_hub_id FOREIGN KEY (hub_id) REFERENCES faction_hubs(id) ON DELETE CASCADE,
    CONSTRAINT chk_ranks_scope CHECK ((faction_id IS NOT NULL) <> (hub_id IS NOT NULL))
);

CREATE INDEX idx_ranks_faction_id ON ranks(faction_id);
CREATE INDEX idx_ranks_hub_id ON ranks(hub_id);
CREATE INDEX idx_ranks_level ON ranks(level);
CREATE INDEX idx_ranks_deleted_at ON ranks(deleted_at);
CREATE UNIQUE INDEX idx_ranks_faction_level_unique ON ranks(faction_id, level) WHERE faction_id IS NOT NULL;
CREATE UNIQUE INDEX idx_ranks_hub_level_unique ON ranks(hub_id, level) WHERE hub_id IS NOT NULL;
