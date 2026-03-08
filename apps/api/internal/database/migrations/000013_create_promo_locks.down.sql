DROP INDEX IF EXISTS idx_promo_locks_is_active;
DROP INDEX IF EXISTS idx_promo_locks_locked_by_id;
DROP INDEX IF EXISTS idx_promo_locks_faction_hub_user_id;
DROP INDEX IF EXISTS idx_promo_locks_faction_user_id;
DROP TABLE IF EXISTS promo_locks;
DROP TYPE IF EXISTS promo_lock_trigger_type;
