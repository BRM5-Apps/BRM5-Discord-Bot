CREATE TABLE genres (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    genre_type TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_genres_genre_type UNIQUE (genre_type)
);

CREATE TABLE faction_genres (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    faction_id UUID NOT NULL,
    genre_id UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_faction_genres_faction_id FOREIGN KEY (faction_id) REFERENCES factions(id) ON DELETE CASCADE,
    CONSTRAINT fk_faction_genres_genre_id FOREIGN KEY (genre_id) REFERENCES genres(id) ON DELETE CASCADE,
    CONSTRAINT uq_faction_genres_pair UNIQUE (faction_id, genre_id)
);

CREATE TABLE faction_hub_genres (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    hub_id UUID NOT NULL,
    genre_id UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_faction_hub_genres_hub_id FOREIGN KEY (hub_id) REFERENCES faction_hubs(id) ON DELETE CASCADE,
    CONSTRAINT fk_faction_hub_genres_genre_id FOREIGN KEY (genre_id) REFERENCES genres(id) ON DELETE CASCADE,
    CONSTRAINT uq_faction_hub_genres_pair UNIQUE (hub_id, genre_id)
);

CREATE INDEX idx_faction_genres_faction_id ON faction_genres(faction_id);
CREATE INDEX idx_faction_genres_genre_id ON faction_genres(genre_id);
CREATE INDEX idx_faction_hub_genres_hub_id ON faction_hub_genres(hub_id);
CREATE INDEX idx_faction_hub_genres_genre_id ON faction_hub_genres(genre_id);
