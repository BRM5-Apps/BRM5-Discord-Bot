CREATE TABLE scheduled_messages (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    faction_id UUID NOT NULL,
    channel_id TEXT NOT NULL,
    content TEXT,
    embed_template_id UUID,
    container_template_id UUID,
    send_at TIMESTAMPTZ NOT NULL,
    sent_at TIMESTAMPTZ,
    created_by_id UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_scheduled_messages_faction_id FOREIGN KEY (faction_id) REFERENCES factions(id) ON DELETE CASCADE,
    CONSTRAINT fk_scheduled_messages_embed_template_id FOREIGN KEY (embed_template_id) REFERENCES embed_templates(id) ON DELETE SET NULL,
    CONSTRAINT fk_scheduled_messages_container_template_id FOREIGN KEY (container_template_id) REFERENCES container_templates(id) ON DELETE SET NULL,
    CONSTRAINT fk_scheduled_messages_created_by_id FOREIGN KEY (created_by_id) REFERENCES users(id) ON DELETE SET NULL
);

CREATE INDEX idx_scheduled_messages_faction_id ON scheduled_messages(faction_id);
CREATE INDEX idx_scheduled_messages_embed_template_id ON scheduled_messages(embed_template_id);
CREATE INDEX idx_scheduled_messages_container_template_id ON scheduled_messages(container_template_id);
CREATE INDEX idx_scheduled_messages_created_by_id ON scheduled_messages(created_by_id);
CREATE INDEX idx_scheduled_messages_send_at ON scheduled_messages(send_at);
