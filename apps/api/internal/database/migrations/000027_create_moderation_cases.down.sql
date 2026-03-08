DROP INDEX IF EXISTS idx_moderation_cases_status;
DROP INDEX IF EXISTS idx_moderation_cases_moderator_user_id;
DROP INDEX IF EXISTS idx_moderation_cases_target_user_id;
DROP INDEX IF EXISTS idx_moderation_cases_faction_id;
DROP TABLE IF EXISTS moderation_cases;
DROP TYPE IF EXISTS moderation_action_type;
DROP TYPE IF EXISTS moderation_case_status;
