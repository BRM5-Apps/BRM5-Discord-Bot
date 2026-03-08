CREATE TABLE faction_users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    faction_id UUID NOT NULL,
    user_id UUID NOT NULL,
    rank_id UUID,
    joined_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_faction_users_faction_id FOREIGN KEY (faction_id) REFERENCES factions(id) ON DELETE CASCADE,
    CONSTRAINT fk_faction_users_user_id FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT fk_faction_users_rank_id FOREIGN KEY (rank_id) REFERENCES ranks(id) ON DELETE SET NULL,
    CONSTRAINT uq_faction_users_pair UNIQUE (faction_id, user_id)
);

CREATE INDEX idx_faction_users_faction_id ON faction_users(faction_id);
CREATE INDEX idx_faction_users_user_id ON faction_users(user_id);
CREATE INDEX idx_faction_users_rank_id ON faction_users(rank_id);
