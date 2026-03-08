CREATE TYPE event_request_status AS ENUM ('pending', 'approved', 'denied');

CREATE TABLE event_requests (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    faction_id UUID NOT NULL,
    requested_by_id UUID NOT NULL,
    event_type_id UUID NOT NULL,
    title TEXT NOT NULL,
    description TEXT,
    preferred_time TIMESTAMPTZ,
    status event_request_status NOT NULL DEFAULT 'pending',
    reviewed_by_id UUID,
    review_note TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_event_requests_faction_id FOREIGN KEY (faction_id) REFERENCES factions(id) ON DELETE CASCADE,
    CONSTRAINT fk_event_requests_requested_by_id FOREIGN KEY (requested_by_id) REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT fk_event_requests_event_type_id FOREIGN KEY (event_type_id) REFERENCES event_types(id) ON DELETE CASCADE,
    CONSTRAINT fk_event_requests_reviewed_by_id FOREIGN KEY (reviewed_by_id) REFERENCES users(id) ON DELETE SET NULL
);

CREATE INDEX idx_event_requests_faction_id ON event_requests(faction_id);
CREATE INDEX idx_event_requests_requested_by_id ON event_requests(requested_by_id);
CREATE INDEX idx_event_requests_event_type_id ON event_requests(event_type_id);
CREATE INDEX idx_event_requests_reviewed_by_id ON event_requests(reviewed_by_id);
CREATE INDEX idx_event_requests_status ON event_requests(status);
