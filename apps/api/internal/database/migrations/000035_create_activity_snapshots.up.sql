CREATE TABLE activity_snapshots (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    faction_id UUID NOT NULL,
    user_id UUID,
    period_start TIMESTAMPTZ NOT NULL,
    period_end TIMESTAMPTZ NOT NULL,
    metrics JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_activity_snapshots_faction_id FOREIGN KEY (faction_id) REFERENCES factions(id) ON DELETE CASCADE,
    CONSTRAINT fk_activity_snapshots_user_id FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE SET NULL
);

CREATE INDEX idx_activity_snapshots_faction_id ON activity_snapshots(faction_id);
CREATE INDEX idx_activity_snapshots_user_id ON activity_snapshots(user_id);
CREATE INDEX idx_activity_snapshots_period_start ON activity_snapshots(period_start);
