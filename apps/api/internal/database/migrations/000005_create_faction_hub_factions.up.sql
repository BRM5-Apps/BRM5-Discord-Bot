CREATE TABLE faction_hub_factions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    hub_id UUID NOT NULL,
    faction_id UUID NOT NULL,
    joined_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_faction_hub_factions_hub_id FOREIGN KEY (hub_id) REFERENCES faction_hubs(id) ON DELETE CASCADE,
    CONSTRAINT fk_faction_hub_factions_faction_id FOREIGN KEY (faction_id) REFERENCES factions(id) ON DELETE CASCADE,
    CONSTRAINT uq_faction_hub_factions_pair UNIQUE (hub_id, faction_id)
);

CREATE INDEX idx_faction_hub_factions_hub_id ON faction_hub_factions(hub_id);
CREATE INDEX idx_faction_hub_factions_faction_id ON faction_hub_factions(faction_id);
