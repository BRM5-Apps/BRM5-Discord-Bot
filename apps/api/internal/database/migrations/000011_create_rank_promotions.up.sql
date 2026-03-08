CREATE TYPE rank_movement_type AS ENUM ('promotion', 'demotion', 'lateral');

CREATE TABLE rank_promotions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    from_rank_id UUID NOT NULL,
    to_rank_id UUID NOT NULL,
    movement_type rank_movement_type NOT NULL DEFAULT 'promotion',
    required_points INTEGER NOT NULL DEFAULT 0,
    auto_promote BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_rank_promotions_from_rank_id FOREIGN KEY (from_rank_id) REFERENCES ranks(id) ON DELETE CASCADE,
    CONSTRAINT fk_rank_promotions_to_rank_id FOREIGN KEY (to_rank_id) REFERENCES ranks(id) ON DELETE CASCADE,
    CONSTRAINT uq_rank_promotions_pair UNIQUE (from_rank_id, to_rank_id)
);

CREATE INDEX idx_rank_promotions_from_rank_id ON rank_promotions(from_rank_id);
CREATE INDEX idx_rank_promotions_to_rank_id ON rank_promotions(to_rank_id);
