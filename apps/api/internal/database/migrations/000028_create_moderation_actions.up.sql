CREATE TABLE moderation_actions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    moderation_case_id UUID NOT NULL,
    performed_by_id UUID,
    action moderation_action_type NOT NULL,
    note TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_moderation_actions_moderation_case_id FOREIGN KEY (moderation_case_id) REFERENCES moderation_cases(id) ON DELETE CASCADE,
    CONSTRAINT fk_moderation_actions_performed_by_id FOREIGN KEY (performed_by_id) REFERENCES users(id) ON DELETE SET NULL
);

CREATE INDEX idx_moderation_actions_case_id ON moderation_actions(moderation_case_id);
CREATE INDEX idx_moderation_actions_performed_by_id ON moderation_actions(performed_by_id);
