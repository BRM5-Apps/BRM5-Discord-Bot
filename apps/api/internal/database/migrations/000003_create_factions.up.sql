CREATE TYPE subscription_tier AS ENUM ('free', 'pro', 'enterprise');

CREATE TABLE factions (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    name TEXT NOT NULL,
    discord_guild_id TEXT NOT NULL,
    owner_id UUID NOT NULL,
    description TEXT,
    icon_url TEXT,
    subscription_tier subscription_tier NOT NULL DEFAULT 'free',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT fk_factions_owner_id FOREIGN KEY (owner_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX idx_factions_discord_guild_id_unique ON factions(discord_guild_id);
CREATE INDEX idx_factions_owner_id ON factions(owner_id);
CREATE INDEX idx_factions_deleted_at ON factions(deleted_at);
