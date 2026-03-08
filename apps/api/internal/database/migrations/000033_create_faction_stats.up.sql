CREATE TABLE faction_stats (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    faction_id UUID NOT NULL,
    total_members INTEGER NOT NULL DEFAULT 0,
    total_events INTEGER NOT NULL DEFAULT 0,
    total_points_awarded BIGINT NOT NULL DEFAULT 0,
    snapshot_date DATE NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_faction_stats_faction_id FOREIGN KEY (faction_id) REFERENCES factions(id) ON DELETE CASCADE,
    CONSTRAINT uq_faction_stats_faction_snapshot UNIQUE (faction_id, snapshot_date)
);

CREATE INDEX idx_faction_stats_faction_id ON faction_stats(faction_id);
CREATE INDEX idx_faction_stats_snapshot_date ON faction_stats(snapshot_date);
