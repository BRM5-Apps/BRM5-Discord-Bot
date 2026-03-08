CREATE TABLE rank_history (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    faction_user_id UUID,
    faction_hub_user_id UUID,
    old_rank_id UUID,
    new_rank_id UUID,
    changed_by_id UUID NOT NULL,
    reason TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_rank_history_faction_user_id FOREIGN KEY (faction_user_id) REFERENCES faction_users(id) ON DELETE CASCADE,
    CONSTRAINT fk_rank_history_faction_hub_user_id FOREIGN KEY (faction_hub_user_id) REFERENCES faction_hub_users(id) ON DELETE CASCADE,
    CONSTRAINT fk_rank_history_old_rank_id FOREIGN KEY (old_rank_id) REFERENCES ranks(id) ON DELETE SET NULL,
    CONSTRAINT fk_rank_history_new_rank_id FOREIGN KEY (new_rank_id) REFERENCES ranks(id) ON DELETE SET NULL,
    CONSTRAINT fk_rank_history_changed_by_id FOREIGN KEY (changed_by_id) REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT chk_rank_history_scope CHECK ((faction_user_id IS NOT NULL) <> (faction_hub_user_id IS NOT NULL))
);

CREATE INDEX idx_rank_history_faction_user_id ON rank_history(faction_user_id);
CREATE INDEX idx_rank_history_faction_hub_user_id ON rank_history(faction_hub_user_id);
CREATE INDEX idx_rank_history_old_rank_id ON rank_history(old_rank_id);
CREATE INDEX idx_rank_history_new_rank_id ON rank_history(new_rank_id);
CREATE INDEX idx_rank_history_changed_by_id ON rank_history(changed_by_id);
