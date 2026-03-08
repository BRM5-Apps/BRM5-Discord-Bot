CREATE TABLE faction_hub_users (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    hub_id UUID NOT NULL,
    user_id UUID NOT NULL,
    rank_id UUID,
    joined_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_faction_hub_users_hub_id FOREIGN KEY (hub_id) REFERENCES faction_hubs(id) ON DELETE CASCADE,
    CONSTRAINT fk_faction_hub_users_user_id FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT fk_faction_hub_users_rank_id FOREIGN KEY (rank_id) REFERENCES ranks(id) ON DELETE SET NULL,
    CONSTRAINT uq_faction_hub_users_pair UNIQUE (hub_id, user_id)
);

CREATE INDEX idx_faction_hub_users_hub_id ON faction_hub_users(hub_id);
CREATE INDEX idx_faction_hub_users_user_id ON faction_hub_users(user_id);
CREATE INDEX idx_faction_hub_users_rank_id ON faction_hub_users(rank_id);
