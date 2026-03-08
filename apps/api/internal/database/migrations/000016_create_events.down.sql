DROP INDEX IF EXISTS idx_events_deleted_at;
DROP INDEX IF EXISTS idx_events_status;
DROP INDEX IF EXISTS idx_events_embed_template_id;
DROP INDEX IF EXISTS idx_events_host_id;
DROP INDEX IF EXISTS idx_events_event_type_id;
DROP INDEX IF EXISTS idx_events_faction_id;
DROP TABLE IF EXISTS events;
DROP TYPE IF EXISTS event_status;
