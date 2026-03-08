CREATE TABLE rank_permissions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    rank_id UUID NOT NULL,
    permission_id UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_rank_permissions_rank_id FOREIGN KEY (rank_id) REFERENCES ranks(id) ON DELETE CASCADE,
    CONSTRAINT fk_rank_permissions_permission_id FOREIGN KEY (permission_id) REFERENCES permissions(id) ON DELETE CASCADE,
    CONSTRAINT uq_rank_permissions_pair UNIQUE (rank_id, permission_id)
);

CREATE INDEX idx_rank_permissions_rank_id ON rank_permissions(rank_id);
CREATE INDEX idx_rank_permissions_permission_id ON rank_permissions(permission_id);
