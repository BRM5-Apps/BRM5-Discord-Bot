CREATE TABLE promotion_requirements (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    rank_id UUID NOT NULL,
    min_points INTEGER NOT NULL DEFAULT 0,
    min_attendance INTEGER NOT NULL DEFAULT 0,
    min_days_in_rank INTEGER NOT NULL DEFAULT 0,
    config JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_promotion_requirements_rank_id FOREIGN KEY (rank_id) REFERENCES ranks(id) ON DELETE CASCADE,
    CONSTRAINT uq_promotion_requirements_rank UNIQUE (rank_id)
);

CREATE INDEX idx_promotion_requirements_rank_id ON promotion_requirements(rank_id);
