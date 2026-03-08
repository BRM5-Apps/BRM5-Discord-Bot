CREATE TABLE hub_stats (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    hub_id UUID NOT NULL,
    total_factions INTEGER NOT NULL DEFAULT 0,
    total_members INTEGER NOT NULL DEFAULT 0,
    snapshot_date DATE NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_hub_stats_hub_id FOREIGN KEY (hub_id) REFERENCES faction_hubs(id) ON DELETE CASCADE,
    CONSTRAINT uq_hub_stats_hub_snapshot UNIQUE (hub_id, snapshot_date)
);

CREATE INDEX idx_hub_stats_hub_id ON hub_stats(hub_id);
CREATE INDEX idx_hub_stats_snapshot_date ON hub_stats(snapshot_date);
