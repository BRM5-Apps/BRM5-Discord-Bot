DELETE FROM permissions
WHERE code IN (
    'faction.manage',
    'members.manage',
    'events.manage',
    'templates.manage',
    'moderation.manage',
    'points.manage',
    'stats.view'
);
