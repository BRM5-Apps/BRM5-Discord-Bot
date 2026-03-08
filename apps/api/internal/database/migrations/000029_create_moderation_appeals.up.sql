CREATE TABLE moderation_appeals (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    moderation_case_id UUID NOT NULL,
    appellant_user_id UUID NOT NULL,
    reason TEXT NOT NULL,
    reviewed_by_id UUID,
    reviewed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_moderation_appeals_case_id FOREIGN KEY (moderation_case_id) REFERENCES moderation_cases(id) ON DELETE CASCADE,
    CONSTRAINT fk_moderation_appeals_appellant_user_id FOREIGN KEY (appellant_user_id) REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT fk_moderation_appeals_reviewed_by_id FOREIGN KEY (reviewed_by_id) REFERENCES users(id) ON DELETE SET NULL
);

CREATE INDEX idx_moderation_appeals_case_id ON moderation_appeals(moderation_case_id);
CREATE INDEX idx_moderation_appeals_appellant_user_id ON moderation_appeals(appellant_user_id);
CREATE INDEX idx_moderation_appeals_reviewed_by_id ON moderation_appeals(reviewed_by_id);
