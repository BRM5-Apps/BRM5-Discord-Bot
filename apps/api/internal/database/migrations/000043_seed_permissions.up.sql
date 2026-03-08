-- Seed all permission keys organized by category
-- Uses ON CONFLICT to avoid duplicates on repeat runs

-- FACTION
INSERT INTO permissions (id, key, description, category, created_at) VALUES
    (uuid_generate_v4(), 'faction.view', 'View faction details', 'faction', NOW()),
    (uuid_generate_v4(), 'faction.edit', 'Edit faction name, description, icon', 'faction', NOW()),
    (uuid_generate_v4(), 'faction.delete', 'Delete the faction', 'faction', NOW())
ON CONFLICT (key) DO NOTHING;

-- MEMBERS
INSERT INTO permissions (id, key, description, category, created_at) VALUES
    (uuid_generate_v4(), 'members.view', 'View member list', 'members', NOW()),
    (uuid_generate_v4(), 'members.manage', 'Invite/remove members', 'members', NOW()),
    (uuid_generate_v4(), 'members.promote', 'Promote members to higher ranks', 'members', NOW()),
    (uuid_generate_v4(), 'members.demote', 'Demote members to lower ranks', 'members', NOW()),
    (uuid_generate_v4(), 'members.kick', 'Kick members from faction', 'members', NOW())
ON CONFLICT (key) DO NOTHING;

-- RANKS
INSERT INTO permissions (id, key, description, category, created_at) VALUES
    (uuid_generate_v4(), 'ranks.view', 'View rank structure', 'ranks', NOW()),
    (uuid_generate_v4(), 'ranks.manage', 'Create/edit/delete ranks', 'ranks', NOW()),
    (uuid_generate_v4(), 'ranks.assign', 'Assign permissions to ranks', 'ranks', NOW())
ON CONFLICT (key) DO NOTHING;

-- EVENTS
INSERT INTO permissions (id, key, description, category, created_at) VALUES
    (uuid_generate_v4(), 'events.view', 'View events', 'events', NOW()),
    (uuid_generate_v4(), 'events.create', 'Create events', 'events', NOW()),
    (uuid_generate_v4(), 'events.manage', 'Edit/delete events', 'events', NOW()),
    (uuid_generate_v4(), 'events.host', 'Host events', 'events', NOW()),
    (uuid_generate_v4(), 'events.request', 'Request events', 'events', NOW())
ON CONFLICT (key) DO NOTHING;

-- TEMPLATES
INSERT INTO permissions (id, key, description, category, created_at) VALUES
    (uuid_generate_v4(), 'templates.view', 'View templates', 'templates', NOW()),
    (uuid_generate_v4(), 'templates.create', 'Create templates', 'templates', NOW()),
    (uuid_generate_v4(), 'templates.manage', 'Edit/delete templates', 'templates', NOW())
ON CONFLICT (key) DO NOTHING;

-- MODERATION
INSERT INTO permissions (id, key, description, category, created_at) VALUES
    (uuid_generate_v4(), 'moderation.view', 'View moderation cases', 'moderation', NOW()),
    (uuid_generate_v4(), 'moderation.warn', 'Issue warnings', 'moderation', NOW()),
    (uuid_generate_v4(), 'moderation.mute', 'Mute members', 'moderation', NOW()),
    (uuid_generate_v4(), 'moderation.kick', 'Kick members', 'moderation', NOW()),
    (uuid_generate_v4(), 'moderation.ban', 'Ban members', 'moderation', NOW()),
    (uuid_generate_v4(), 'moderation.manage', 'Manage all moderation actions', 'moderation', NOW())
ON CONFLICT (key) DO NOTHING;

-- SETTINGS
INSERT INTO permissions (id, key, description, category, created_at) VALUES
    (uuid_generate_v4(), 'settings.view', 'View faction settings', 'settings', NOW()),
    (uuid_generate_v4(), 'settings.edit', 'Edit faction settings', 'settings', NOW())
ON CONFLICT (key) DO NOTHING;

-- STATS
INSERT INTO permissions (id, key, description, category, created_at) VALUES
    (uuid_generate_v4(), 'stats.view', 'View faction statistics', 'stats', NOW())
ON CONFLICT (key) DO NOTHING;

-- BILLING
INSERT INTO permissions (id, key, description, category, created_at) VALUES
    (uuid_generate_v4(), 'billing.view', 'View billing information', 'billing', NOW()),
    (uuid_generate_v4(), 'billing.manage', 'Manage subscription and billing', 'billing', NOW())
ON CONFLICT (key) DO NOTHING;
