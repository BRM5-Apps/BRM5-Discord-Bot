CREATE TYPE event_button_style AS ENUM ('primary', 'secondary', 'success', 'danger');
CREATE TYPE event_button_action AS ENUM ('rsvp', 'join', 'leave');

CREATE TABLE event_buttons (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    event_id UUID NOT NULL,
    label TEXT NOT NULL,
    style event_button_style NOT NULL DEFAULT 'primary',
    custom_id TEXT,
    action event_button_action NOT NULL DEFAULT 'rsvp',
    position INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_event_buttons_event_id FOREIGN KEY (event_id) REFERENCES events(id) ON DELETE CASCADE
);

CREATE INDEX idx_event_buttons_event_id ON event_buttons(event_id);
