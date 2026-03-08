CREATE TABLE embed_fields (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    embed_template_id UUID NOT NULL,
    name TEXT NOT NULL,
    value TEXT NOT NULL,
    inline BOOLEAN NOT NULL DEFAULT FALSE,
    position INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_embed_fields_embed_template_id FOREIGN KEY (embed_template_id) REFERENCES embed_templates(id) ON DELETE CASCADE
);

CREATE INDEX idx_embed_fields_embed_template_id ON embed_fields(embed_template_id);
