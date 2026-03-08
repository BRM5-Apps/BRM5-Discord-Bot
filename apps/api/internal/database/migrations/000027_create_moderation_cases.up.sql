CREATE TYPE moderation_case_status AS ENUM ('open', 'closed', 'appealed');
CREATE TYPE moderation_action_type AS ENUM ('warn', 'mute', 'kick', 'ban', 'note');

CREATE TABLE moderation_cases (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    faction_id UUID NOT NULL,
    target_user_id UUID NOT NULL,
    moderator_user_id UUID,
    action moderation_action_type NOT NULL,
    reason TEXT,
    status moderation_case_status NOT NULL DEFAULT 'open',
    expires_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_moderation_cases_faction_id FOREIGN KEY (faction_id) REFERENCES factions(id) ON DELETE CASCADE,
    CONSTRAINT fk_moderation_cases_target_user_id FOREIGN KEY (target_user_id) REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT fk_moderation_cases_moderator_user_id FOREIGN KEY (moderator_user_id) REFERENCES users(id) ON DELETE SET NULL
);

CREATE INDEX idx_moderation_cases_faction_id ON moderation_cases(faction_id);
CREATE INDEX idx_moderation_cases_target_user_id ON moderation_cases(target_user_id);
CREATE INDEX idx_moderation_cases_moderator_user_id ON moderation_cases(moderator_user_id);
CREATE INDEX idx_moderation_cases_status ON moderation_cases(status);
