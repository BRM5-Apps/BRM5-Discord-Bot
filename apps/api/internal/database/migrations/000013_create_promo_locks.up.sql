CREATE TYPE promo_lock_trigger_type AS ENUM ('manual', 'threshold', 'cooldown');

CREATE TABLE promo_locks (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    faction_user_id UUID,
    faction_hub_user_id UUID,
    reason TEXT,
    trigger_type promo_lock_trigger_type NOT NULL DEFAULT 'manual',
    locked_by_id UUID,
    locked_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_promo_locks_faction_user_id FOREIGN KEY (faction_user_id) REFERENCES faction_users(id) ON DELETE CASCADE,
    CONSTRAINT fk_promo_locks_faction_hub_user_id FOREIGN KEY (faction_hub_user_id) REFERENCES faction_hub_users(id) ON DELETE CASCADE,
    CONSTRAINT fk_promo_locks_locked_by_id FOREIGN KEY (locked_by_id) REFERENCES users(id) ON DELETE SET NULL,
    CONSTRAINT chk_promo_locks_scope CHECK ((faction_user_id IS NOT NULL) <> (faction_hub_user_id IS NOT NULL))
);

CREATE INDEX idx_promo_locks_faction_user_id ON promo_locks(faction_user_id);
CREATE INDEX idx_promo_locks_faction_hub_user_id ON promo_locks(faction_hub_user_id);
CREATE INDEX idx_promo_locks_locked_by_id ON promo_locks(locked_by_id);
CREATE INDEX idx_promo_locks_is_active ON promo_locks(is_active);
