DROP INDEX IF EXISTS idx_event_requests_status;
DROP INDEX IF EXISTS idx_event_requests_reviewed_by_id;
DROP INDEX IF EXISTS idx_event_requests_event_type_id;
DROP INDEX IF EXISTS idx_event_requests_requested_by_id;
DROP INDEX IF EXISTS idx_event_requests_faction_id;
DROP TABLE IF EXISTS event_requests;
DROP TYPE IF EXISTS event_request_status;
