CREATE TYPE user_template_type AS ENUM ('embed', 'container', 'text');

CREATE TABLE user_templates (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL,
    faction_id UUID NOT NULL,
    template_type user_template_type NOT NULL,
    template_id UUID NOT NULL,
    alias TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_user_templates_user_id FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT fk_user_templates_faction_id FOREIGN KEY (faction_id) REFERENCES factions(id) ON DELETE CASCADE,
    CONSTRAINT uq_user_templates_user_type_template UNIQUE (user_id, template_type, template_id)
);

CREATE INDEX idx_user_templates_user_id ON user_templates(user_id);
CREATE INDEX idx_user_templates_faction_id ON user_templates(faction_id);
CREATE INDEX idx_user_templates_template_type ON user_templates(template_type);
