-- ============================================================
-- PL5 Database Schema for PostgreSQL
-- Generated from ERD definition (updated with moderation system)
-- ============================================================

-- Enable UUID generation
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- ============================================================
-- TABLES
-- ============================================================

CREATE TABLE "User"
(
  id          uuid         NOT NULL DEFAULT gen_random_uuid(),
  "displayName" VARCHAR(30)  NOT NULL DEFAULT 'John Doe',
  username    VARCHAR(30)  NOT NULL DEFAULT 'John Doe',
  "discordId"   BIGINT       NOT NULL,
  "robloxId"    BIGINT,
  age         INT,
  timezone    VARCHAR(255),
  "lastSeen"    TIMESTAMPTZ  DEFAULT NULL,
  "lastActive"  TIMESTAMPTZ  DEFAULT NULL,
  joindate    DATE         DEFAULT '1970-01-01',
  "updatedAt"   TIMESTAMPTZ  DEFAULT NULL,
  PRIMARY KEY (id)
);

COMMENT ON COLUMN "User".id IS 'Primary key';
COMMENT ON COLUMN "User"."displayName" IS 'User display name (max 30 chars)';
COMMENT ON COLUMN "User".username IS 'Unique username (max 30 chars)';
COMMENT ON COLUMN "User"."discordId" IS 'The user''s Discord snowflake ID';
COMMENT ON COLUMN "User"."robloxId" IS 'The user''s Roblox account ID';
COMMENT ON COLUMN "User".age IS 'User''s age';
COMMENT ON COLUMN "User".timezone IS 'User''s timezone string';
COMMENT ON COLUMN "User"."lastSeen" IS 'Last time user was seen (sent a message or was in voice chat)';
COMMENT ON COLUMN "User"."lastActive" IS 'Last time user participated in an event';
COMMENT ON COLUMN "User".joindate IS 'Date the user first joined';
COMMENT ON COLUMN "User"."updatedAt" IS 'Timestamp of last record update';

-- -----------------------------------------------------------

CREATE TABLE "Genre"
(
  id        uuid        NOT NULL DEFAULT gen_random_uuid(),
  "genreType" VARCHAR(50) NOT NULL,
  PRIMARY KEY (id)
);

COMMENT ON COLUMN "Genre".id IS 'Primary key';
COMMENT ON COLUMN "Genre"."genreType" IS 'The genre category (e.g. FPS, RPG, etc.)';

-- -----------------------------------------------------------

CREATE TABLE "Faction"
(
  id          uuid        NOT NULL DEFAULT gen_random_uuid(),
  "guildId"     BIGINT      NOT NULL,
  "ownerId"     uuid        NOT NULL,
  naam        VARCHAR(50) NOT NULL,
  description TEXT,
  "hasPremium"  BOOLEAN     NOT NULL DEFAULT false,
  PRIMARY KEY (id)
);

COMMENT ON COLUMN "Faction".id IS 'Primary key';
COMMENT ON COLUMN "Faction"."guildId" IS 'Discord server (guild) snowflake ID';
COMMENT ON COLUMN "Faction"."ownerId" IS 'FK to User who owns this faction';
COMMENT ON COLUMN "Faction".naam IS 'Display name of the Faction';
COMMENT ON COLUMN "Faction".description IS 'Description of the Faction';
COMMENT ON COLUMN "Faction"."hasPremium" IS 'Whether this faction has premium features enabled';

-- -----------------------------------------------------------

CREATE TABLE "FactionHub"
(
  id          uuid         NOT NULL DEFAULT gen_random_uuid(),
  "guildId"     BIGINT       NOT NULL,
  "ownerId"     uuid         NOT NULL,
  naam        VARCHAR(100) NOT NULL,
  description VARCHAR(500),
  "hasPremium"  BOOLEAN      NOT NULL DEFAULT false,
  PRIMARY KEY (id)
);

COMMENT ON COLUMN "FactionHub".id IS 'Primary key';
COMMENT ON COLUMN "FactionHub"."guildId" IS 'Discord server (guild) snowflake ID';
COMMENT ON COLUMN "FactionHub"."ownerId" IS 'FK to User who owns this hub';
COMMENT ON COLUMN "FactionHub".naam IS 'Display name of the FactionHub';
COMMENT ON COLUMN "FactionHub".description IS 'Description of the FactionHub (max 500 chars)';
COMMENT ON COLUMN "FactionHub"."hasPremium" IS 'Whether this hub has premium features enabled';

-- -----------------------------------------------------------

CREATE TABLE "Permission"
(
  id          uuid         NOT NULL DEFAULT gen_random_uuid(),
  name        VARCHAR(50)  NOT NULL,
  description VARCHAR(255) DEFAULT NULL,
  "createdAt"   TIMESTAMP    NOT NULL DEFAULT now(),
  PRIMARY KEY (id)
);

COMMENT ON TABLE "Permission" IS 'Defines available named permissions for rank-based access control';
COMMENT ON COLUMN "Permission".id IS 'Primary key';
COMMENT ON COLUMN "Permission".name IS 'Permission identifier (e.g. can_promote, can_kick)';
COMMENT ON COLUMN "Permission".description IS 'Human-readable description of what this permission allows';
COMMENT ON COLUMN "Permission"."createdAt" IS 'Record creation timestamp';

-- -----------------------------------------------------------

CREATE TABLE "Rank"
(
  id           uuid        NOT NULL DEFAULT gen_random_uuid(),
  "factionId"    uuid        DEFAULT NULL,
  "factionHubId" uuid        DEFAULT NULL,
  name         VARCHAR(50) NOT NULL,
  abbreviation VARCHAR(10) DEFAULT NULL,
  level        INT         NOT NULL,
  "createdAt"    TIMESTAMP   NOT NULL DEFAULT now(),
  "updatedAt"    TIMESTAMP   NOT NULL DEFAULT now(),
  PRIMARY KEY (id)
);

COMMENT ON TABLE "Rank" IS 'Defines available ranks per faction. Each faction has its own rank structure.';
COMMENT ON COLUMN "Rank".id IS 'Primary key';
COMMENT ON COLUMN "Rank"."factionId" IS 'FK to Faction (null if rank belongs to a FactionHub)';
COMMENT ON COLUMN "Rank"."factionHubId" IS 'FK to FactionHub (null if rank belongs to a Faction)';
COMMENT ON COLUMN "Rank".name IS 'Full rank name (e.g. Specialist, Corporal)';
COMMENT ON COLUMN "Rank".abbreviation IS 'Short rank code (e.g. E-4, O-1)';
COMMENT ON COLUMN "Rank".level IS 'Numeric level for sorting/display order';
COMMENT ON COLUMN "Rank"."createdAt" IS 'Record creation timestamp';
COMMENT ON COLUMN "Rank"."updatedAt" IS 'Record last update timestamp';

-- -----------------------------------------------------------

CREATE TABLE "FactionUser"
(
  id             uuid        NOT NULL DEFAULT gen_random_uuid(),
  "factionId"      uuid        NOT NULL,
  "userId"         uuid        NOT NULL,
  "rankId"         uuid        DEFAULT NULL,
  "lastRankUpdate" TIMESTAMPTZ DEFAULT NULL,
  "modNotes"       TEXT        DEFAULT NULL,
  "rankNotes"      TEXT        DEFAULT NULL,
  "joinedAt"       TIMESTAMPTZ NOT NULL,
  PRIMARY KEY (id)
);

COMMENT ON COLUMN "FactionUser".id IS 'Primary key';
COMMENT ON COLUMN "FactionUser"."factionId" IS 'FK to Faction (many-to-many join)';
COMMENT ON COLUMN "FactionUser"."userId" IS 'FK to User (many-to-many join)';
COMMENT ON COLUMN "FactionUser"."rankId" IS 'FK to Rank - user''s current rank in this faction';
COMMENT ON COLUMN "FactionUser"."lastRankUpdate" IS 'Last time this user''s rank was changed in this faction';
COMMENT ON COLUMN "FactionUser"."modNotes" IS 'Moderator notes about this user in this faction';
COMMENT ON COLUMN "FactionUser"."rankNotes" IS 'Notes about this user''s rank in this faction';
COMMENT ON COLUMN "FactionUser"."joinedAt" IS 'When the user joined this faction';

-- -----------------------------------------------------------

CREATE TABLE "FactionHubUser"
(
  id             uuid        NOT NULL DEFAULT gen_random_uuid(),
  "factionHubId"   uuid        NOT NULL,
  "userId"         uuid        NOT NULL,
  "rankId"         uuid        DEFAULT NULL,
  "lastRankUpdate" TIMESTAMPTZ DEFAULT NULL,
  "modNotes"       TEXT        DEFAULT NULL,
  "rankNotes"      TEXT        DEFAULT NULL,
  "joinedAt"       TIMESTAMPTZ NOT NULL,
  PRIMARY KEY (id),
  UNIQUE ("factionHubId", "userId")
);

COMMENT ON TABLE "FactionHubUser" IS 'Many-to-many join table between FactionHub and User';
COMMENT ON COLUMN "FactionHubUser".id IS 'Primary key';
COMMENT ON COLUMN "FactionHubUser"."factionHubId" IS 'FK to FactionHub';
COMMENT ON COLUMN "FactionHubUser"."userId" IS 'FK to User';
COMMENT ON COLUMN "FactionHubUser"."rankId" IS 'FK to Rank - user''s current rank in this hub';
COMMENT ON COLUMN "FactionHubUser"."lastRankUpdate" IS 'Last time this user''s rank was changed in this hub';
COMMENT ON COLUMN "FactionHubUser"."modNotes" IS 'Moderator notes about this user in this hub';
COMMENT ON COLUMN "FactionHubUser"."rankNotes" IS 'Notes about this user''s rank in this hub';
COMMENT ON COLUMN "FactionHubUser"."joinedAt" IS 'When the user joined this hub';

-- -----------------------------------------------------------

CREATE TABLE "FactionHubFaction"
(
  id           uuid NOT NULL DEFAULT gen_random_uuid(),
  "factionHubId" uuid NOT NULL,
  "factionId"    uuid NOT NULL,
  PRIMARY KEY (id),
  UNIQUE ("factionHubId", "factionId")
);

COMMENT ON TABLE "FactionHubFaction" IS 'Many-to-many join table between FactionHub and Faction';
COMMENT ON COLUMN "FactionHubFaction".id IS 'Primary key';
COMMENT ON COLUMN "FactionHubFaction"."factionHubId" IS 'FK to FactionHub';
COMMENT ON COLUMN "FactionHubFaction"."factionId" IS 'FK to Faction';

-- -----------------------------------------------------------

CREATE TABLE "FactionGenre"
(
  id        uuid NOT NULL DEFAULT gen_random_uuid(),
  "factionId" uuid NOT NULL,
  "genreId"   uuid NOT NULL,
  PRIMARY KEY (id)
);

COMMENT ON COLUMN "FactionGenre".id IS 'Primary key';
COMMENT ON COLUMN "FactionGenre"."factionId" IS 'FK to Faction';
COMMENT ON COLUMN "FactionGenre"."genreId" IS 'FK to Genre';

-- -----------------------------------------------------------

CREATE TABLE "FactionHubGenre"
(
  id           uuid NOT NULL DEFAULT gen_random_uuid(),
  "factionHubId" uuid NOT NULL,
  "genreId"      uuid NOT NULL,
  PRIMARY KEY (id)
);

COMMENT ON COLUMN "FactionHubGenre".id IS 'Primary key';
COMMENT ON COLUMN "FactionHubGenre"."factionHubId" IS 'FK to FactionHub';
COMMENT ON COLUMN "FactionHubGenre"."genreId" IS 'FK to Genre';

-- -----------------------------------------------------------

CREATE TABLE "FactionConfig"
(
  id                       uuid      NOT NULL DEFAULT gen_random_uuid(),
  "factionId"                uuid      NOT NULL,
  "eventAttendanceThreshold" INT       NOT NULL DEFAULT 50,
  "autoThreadEvents"         BOOLEAN   NOT NULL DEFAULT false,
  "createdAt"                TIMESTAMP NOT NULL DEFAULT now(),
  "updatedAt"                TIMESTAMP NOT NULL DEFAULT now(),
  PRIMARY KEY (id)
);

COMMENT ON TABLE "FactionConfig" IS 'Configurable settings per faction';
COMMENT ON COLUMN "FactionConfig".id IS 'Primary key';
COMMENT ON COLUMN "FactionConfig"."factionId" IS 'FK to Faction';
COMMENT ON COLUMN "FactionConfig"."eventAttendanceThreshold" IS 'Minimum VC attendance percentage to count (default 50)';
COMMENT ON COLUMN "FactionConfig"."autoThreadEvents" IS 'Auto-create threads for events';
COMMENT ON COLUMN "FactionConfig"."createdAt" IS 'Record creation timestamp';
COMMENT ON COLUMN "FactionConfig"."updatedAt" IS 'Record last update timestamp';

-- -----------------------------------------------------------

CREATE TABLE "FactionHubConfig"
(
  id                       uuid      NOT NULL DEFAULT gen_random_uuid(),
  "factionHubId"             uuid      NOT NULL,
  "eventAttendanceThreshold" INT       NOT NULL DEFAULT 50,
  "autoThreadEvents"         BOOLEAN   NOT NULL DEFAULT false,
  "createdAt"                TIMESTAMP NOT NULL DEFAULT now(),
  "updatedAt"                TIMESTAMP NOT NULL DEFAULT now(),
  PRIMARY KEY (id)
);

COMMENT ON TABLE "FactionHubConfig" IS 'Configurable settings per faction hub';
COMMENT ON COLUMN "FactionHubConfig".id IS 'Primary key';
COMMENT ON COLUMN "FactionHubConfig"."factionHubId" IS 'FK to FactionHub';
COMMENT ON COLUMN "FactionHubConfig"."eventAttendanceThreshold" IS 'Minimum VC attendance percentage to count (default 50)';
COMMENT ON COLUMN "FactionHubConfig"."autoThreadEvents" IS 'Auto-create threads for events';
COMMENT ON COLUMN "FactionHubConfig"."createdAt" IS 'Record creation timestamp';
COMMENT ON COLUMN "FactionHubConfig"."updatedAt" IS 'Record last update timestamp';

-- -----------------------------------------------------------

CREATE TABLE "EmbedTemplate"
(
  id           uuid         NOT NULL DEFAULT gen_random_uuid(),
  "factionId"    uuid         DEFAULT NULL,
  "factionHubId" uuid         DEFAULT NULL,
  name         VARCHAR(100) NOT NULL,
  content      JSONB        NOT NULL,
  "createdBy"    uuid         DEFAULT NULL,
  "createdAt"    TIMESTAMP    NOT NULL DEFAULT now(),
  "updatedAt"    TIMESTAMP    NOT NULL DEFAULT now(),
  PRIMARY KEY (id)
);

COMMENT ON TABLE "EmbedTemplate" IS 'Reusable embed templates per faction/hub';

-- -----------------------------------------------------------

CREATE TABLE "TextTemplate"
(
  id           uuid         NOT NULL DEFAULT gen_random_uuid(),
  "factionId"    uuid         DEFAULT NULL,
  "factionHubId" uuid         DEFAULT NULL,
  name         VARCHAR(100) NOT NULL,
  content      TEXT         NOT NULL,
  "createdBy"    uuid         DEFAULT NULL,
  "createdAt"    TIMESTAMP    NOT NULL DEFAULT now(),
  "updatedAt"    TIMESTAMP    NOT NULL DEFAULT now(),
  PRIMARY KEY (id)
);

COMMENT ON TABLE "TextTemplate" IS 'Reusable plain text message templates per faction/hub';

-- -----------------------------------------------------------

CREATE TABLE "ContainerTemplate"
(
  id           uuid         NOT NULL DEFAULT gen_random_uuid(),
  "factionId"    uuid         DEFAULT NULL,
  "factionHubId" uuid         DEFAULT NULL,
  name         VARCHAR(100) NOT NULL,
  content      JSONB        NOT NULL,
  "createdBy"    uuid         DEFAULT NULL,
  "createdAt"    TIMESTAMP    NOT NULL DEFAULT now(),
  "updatedAt"    TIMESTAMP    NOT NULL DEFAULT now(),
  PRIMARY KEY (id)
);

COMMENT ON TABLE "ContainerTemplate" IS 'Reusable Discord Components V2 container templates per faction/hub';

-- -----------------------------------------------------------

CREATE TABLE "EventType"
(
  id            uuid         NOT NULL DEFAULT gen_random_uuid(),
  "factionId"     uuid         DEFAULT NULL,
  "factionHubId"  uuid         DEFAULT NULL,
  name          VARCHAR(100) NOT NULL,
  description   VARCHAR(500) DEFAULT NULL,
  "defaultPoints" INT          NOT NULL DEFAULT 1,
  "createdAt"     TIMESTAMP    NOT NULL DEFAULT now(),
  PRIMARY KEY (id)
);

COMMENT ON TABLE "EventType" IS 'Configurable event types per faction/hub (e.g. Training, Patrol, Rally)';

-- -----------------------------------------------------------

CREATE TABLE "Event"
(
  id               uuid         NOT NULL DEFAULT gen_random_uuid(),
  "factionId"        uuid         DEFAULT NULL,
  "factionHubId"     uuid         DEFAULT NULL,
  "eventTypeId"      uuid         DEFAULT NULL,
  title            VARCHAR(200) NOT NULL,
  description      TEXT         DEFAULT NULL,
  "scheduledStart"   TIMESTAMPTZ  NOT NULL,
  "scheduledEnd"     TIMESTAMPTZ  DEFAULT NULL,
  "hostUserId"       uuid         DEFAULT NULL,
  "channelId"        BIGINT       DEFAULT NULL,
  "vcChannelId"      BIGINT       DEFAULT NULL,
  "messageId"        BIGINT       DEFAULT NULL,
  "threadId"         BIGINT       DEFAULT NULL,
  "googleCalendarId" VARCHAR(255) DEFAULT NULL,
  status           VARCHAR(20)  NOT NULL DEFAULT 'scheduled',
  "createdAt"        TIMESTAMP    NOT NULL DEFAULT now(),
  "updatedAt"        TIMESTAMP    NOT NULL DEFAULT now(),
  PRIMARY KEY (id)
);

COMMENT ON TABLE "Event" IS 'Scheduled events for factions and hubs';

-- -----------------------------------------------------------

CREATE TABLE "EventButton"
(
  id             uuid        NOT NULL DEFAULT gen_random_uuid(),
  "factionId"      uuid        DEFAULT NULL,
  "factionHubId"   uuid        DEFAULT NULL,
  label          VARCHAR(50) NOT NULL,
  emoji          VARCHAR(20) DEFAULT NULL,
  style          VARCHAR(10) NOT NULL DEFAULT 'primary',
  "maxSlots"       INT         DEFAULT NULL,
  "requiredRankId" uuid        DEFAULT NULL,
  "isDefault"      BOOLEAN     NOT NULL DEFAULT true,
  "sortOrder"      INT         NOT NULL DEFAULT 0,
  "createdAt"      TIMESTAMP   NOT NULL DEFAULT now(),
  PRIMARY KEY (id)
);

COMMENT ON TABLE "EventButton" IS 'Configurable RSVP buttons per faction/hub';

-- -----------------------------------------------------------

CREATE TABLE "EventRSVP"
(
  id            uuid      NOT NULL DEFAULT gen_random_uuid(),
  "eventId"       uuid      NOT NULL,
  "userId"        uuid      NOT NULL,
  "eventButtonId" uuid      NOT NULL,
  "respondedAt"   TIMESTAMP NOT NULL DEFAULT now(),
  "updatedAt"     TIMESTAMP NOT NULL DEFAULT now(),
  PRIMARY KEY (id)
);

COMMENT ON TABLE "EventRSVP" IS 'Tracks user responses to event polls';

-- -----------------------------------------------------------

CREATE TABLE "EventLog"
(
  id               uuid        NOT NULL DEFAULT gen_random_uuid(),
  "eventId"          uuid        DEFAULT NULL,
  "factionId"        uuid        DEFAULT NULL,
  "factionHubId"     uuid        DEFAULT NULL,
  "loggedBy"         uuid        NOT NULL,
  "vcChannelId"      BIGINT      DEFAULT NULL,
  "eventStartedAt"   TIMESTAMPTZ NOT NULL,
  "eventEndedAt"     TIMESTAMPTZ NOT NULL,
  "thresholdPercent" INT         NOT NULL DEFAULT 50,
  "createdAt"        TIMESTAMP   NOT NULL DEFAULT now(),
  PRIMARY KEY (id)
);

COMMENT ON TABLE "EventLog" IS 'Created when /log or /end-event is run';

-- -----------------------------------------------------------

CREATE TABLE "EventAttendance"
(
  id                uuid        NOT NULL DEFAULT gen_random_uuid(),
  "eventLogId"        uuid        NOT NULL,
  "userId"            uuid        NOT NULL,
  "joinedVcAt"        TIMESTAMPTZ DEFAULT NULL,
  "leftVcAt"          TIMESTAMPTZ DEFAULT NULL,
  "totalSeconds"      INT         DEFAULT NULL,
  "attendancePercent" INT         DEFAULT NULL,
  "metThreshold"      BOOLEAN     NOT NULL DEFAULT false,
  "createdAt"         TIMESTAMP   NOT NULL DEFAULT now(),
  PRIMARY KEY (id)
);

COMMENT ON TABLE "EventAttendance" IS 'Per-user attendance for a logged event';

-- -----------------------------------------------------------

CREATE TABLE "EventRequest"
(
  id            uuid        NOT NULL DEFAULT gen_random_uuid(),
  "factionId"     uuid        DEFAULT NULL,
  "factionHubId"  uuid        DEFAULT NULL,
  "requestedBy"   uuid        NOT NULL,
  "eventTypeId"   uuid        DEFAULT NULL,
  "preferredDate" TIMESTAMPTZ NOT NULL,
  description   TEXT        DEFAULT NULL,
  status        VARCHAR(20) NOT NULL DEFAULT 'pending',
  "reviewedBy"    uuid        DEFAULT NULL,
  "reviewedAt"    TIMESTAMP   DEFAULT NULL,
  "reviewNote"    TEXT        DEFAULT NULL,
  "eventId"       uuid        DEFAULT NULL,
  "messageId"     BIGINT      DEFAULT NULL,
  "createdAt"     TIMESTAMP   NOT NULL DEFAULT now(),
  "updatedAt"     TIMESTAMP   NOT NULL DEFAULT now(),
  PRIMARY KEY (id)
);

COMMENT ON TABLE "EventRequest" IS 'Members request events, reviewed by NCO/HR/HC';

-- -----------------------------------------------------------

CREATE TABLE "RankPromotion"
(
  id         uuid        NOT NULL DEFAULT gen_random_uuid(),
  "fromRankId" uuid        NOT NULL,
  "toRankId"   uuid        NOT NULL,
  type       VARCHAR(10) NOT NULL DEFAULT 'promotion',
  "createdAt"  TIMESTAMP   NOT NULL DEFAULT now(),
  PRIMARY KEY (id)
);

COMMENT ON TABLE "RankPromotion" IS 'Defines allowed promotion paths between ranks. Enables branching rank trees.';

-- -----------------------------------------------------------

CREATE TABLE "RankPermission"
(
  id           uuid      NOT NULL DEFAULT gen_random_uuid(),
  "rankId"       uuid      NOT NULL,
  "permissionId" uuid      NOT NULL,
  "createdAt"    TIMESTAMP NOT NULL DEFAULT now(),
  PRIMARY KEY (id)
);

COMMENT ON TABLE "RankPermission" IS 'Links ranks to permissions (many-to-many)';

-- -----------------------------------------------------------

CREATE TABLE "RankHistory"
(
  id               uuid      NOT NULL DEFAULT gen_random_uuid(),
  "factionUserId"    uuid      DEFAULT NULL,
  "factionHubUserId" uuid      DEFAULT NULL,
  "oldRankId"        uuid      DEFAULT NULL,
  "newRankId"        uuid      NOT NULL,
  reason           TEXT      DEFAULT NULL,
  "changedBy"        uuid      DEFAULT NULL,
  "createdAt"        TIMESTAMP NOT NULL DEFAULT now(),
  PRIMARY KEY (id)
);

COMMENT ON TABLE "RankHistory" IS 'Logs all rank changes (promotions/demotions) for audit trail.';

-- -----------------------------------------------------------

CREATE TABLE "WelcomeConfig"
(
  id                  uuid        NOT NULL DEFAULT gen_random_uuid(),
  "factionId"           uuid        DEFAULT NULL,
  "factionHubId"        uuid        DEFAULT NULL,
  "isEnabled"           BOOLEAN     NOT NULL DEFAULT true,
  "messageType"         VARCHAR(10) NOT NULL DEFAULT 'embed',
  "embedTemplateId"     uuid        DEFAULT NULL,
  "textTemplateId"      uuid        DEFAULT NULL,
  "containerTemplateId" uuid        DEFAULT NULL,
  "channelId"           BIGINT      DEFAULT NULL,
  "buttonsConfig"       JSONB       DEFAULT NULL,
  "isPremiumButtons"    BOOLEAN     NOT NULL DEFAULT false,
  "createdAt"           TIMESTAMP   NOT NULL DEFAULT now(),
  "updatedAt"           TIMESTAMP   NOT NULL DEFAULT now(),
  PRIMARY KEY (id)
);

COMMENT ON TABLE "WelcomeConfig" IS 'Welcome message configuration per faction/hub';

-- -----------------------------------------------------------

CREATE TABLE "ReactionRole"
(
  id                  uuid         NOT NULL DEFAULT gen_random_uuid(),
  "containerTemplateId" uuid         NOT NULL,
  "embedTemplateId"     uuid,
  "textTemplateId"      uuid,
  "componentType"       VARCHAR(20)  NOT NULL,
  label               VARCHAR(100) NOT NULL,
  emoji               VARCHAR(20)  DEFAULT NULL,
  "discordRoleId"       BIGINT       NOT NULL,
  action              VARCHAR(10)  NOT NULL DEFAULT 'toggle',
  "sortOrder"           INT          NOT NULL DEFAULT 0,
  "createdAt"           TIMESTAMP    NOT NULL DEFAULT now(),
  PRIMARY KEY (id)
);

COMMENT ON TABLE "ReactionRole" IS 'Links container buttons/select menus to Discord roles';

-- -----------------------------------------------------------

CREATE TABLE "ScheduledMessage"
(
  id                  uuid      NOT NULL DEFAULT gen_random_uuid(),
  "factionId"           uuid      NOT NULL,
  "factionHubId"        uuid,
  "embedTemplateId"     uuid,
  "textTemplateId"      uuid,
  "containerTemplateId" uuid,
  "channelId"           BIGINT    NOT NULL,
  "scheduledAt"         TIMESTAMP NOT NULL,
  "repeatInterval"      INTERVAL,
  "isActive"            BOOLEAN   NOT NULL DEFAULT true,
  "lastSentAt"          TIMESTAMP,
  "createdByUserId"     uuid      NOT NULL,
  "createdAt"           TIMESTAMP NOT NULL DEFAULT now(),
  PRIMARY KEY (id)
);

COMMENT ON TABLE "ScheduledMessage" IS 'Scheduled/repeating messages using any template type';

-- -----------------------------------------------------------
-- PL5 BLACKLISTS & WARNINGS (4 distinct tables)
-- -----------------------------------------------------------

CREATE TABLE "FactionBlacklist"
(
  id            uuid         NOT NULL DEFAULT gen_random_uuid(),
  "factionId"     uuid         DEFAULT NULL,
  "factionName"   VARCHAR(200) NOT NULL,
  "factionOwner"  VARCHAR(200) DEFAULT NULL,
  "serverId"      BIGINT       DEFAULT NULL,
  status        VARCHAR(20)  NOT NULL DEFAULT 'Permanent',
  "appealDate"    DATE         DEFAULT NULL,
  "sanctionDate"  DATE         NOT NULL,
  violations    VARCHAR(100) DEFAULT NULL,
  evidence      TEXT         DEFAULT NULL,
  "issuedBy"      uuid         DEFAULT NULL,
  "isActive"      BOOLEAN      NOT NULL DEFAULT true,
  "createdAt"     TIMESTAMP    NOT NULL DEFAULT now(),
  "updatedAt"     TIMESTAMP    NOT NULL DEFAULT now(),
  PRIMARY KEY (id)
);

COMMENT ON TABLE "FactionBlacklist" IS 'Factions blacklisted from PL5. These factions cannot use the PL5 discord bot.';
COMMENT ON COLUMN "FactionBlacklist".status IS 'Permanent, Appealable, Appealed, Expired';

-- -----------------------------------------------------------

CREATE TABLE "FactionWarning"
(
  id             uuid         NOT NULL DEFAULT gen_random_uuid(),
  "caseNumber"     INT          NOT NULL,
  "factionId"      uuid         DEFAULT NULL,
  "factionName"    VARCHAR(200) NOT NULL,
  "factionOwner"   VARCHAR(200) DEFAULT NULL,
  "serverId"       BIGINT       DEFAULT NULL,
  status         VARCHAR(20)  NOT NULL DEFAULT 'Major Warning',
  "appealDate"     DATE         DEFAULT NULL,
  "expirationDate" DATE         DEFAULT NULL,
  violations     VARCHAR(100) DEFAULT NULL,
  evidence       TEXT         DEFAULT NULL,
  "issuedBy"       uuid         DEFAULT NULL,
  "isActive"       BOOLEAN      NOT NULL DEFAULT true,
  "createdAt"      TIMESTAMP    NOT NULL DEFAULT now(),
  "updatedAt"      TIMESTAMP    NOT NULL DEFAULT now(),
  PRIMARY KEY (id)
);

COMMENT ON TABLE "FactionWarning" IS 'Factions warned about an issue within PL5.';
COMMENT ON COLUMN "FactionWarning".status IS 'Major Warning, Minor Warning, Expired Warning, Appealed';

-- -----------------------------------------------------------

CREATE TABLE "UserBlacklist"
(
  id               uuid         NOT NULL DEFAULT gen_random_uuid(),
  "userId"           uuid         DEFAULT NULL,
  "discordUsername"  VARCHAR(500) NOT NULL,
  "robloxUsername"   VARCHAR(500) DEFAULT NULL,
  "discordUserId"    TEXT         NOT NULL,
  status           VARCHAR(20)  NOT NULL DEFAULT 'Permanent',
  "appealDate"       DATE         DEFAULT NULL,
  "sanctionDate"     DATE         NOT NULL,
  violations       VARCHAR(100) DEFAULT NULL,
  evidence         TEXT         DEFAULT NULL,
  "issuedBy"         uuid         DEFAULT NULL,
  "isActive"         BOOLEAN      NOT NULL DEFAULT true,
  "createdAt"        TIMESTAMP    NOT NULL DEFAULT now(),
  "updatedAt"        TIMESTAMP    NOT NULL DEFAULT now(),
  PRIMARY KEY (id)
);

COMMENT ON TABLE "UserBlacklist" IS 'Users banned from PL5 entirely.';
COMMENT ON COLUMN "UserBlacklist"."discordUserId" IS 'Discord user ID(s) - may contain multiple IDs separated by pipes for alt accounts';
COMMENT ON COLUMN "UserBlacklist".status IS 'Permanent, Appealable, Appealed';

-- -----------------------------------------------------------

CREATE TABLE "UserWarning"
(
  id               uuid         NOT NULL DEFAULT gen_random_uuid(),
  "caseNumber"       INT          NOT NULL,
  "userId"           uuid         DEFAULT NULL,
  "discordUsername"  VARCHAR(200) NOT NULL,
  "robloxUsername"   VARCHAR(200) DEFAULT NULL,
  "discordUserId"    TEXT         NOT NULL,
  status           VARCHAR(20)  NOT NULL DEFAULT 'Major Warning',
  "appealDate"       DATE         DEFAULT NULL,
  "expirationDate"   DATE         DEFAULT NULL,
  violations       VARCHAR(100) DEFAULT NULL,
  evidence         TEXT         DEFAULT NULL,
  "issuedBy"         uuid         DEFAULT NULL,
  "isActive"         BOOLEAN      NOT NULL DEFAULT true,
  "createdAt"        TIMESTAMP    NOT NULL DEFAULT now(),
  "updatedAt"        TIMESTAMP    NOT NULL DEFAULT now(),
  PRIMARY KEY (id)
);

COMMENT ON TABLE "UserWarning" IS 'Users warned for their behaviour within PL5.';
COMMENT ON COLUMN "UserWarning".status IS 'Major Warning, Minor Warning, Expired Warning, Appealed';

-- -----------------------------------------------------------
-- PUNISHMENT (updated with parentPunishmentId + source)
-- -----------------------------------------------------------

CREATE TABLE "Punishment"
(
  id                    uuid        NOT NULL DEFAULT gen_random_uuid(),
  "factionId"             uuid        DEFAULT NULL,
  "factionHubId"          uuid        DEFAULT NULL,
  "userId"                uuid        NOT NULL,
  type                  VARCHAR(20) NOT NULL,
  severity              INT         NOT NULL DEFAULT 1,
  reason                TEXT        NOT NULL,
  "issuedBy"              uuid        DEFAULT NULL,
  "durationDays"          INT         DEFAULT NULL,
  "expiresAt"             TIMESTAMP   DEFAULT NULL,
  "isActive"              BOOLEAN     NOT NULL DEFAULT true,
  "appealStatus"          VARCHAR(20) NOT NULL DEFAULT 'none',
  "crossFactionVisible"   BOOLEAN     NOT NULL DEFAULT false,
  "factionBlacklistId"    uuid        DEFAULT NULL,
  "factionWarningId"      uuid        DEFAULT NULL,
  "userBlacklistId"       uuid        DEFAULT NULL,
  "userWarningId"         uuid        DEFAULT NULL,
  "parentPunishmentId"    uuid        DEFAULT NULL,
  source                VARCHAR(20) NOT NULL DEFAULT 'manual',
  "createdAt"             TIMESTAMP   NOT NULL DEFAULT now(),
  "updatedAt"             TIMESTAMP   NOT NULL DEFAULT now(),
  PRIMARY KEY (id)
);

COMMENT ON TABLE "Punishment" IS 'Tracks punishments per user per faction/hub. Types: ban, kick, warn, timeout, mute, eventlock, promotion_lock';
COMMENT ON COLUMN "Punishment".type IS 'ban | kick | warn | timeout | mute | eventlock | promotion_lock';
COMMENT ON COLUMN "Punishment".source IS 'manual | auto | pl5_sync | hub_notification';
COMMENT ON COLUMN "Punishment"."parentPunishmentId" IS 'Links to the hub/faction punishment that triggered this one (via notification or auto-mod)';
COMMENT ON COLUMN "Punishment"."factionBlacklistId" IS 'FK to FactionBlacklist if triggered by PL5 faction blacklist';
COMMENT ON COLUMN "Punishment"."factionWarningId" IS 'FK to FactionWarning if triggered by PL5 faction warning';
COMMENT ON COLUMN "Punishment"."userBlacklistId" IS 'FK to UserBlacklist if triggered by PL5 user blacklist';
COMMENT ON COLUMN "Punishment"."userWarningId" IS 'FK to UserWarning if triggered by PL5 user warning';

-- -----------------------------------------------------------
-- PUNISHMENT NOTIFICATION (non-premium: hub -> faction alerts)
-- -----------------------------------------------------------

CREATE TABLE "PunishmentNotification"
(
  id                  uuid        NOT NULL DEFAULT gen_random_uuid(),
  "punishmentId"        uuid        NOT NULL,
  "factionId"           uuid        DEFAULT NULL,
  "factionHubId"        uuid        DEFAULT NULL,
  "userId"              uuid        NOT NULL,
  status              VARCHAR(20) NOT NULL DEFAULT 'pending',
  "actionPunishmentId"  uuid        DEFAULT NULL,
  "reviewedBy"          uuid        DEFAULT NULL,
  "reviewedAt"          TIMESTAMPTZ DEFAULT NULL,
  "reviewNote"          TEXT        DEFAULT NULL,
  "channelId"           BIGINT      DEFAULT NULL,
  "messageId"           BIGINT      DEFAULT NULL,
  "expiresAt"           TIMESTAMPTZ DEFAULT NULL,
  "createdAt"           TIMESTAMPTZ NOT NULL DEFAULT now(),
  "updatedAt"           TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (id)
);

COMMENT ON TABLE "PunishmentNotification" IS 'Non-premium: when a faction hub punishes a user, each faction under that hub gets a notification row here. The faction can then review and optionally take their own action.';
COMMENT ON COLUMN "PunishmentNotification".status IS 'pending | actioned | dismissed | expired';
COMMENT ON COLUMN "PunishmentNotification"."actionPunishmentId" IS 'FK to Punishment if the faction took their own action';

-- -----------------------------------------------------------

CREATE TABLE "PunishmentNotificationConfig"
(
  id                    uuid        NOT NULL DEFAULT gen_random_uuid(),
  "factionId"             uuid        DEFAULT NULL,
  "factionHubId"          uuid        DEFAULT NULL,
  "notifyOnBan"           BOOLEAN     NOT NULL DEFAULT true,
  "notifyOnKick"          BOOLEAN     NOT NULL DEFAULT true,
  "notifyOnWarn"          BOOLEAN     NOT NULL DEFAULT true,
  "notifyOnTimeout"       BOOLEAN     NOT NULL DEFAULT false,
  "notifyOnMute"          BOOLEAN     NOT NULL DEFAULT false,
  "notifyOnEventlock"     BOOLEAN     NOT NULL DEFAULT false,
  "notificationChannelId" BIGINT      DEFAULT NULL,
  "autoExpireDays"        INT         NOT NULL DEFAULT 7,
  "minReviewRankLevel"    INT         NOT NULL DEFAULT 0,
  "createdAt"             TIMESTAMPTZ NOT NULL DEFAULT now(),
  "updatedAt"             TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (id)
);

COMMENT ON TABLE "PunishmentNotificationConfig" IS 'Per-faction/hub settings for how they receive hub punishment notifications';
COMMENT ON COLUMN "PunishmentNotificationConfig"."autoExpireDays" IS 'Auto-expire unreviewed notifications after N days (0 = never)';
COMMENT ON COLUMN "PunishmentNotificationConfig"."minReviewRankLevel" IS 'Minimum rank level required to review notifications';

-- -----------------------------------------------------------
-- AUTO MODERATION (premium: auto-ban/kick based on cross-faction records)
-- -----------------------------------------------------------

CREATE TABLE "AutoModerationConfig"
(
  id                  uuid        NOT NULL DEFAULT gen_random_uuid(),
  "factionId"           uuid        DEFAULT NULL,
  "factionHubId"        uuid        DEFAULT NULL,
  "isEnabled"           BOOLEAN     NOT NULL DEFAULT false,
  action              VARCHAR(10) NOT NULL DEFAULT 'notify',
  "minBanCount"         INT         NOT NULL DEFAULT 1,
  "minWarnCount"        INT         NOT NULL DEFAULT 3,
  "minKickCount"        INT         NOT NULL DEFAULT 2,
  "checkPl5Blacklist"   BOOLEAN     NOT NULL DEFAULT true,
  "checkPl5Warning"     BOOLEAN     NOT NULL DEFAULT true,
  "lookbackDays"        INT         NOT NULL DEFAULT 0,
  "triggerOnJoin"       BOOLEAN     NOT NULL DEFAULT true,
  "triggerOnCommand"    BOOLEAN     NOT NULL DEFAULT true,
  "logChannelId"        BIGINT      DEFAULT NULL,
  "reasonTemplate"      TEXT        DEFAULT 'Auto-moderated: user has {count} punishment(s) in other factions/hubs.',
  "createdAt"           TIMESTAMPTZ NOT NULL DEFAULT now(),
  "updatedAt"           TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (id)
);

COMMENT ON TABLE "AutoModerationConfig" IS 'Premium only: per-faction/hub config for automatically banning/kicking users who have punishments in other factions or faction hubs.';
COMMENT ON COLUMN "AutoModerationConfig".action IS 'ban | kick | notify';
COMMENT ON COLUMN "AutoModerationConfig"."lookbackDays" IS 'Only check punishments from the last N days (0 = all time)';

-- -----------------------------------------------------------
-- CROSS-FACTION CHECK (premium: audit trail)
-- -----------------------------------------------------------

CREATE TABLE "CrossFactionCheck"
(
  id                    uuid        NOT NULL DEFAULT gen_random_uuid(),
  "factionId"             uuid        DEFAULT NULL,
  "factionHubId"          uuid        DEFAULT NULL,
  "checkedBy"             uuid        DEFAULT NULL,
  "userId"                uuid        NOT NULL,
  trigger               VARCHAR(20) NOT NULL,
  "externalBanCount"      INT         NOT NULL DEFAULT 0,
  "externalKickCount"     INT         NOT NULL DEFAULT 0,
  "externalWarnCount"     INT         NOT NULL DEFAULT 0,
  "externalTimeoutCount"  INT         NOT NULL DEFAULT 0,
  "pl5BlacklistFound"     BOOLEAN     NOT NULL DEFAULT false,
  "pl5WarningFound"       BOOLEAN     NOT NULL DEFAULT false,
  "actionTaken"           VARCHAR(20) DEFAULT NULL,
  "resultPunishmentId"    uuid        DEFAULT NULL,
  "createdAt"             TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (id)
);

COMMENT ON TABLE "CrossFactionCheck" IS 'Premium only: audit log of every cross-faction punishment lookup. Tracks what was found and what action was taken.';
COMMENT ON COLUMN "CrossFactionCheck".trigger IS 'user_join | manual_command | scheduled';
COMMENT ON COLUMN "CrossFactionCheck"."actionTaken" IS 'ban | kick | notify | none';

-- -----------------------------------------------------------
-- PUNISHMENT APPEAL
-- -----------------------------------------------------------

CREATE TABLE "PunishmentAppeal"
(
  id              uuid        NOT NULL DEFAULT gen_random_uuid(),
  "punishmentId"    uuid        NOT NULL,
  "userId"          uuid        NOT NULL,
  "appealText"      TEXT        NOT NULL,
  status          VARCHAR(20) NOT NULL DEFAULT 'pending',
  "reviewedBy"      uuid        DEFAULT NULL,
  "reviewedAt"      TIMESTAMPTZ DEFAULT NULL,
  "reviewNote"      TEXT        DEFAULT NULL,
  "escalatedTo"     VARCHAR(20) DEFAULT NULL,
  "messageId"       BIGINT      DEFAULT NULL,
  "createdAt"       TIMESTAMPTZ NOT NULL DEFAULT now(),
  "updatedAt"       TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (id)
);

COMMENT ON TABLE "PunishmentAppeal" IS 'Appeal records for any punishment (faction, hub, or PL5-linked). Supports escalation up to hub or PL5 level.';
COMMENT ON COLUMN "PunishmentAppeal".status IS 'pending | approved | denied | escalated';
COMMENT ON COLUMN "PunishmentAppeal"."escalatedTo" IS 'faction_hub | pl5 (if escalated up the chain)';

-- -----------------------------------------------------------

CREATE TABLE "UserPoints"
(
  id               uuid      NOT NULL DEFAULT gen_random_uuid(),
  "factionUserId"    uuid      DEFAULT NULL,
  "factionHubUserId" uuid      DEFAULT NULL,
  "totalPoints"      INT       NOT NULL DEFAULT 0,
  "lifetimePoints"   INT       NOT NULL DEFAULT 0,
  "lastEarnedAt"     TIMESTAMP DEFAULT NULL,
  "createdAt"        TIMESTAMP NOT NULL DEFAULT now(),
  "updatedAt"        TIMESTAMP NOT NULL DEFAULT now(),
  PRIMARY KEY (id)
);

COMMENT ON TABLE "UserPoints" IS 'Running event point total per user per faction (optionally per hub)';

-- -----------------------------------------------------------

CREATE TABLE "PointTransaction"
(
  id           uuid         NOT NULL DEFAULT gen_random_uuid(),
  "userPointsId" uuid         NOT NULL,
  amount       INT          NOT NULL,
  reason       VARCHAR(255) DEFAULT NULL,
  "sourceType"   VARCHAR(20)  NOT NULL,
  "eventLogId"   uuid         DEFAULT NULL,
  "grantedBy"    uuid         DEFAULT NULL,
  "createdAt"    TIMESTAMP    NOT NULL DEFAULT now(),
  PRIMARY KEY (id)
);

COMMENT ON TABLE "PointTransaction" IS 'Log of every point earned or deducted';

-- -----------------------------------------------------------

CREATE TABLE "PromotionThreshold"
(
  id             uuid      NOT NULL DEFAULT gen_random_uuid(),
  "rankId"         uuid      NOT NULL,
  "pointsRequired" INT       NOT NULL,
  "createdAt"      TIMESTAMP NOT NULL DEFAULT now(),
  "updatedAt"      TIMESTAMP NOT NULL DEFAULT now(),
  PRIMARY KEY (id)
);

COMMENT ON TABLE "PromotionThreshold" IS 'Point thresholds per rank for promotion flagging';

-- -----------------------------------------------------------

CREATE TABLE "PromotionFlag"
(
  id               uuid        NOT NULL DEFAULT gen_random_uuid(),
  "factionUserId"    uuid        DEFAULT NULL,
  "factionHubUserId" uuid        DEFAULT NULL,
  "currentRankId"    uuid        NOT NULL,
  "pointsAtFlag"     INT         NOT NULL,
  status           VARCHAR(20) NOT NULL DEFAULT 'pending',
  "reviewedBy"       uuid        DEFAULT NULL,
  "reviewedAt"       TIMESTAMP   DEFAULT NULL,
  "createdAt"        TIMESTAMP   NOT NULL DEFAULT now(),
  PRIMARY KEY (id)
);

COMMENT ON TABLE "PromotionFlag" IS 'Users flagged for promotion after reaching point threshold';

-- -----------------------------------------------------------

CREATE TABLE "PromoLock"
(
  id               uuid        NOT NULL DEFAULT gen_random_uuid(),
  "factionUserId"    uuid        DEFAULT NULL,
  "factionHubUserId" uuid        DEFAULT NULL,
  reason           TEXT        DEFAULT NULL,
  "triggerType"      VARCHAR(20) NOT NULL DEFAULT 'manual',
  "lockedBy"         uuid        DEFAULT NULL,
  "lockedAt"         TIMESTAMP   NOT NULL,
  "expiresAt"        TIMESTAMP   DEFAULT NULL,
  "isActive"         BOOLEAN     NOT NULL DEFAULT true,
  "createdAt"        TIMESTAMP   NOT NULL DEFAULT now(),
  PRIMARY KEY (id)
);

COMMENT ON TABLE "PromoLock" IS 'Locks a user''s rank from being changed for a duration';

-- -----------------------------------------------------------
-- STATS TABLES
-- -----------------------------------------------------------

CREATE TABLE "UserStats"
(
  id                             uuid        NOT NULL DEFAULT gen_random_uuid(),
  "userId"                         uuid        NOT NULL,
  "messageAllTime"                 BIGINT      DEFAULT NULL,
  "messageDaily"                   BIGINT      DEFAULT NULL,
  "messageWeekly"                  BIGINT      DEFAULT NULL,
  "messageMonthly"                 BIGINT      DEFAULT NULL,
  "messageDayKey"                  VARCHAR(10) DEFAULT NULL,
  "messageWeekKey"                 VARCHAR(10) DEFAULT NULL,
  "messageMonthKey"                VARCHAR(10) DEFAULT NULL,
  "voiceSecondsAllTime"            BIGINT      DEFAULT NULL,
  "voiceSecondsDaily"              BIGINT      DEFAULT NULL,
  "voiceSecondsWeekly"             BIGINT      DEFAULT NULL,
  "voiceSecondsMonthly"            BIGINT      DEFAULT NULL,
  "voiceDayKey"                    VARCHAR(10) DEFAULT NULL,
  "voiceWeekKey"                   VARCHAR(10) DEFAULT NULL,
  "voiceMonthKey"                  VARCHAR(10) DEFAULT NULL,
  "eventAllTime"                   BIGINT      DEFAULT NULL,
  "eventDaily"                     BIGINT      DEFAULT NULL,
  "eventWeekly"                    BIGINT      DEFAULT NULL,
  "eventMonthly"                   BIGINT      DEFAULT NULL,
  "eventDayKey"                    VARCHAR(10) DEFAULT NULL,
  "eventWeekKey"                   VARCHAR(10) DEFAULT NULL,
  "eventMonthKey"                  VARCHAR(10) DEFAULT NULL,
  "eventFirstAt"                   TIMESTAMP   DEFAULT NULL,
  "commandsUsedAllTime"            BIGINT      DEFAULT NULL,
  "commandsUsedDaily"              BIGINT      DEFAULT NULL,
  "commandsUsedWeekly"             BIGINT      DEFAULT NULL,
  "commandsUsedMonthly"            BIGINT      DEFAULT NULL,
  "functionsUsedAllTime"           BIGINT      DEFAULT NULL,
  "functionsUsedDaily"             BIGINT      DEFAULT NULL,
  "functionsUsedWeekly"            BIGINT      DEFAULT NULL,
  "functionsUsedMonthly"           BIGINT      DEFAULT NULL,
  "textMessagesMadeAllTime"        BIGINT      DEFAULT NULL,
  "textMessagesMadeDaily"          BIGINT      DEFAULT NULL,
  "textMessagesMadeWeekly"         BIGINT      DEFAULT NULL,
  "textMessagesMadeMonthly"        BIGINT      DEFAULT NULL,
  "embedsMadeAllTime"              BIGINT      DEFAULT NULL,
  "embedsMadeDaily"                BIGINT      DEFAULT NULL,
  "embedsMadeWeekly"               BIGINT      DEFAULT NULL,
  "embedsMadeMonthly"              BIGINT      DEFAULT NULL,
  "containeredMessagesMadeAllTime" BIGINT      DEFAULT NULL,
  "containeredMessagesMadeDaily"   BIGINT      DEFAULT NULL,
  "containeredMessagesMadeWeekly"  BIGINT      DEFAULT NULL,
  "containeredMessagesMadeMonthly" BIGINT      DEFAULT NULL,
  "createdAt"                      TIMESTAMP   NOT NULL DEFAULT now(),
  "updatedAt"                      TIMESTAMP   NOT NULL DEFAULT now(),
  PRIMARY KEY (id)
);

-- -----------------------------------------------------------

CREATE TABLE "FactionStats"
(
  id                             uuid        NOT NULL DEFAULT gen_random_uuid(),
  "factionId"                      uuid        NOT NULL,
  "messageAllTime"                 BIGINT      DEFAULT NULL,
  "messageDaily"                   BIGINT      DEFAULT NULL,
  "messageWeekly"                  BIGINT      DEFAULT NULL,
  "messageMonthly"                 BIGINT      DEFAULT NULL,
  "messageDayKey"                  VARCHAR(10) DEFAULT NULL,
  "messageWeekKey"                 VARCHAR(10) DEFAULT NULL,
  "messageMonthKey"                VARCHAR(10) DEFAULT NULL,
  "voiceSecondsAllTime"            BIGINT      DEFAULT NULL,
  "voiceSecondsDaily"              BIGINT      DEFAULT NULL,
  "voiceSecondsWeekly"             BIGINT      DEFAULT NULL,
  "voiceSecondsMonthly"            BIGINT      DEFAULT NULL,
  "voiceDayKey"                    VARCHAR(10) DEFAULT NULL,
  "voiceWeekKey"                   VARCHAR(10) DEFAULT NULL,
  "voiceMonthKey"                  VARCHAR(10) DEFAULT NULL,
  "eventAllTime"                   BIGINT      DEFAULT NULL,
  "eventDaily"                     BIGINT      DEFAULT NULL,
  "eventWeekly"                    BIGINT      DEFAULT NULL,
  "eventMonthly"                   BIGINT      DEFAULT NULL,
  "eventDayKey"                    VARCHAR(10) DEFAULT NULL,
  "eventWeekKey"                   VARCHAR(10) DEFAULT NULL,
  "eventMonthKey"                  VARCHAR(10) DEFAULT NULL,
  "eventFirstAt"                   TIMESTAMP   DEFAULT NULL,
  "commandsUsedAllTime"            BIGINT      DEFAULT NULL,
  "commandsUsedDaily"              BIGINT      DEFAULT NULL,
  "commandsUsedWeekly"             BIGINT      DEFAULT NULL,
  "commandsUsedMonthly"            BIGINT      DEFAULT NULL,
  "functionsUsedAllTime"           BIGINT      DEFAULT NULL,
  "functionsUsedDaily"             BIGINT      DEFAULT NULL,
  "functionsUsedWeekly"            BIGINT      DEFAULT NULL,
  "functionsUsedMonthly"           BIGINT      DEFAULT NULL,
  "textMessagesMadeAllTime"        BIGINT      DEFAULT NULL,
  "textMessagesMadeDaily"          BIGINT      DEFAULT NULL,
  "textMessagesMadeWeekly"         BIGINT      DEFAULT NULL,
  "textMessagesMadeMonthly"        BIGINT      DEFAULT NULL,
  "embedsMadeAllTime"              BIGINT      DEFAULT NULL,
  "embedsMadeDaily"                BIGINT      DEFAULT NULL,
  "embedsMadeWeekly"               BIGINT      DEFAULT NULL,
  "embedsMadeMonthly"              BIGINT      DEFAULT NULL,
  "containeredMessagesMadeAllTime" BIGINT      DEFAULT NULL,
  "containeredMessagesMadeDaily"   BIGINT      DEFAULT NULL,
  "containeredMessagesMadeWeekly"  BIGINT      DEFAULT NULL,
  "containeredMessagesMadeMonthly" BIGINT      DEFAULT NULL,
  "createdAt"                      TIMESTAMP   NOT NULL DEFAULT now(),
  "updatedAt"                      TIMESTAMP   NOT NULL DEFAULT now(),
  PRIMARY KEY (id)
);

-- -----------------------------------------------------------

CREATE TABLE "FactionHubStats"
(
  id                             uuid        NOT NULL DEFAULT gen_random_uuid(),
  "factionHubId"                   uuid        NOT NULL,
  "messageAllTime"                 BIGINT      DEFAULT NULL,
  "messageDaily"                   BIGINT      DEFAULT NULL,
  "messageWeekly"                  BIGINT      DEFAULT NULL,
  "messageMonthly"                 BIGINT      DEFAULT NULL,
  "messageDayKey"                  VARCHAR(10) DEFAULT NULL,
  "messageWeekKey"                 VARCHAR(10) DEFAULT NULL,
  "messageMonthKey"                VARCHAR(10) DEFAULT NULL,
  "voiceSecondsAllTime"            BIGINT      DEFAULT NULL,
  "voiceSecondsDaily"              BIGINT      DEFAULT NULL,
  "voiceSecondsWeekly"             BIGINT      DEFAULT NULL,
  "voiceSecondsMonthly"            BIGINT      DEFAULT NULL,
  "voiceDayKey"                    VARCHAR(10) DEFAULT NULL,
  "voiceWeekKey"                   VARCHAR(10) DEFAULT NULL,
  "voiceMonthKey"                  VARCHAR(10) DEFAULT NULL,
  "eventAllTime"                   BIGINT      DEFAULT NULL,
  "eventDaily"                     BIGINT      DEFAULT NULL,
  "eventWeekly"                    BIGINT      DEFAULT NULL,
  "eventMonthly"                   BIGINT      DEFAULT NULL,
  "eventDayKey"                    VARCHAR(10) DEFAULT NULL,
  "eventWeekKey"                   VARCHAR(10) DEFAULT NULL,
  "eventMonthKey"                  VARCHAR(10) DEFAULT NULL,
  "eventFirstAt"                   TIMESTAMP   DEFAULT NULL,
  "commandsUsedAllTime"            BIGINT      DEFAULT NULL,
  "commandsUsedDaily"              BIGINT      DEFAULT NULL,
  "commandsUsedWeekly"             BIGINT      DEFAULT NULL,
  "commandsUsedMonthly"            BIGINT      DEFAULT NULL,
  "functionsUsedAllTime"           BIGINT      DEFAULT NULL,
  "functionsUsedDaily"             BIGINT      DEFAULT NULL,
  "functionsUsedWeekly"            BIGINT      DEFAULT NULL,
  "functionsUsedMonthly"           BIGINT      DEFAULT NULL,
  "textMessagesMadeAllTime"        BIGINT      DEFAULT NULL,
  "textMessagesMadeDaily"          BIGINT      DEFAULT NULL,
  "textMessagesMadeWeekly"         BIGINT      DEFAULT NULL,
  "textMessagesMadeMonthly"        BIGINT      DEFAULT NULL,
  "embedsMadeAllTime"              BIGINT      DEFAULT NULL,
  "embedsMadeDaily"                BIGINT      DEFAULT NULL,
  "embedsMadeWeekly"               BIGINT      DEFAULT NULL,
  "embedsMadeMonthly"              BIGINT      DEFAULT NULL,
  "containeredMessagesMadeAllTime" BIGINT      DEFAULT NULL,
  "containeredMessagesMadeDaily"   BIGINT      DEFAULT NULL,
  "containeredMessagesMadeWeekly"  BIGINT      DEFAULT NULL,
  "containeredMessagesMadeMonthly" BIGINT      DEFAULT NULL,
  "createdAt"                      TIMESTAMP   NOT NULL DEFAULT now(),
  "updatedAt"                      TIMESTAMP   NOT NULL DEFAULT now(),
  PRIMARY KEY (id)
);

-- -----------------------------------------------------------
-- DAILY STATS TABLES
-- -----------------------------------------------------------

CREATE TABLE "UserDailyStats"
(
  id                uuid        NOT NULL DEFAULT gen_random_uuid(),
  "userId"            uuid        NOT NULL,
  "dateKey"           VARCHAR(10) NOT NULL,
  "messageCount"      BIGINT      DEFAULT NULL,
  "voiceSeconds"      BIGINT      DEFAULT NULL,
  "eventParticipants" BIGINT      DEFAULT NULL,
  "eventCount"        BIGINT      DEFAULT NULL,
  "createdAt"         TIMESTAMP   NOT NULL DEFAULT now(),
  "updatedAt"         TIMESTAMP   NOT NULL DEFAULT now(),
  PRIMARY KEY (id)
);

-- -----------------------------------------------------------

CREATE TABLE "GuildDailyStats"
(
  id                uuid        NOT NULL DEFAULT gen_random_uuid(),
  "factionId"         uuid        NOT NULL,
  "dateKey"           VARCHAR(10) NOT NULL,
  "messageCount"      BIGINT      DEFAULT NULL,
  "voiceSeconds"      BIGINT      DEFAULT NULL,
  "eventParticipants" BIGINT      DEFAULT NULL,
  "eventCount"        BIGINT      DEFAULT NULL,
  "createdAt"         TIMESTAMP   NOT NULL DEFAULT now(),
  "updatedAt"         TIMESTAMP   NOT NULL DEFAULT now(),
  PRIMARY KEY (id)
);

-- -----------------------------------------------------------

CREATE TABLE "FactionHubDailyStats"
(
  id                uuid        NOT NULL DEFAULT gen_random_uuid(),
  "factionHubId"      uuid        NOT NULL,
  "dateKey"           VARCHAR(10) NOT NULL,
  "messageCount"      BIGINT      DEFAULT NULL,
  "voiceSeconds"      BIGINT      DEFAULT NULL,
  "eventParticipants" BIGINT      DEFAULT NULL,
  "eventCount"        BIGINT      DEFAULT NULL,
  "createdAt"         TIMESTAMP   NOT NULL DEFAULT now(),
  "updatedAt"         TIMESTAMP   NOT NULL DEFAULT now(),
  PRIMARY KEY (id)
);

-- ============================================================
-- FOREIGN KEYS
-- ============================================================

-- Faction
ALTER TABLE "Faction"
  ADD CONSTRAINT "FK_User_TO_Faction"
    FOREIGN KEY ("ownerId") REFERENCES "User" (id);

-- FactionHub
ALTER TABLE "FactionHub"
  ADD CONSTRAINT "FK_User_TO_FactionHub"
    FOREIGN KEY ("ownerId") REFERENCES "User" (id);

-- FactionUser
ALTER TABLE "FactionUser"
  ADD CONSTRAINT "FK_Faction_TO_FactionUser"
    FOREIGN KEY ("factionId") REFERENCES "Faction" (id);

ALTER TABLE "FactionUser"
  ADD CONSTRAINT "FK_User_TO_FactionUser"
    FOREIGN KEY ("userId") REFERENCES "User" (id);

ALTER TABLE "FactionUser"
  ADD CONSTRAINT "FK_Rank_TO_FactionUser"
    FOREIGN KEY ("rankId") REFERENCES "Rank" (id);

-- FactionHubUser
ALTER TABLE "FactionHubUser"
  ADD CONSTRAINT "FK_FactionHub_TO_FactionHubUser"
    FOREIGN KEY ("factionHubId") REFERENCES "FactionHub" (id);

ALTER TABLE "FactionHubUser"
  ADD CONSTRAINT "FK_User_TO_FactionHubUser"
    FOREIGN KEY ("userId") REFERENCES "User" (id);

ALTER TABLE "FactionHubUser"
  ADD CONSTRAINT "FK_Rank_TO_FactionHubUser"
    FOREIGN KEY ("rankId") REFERENCES "Rank" (id);

-- FactionHubFaction
ALTER TABLE "FactionHubFaction"
  ADD CONSTRAINT "FK_FactionHub_TO_FactionHubFaction"
    FOREIGN KEY ("factionHubId") REFERENCES "FactionHub" (id);

ALTER TABLE "FactionHubFaction"
  ADD CONSTRAINT "FK_Faction_TO_FactionHubFaction"
    FOREIGN KEY ("factionId") REFERENCES "Faction" (id);

-- FactionGenre
ALTER TABLE "FactionGenre"
  ADD CONSTRAINT "FK_Faction_TO_FactionGenre"
    FOREIGN KEY ("factionId") REFERENCES "Faction" (id);

ALTER TABLE "FactionGenre"
  ADD CONSTRAINT "FK_Genre_TO_FactionGenre"
    FOREIGN KEY ("genreId") REFERENCES "Genre" (id);

-- FactionHubGenre
ALTER TABLE "FactionHubGenre"
  ADD CONSTRAINT "FK_FactionHub_TO_FactionHubGenre"
    FOREIGN KEY ("factionHubId") REFERENCES "FactionHub" (id);

ALTER TABLE "FactionHubGenre"
  ADD CONSTRAINT "FK_Genre_TO_FactionHubGenre"
    FOREIGN KEY ("genreId") REFERENCES "Genre" (id);

-- Rank
ALTER TABLE "Rank"
  ADD CONSTRAINT "FK_Faction_TO_Rank"
    FOREIGN KEY ("factionId") REFERENCES "Faction" (id);

ALTER TABLE "Rank"
  ADD CONSTRAINT "FK_FactionHub_TO_Rank"
    FOREIGN KEY ("factionHubId") REFERENCES "FactionHub" (id);

-- RankPromotion
ALTER TABLE "RankPromotion"
  ADD CONSTRAINT "FK_Rank_TO_RankPromotion"
    FOREIGN KEY ("fromRankId") REFERENCES "Rank" (id);

ALTER TABLE "RankPromotion"
  ADD CONSTRAINT "FK_Rank_TO_RankPromotion1"
    FOREIGN KEY ("toRankId") REFERENCES "Rank" (id);

-- RankPermission
ALTER TABLE "RankPermission"
  ADD CONSTRAINT "FK_Rank_TO_RankPermission"
    FOREIGN KEY ("rankId") REFERENCES "Rank" (id);

ALTER TABLE "RankPermission"
  ADD CONSTRAINT "FK_Permission_TO_RankPermission"
    FOREIGN KEY ("permissionId") REFERENCES "Permission" (id);

-- RankHistory
ALTER TABLE "RankHistory"
  ADD CONSTRAINT "FK_FactionUser_TO_RankHistory"
    FOREIGN KEY ("factionUserId") REFERENCES "FactionUser" (id);

ALTER TABLE "RankHistory"
  ADD CONSTRAINT "FK_FactionHubUser_TO_RankHistory"
    FOREIGN KEY ("factionHubUserId") REFERENCES "FactionHubUser" (id);

ALTER TABLE "RankHistory"
  ADD CONSTRAINT "FK_Rank_TO_RankHistory"
    FOREIGN KEY ("oldRankId") REFERENCES "Rank" (id);

ALTER TABLE "RankHistory"
  ADD CONSTRAINT "FK_Rank_TO_RankHistory1"
    FOREIGN KEY ("newRankId") REFERENCES "Rank" (id);

ALTER TABLE "RankHistory"
  ADD CONSTRAINT "FK_User_TO_RankHistory"
    FOREIGN KEY ("changedBy") REFERENCES "User" (id);

-- FactionConfig
ALTER TABLE "FactionConfig"
  ADD CONSTRAINT "FK_Faction_TO_FactionConfig"
    FOREIGN KEY ("factionId") REFERENCES "Faction" (id);

-- FactionHubConfig
ALTER TABLE "FactionHubConfig"
  ADD CONSTRAINT "FK_FactionHub_TO_FactionHubConfig"
    FOREIGN KEY ("factionHubId") REFERENCES "FactionHub" (id);

-- EmbedTemplate
ALTER TABLE "EmbedTemplate"
  ADD CONSTRAINT "FK_Faction_TO_EmbedTemplate"
    FOREIGN KEY ("factionId") REFERENCES "Faction" (id);

ALTER TABLE "EmbedTemplate"
  ADD CONSTRAINT "FK_FactionHub_TO_EmbedTemplate"
    FOREIGN KEY ("factionHubId") REFERENCES "FactionHub" (id);

ALTER TABLE "EmbedTemplate"
  ADD CONSTRAINT "FK_User_TO_EmbedTemplate"
    FOREIGN KEY ("createdBy") REFERENCES "User" (id);

-- TextTemplate
ALTER TABLE "TextTemplate"
  ADD CONSTRAINT "FK_Faction_TO_TextTemplate"
    FOREIGN KEY ("factionId") REFERENCES "Faction" (id);

ALTER TABLE "TextTemplate"
  ADD CONSTRAINT "FK_FactionHub_TO_TextTemplate"
    FOREIGN KEY ("factionHubId") REFERENCES "FactionHub" (id);

ALTER TABLE "TextTemplate"
  ADD CONSTRAINT "FK_User_TO_TextTemplate"
    FOREIGN KEY ("createdBy") REFERENCES "User" (id);

-- ContainerTemplate
ALTER TABLE "ContainerTemplate"
  ADD CONSTRAINT "FK_Faction_TO_ContainerTemplate"
    FOREIGN KEY ("factionId") REFERENCES "Faction" (id);

ALTER TABLE "ContainerTemplate"
  ADD CONSTRAINT "FK_FactionHub_TO_ContainerTemplate"
    FOREIGN KEY ("factionHubId") REFERENCES "FactionHub" (id);

ALTER TABLE "ContainerTemplate"
  ADD CONSTRAINT "FK_User_TO_ContainerTemplate"
    FOREIGN KEY ("createdBy") REFERENCES "User" (id);

-- EventType
ALTER TABLE "EventType"
  ADD CONSTRAINT "FK_Faction_TO_EventType"
    FOREIGN KEY ("factionId") REFERENCES "Faction" (id);

ALTER TABLE "EventType"
  ADD CONSTRAINT "FK_FactionHub_TO_EventType"
    FOREIGN KEY ("factionHubId") REFERENCES "FactionHub" (id);

-- Event
ALTER TABLE "Event"
  ADD CONSTRAINT "FK_Faction_TO_Event"
    FOREIGN KEY ("factionId") REFERENCES "Faction" (id);

ALTER TABLE "Event"
  ADD CONSTRAINT "FK_FactionHub_TO_Event"
    FOREIGN KEY ("factionHubId") REFERENCES "FactionHub" (id);

ALTER TABLE "Event"
  ADD CONSTRAINT "FK_EventType_TO_Event"
    FOREIGN KEY ("eventTypeId") REFERENCES "EventType" (id);

ALTER TABLE "Event"
  ADD CONSTRAINT "FK_User_TO_Event"
    FOREIGN KEY ("hostUserId") REFERENCES "User" (id);

-- EventButton
ALTER TABLE "EventButton"
  ADD CONSTRAINT "FK_Faction_TO_EventButton"
    FOREIGN KEY ("factionId") REFERENCES "Faction" (id);

ALTER TABLE "EventButton"
  ADD CONSTRAINT "FK_FactionHub_TO_EventButton"
    FOREIGN KEY ("factionHubId") REFERENCES "FactionHub" (id);

ALTER TABLE "EventButton"
  ADD CONSTRAINT "FK_Rank_TO_EventButton"
    FOREIGN KEY ("requiredRankId") REFERENCES "Rank" (id);

-- EventRSVP
ALTER TABLE "EventRSVP"
  ADD CONSTRAINT "FK_Event_TO_EventRSVP"
    FOREIGN KEY ("eventId") REFERENCES "Event" (id);

ALTER TABLE "EventRSVP"
  ADD CONSTRAINT "FK_User_TO_EventRSVP"
    FOREIGN KEY ("userId") REFERENCES "User" (id);

ALTER TABLE "EventRSVP"
  ADD CONSTRAINT "FK_EventButton_TO_EventRSVP"
    FOREIGN KEY ("eventButtonId") REFERENCES "EventButton" (id);

-- EventLog
ALTER TABLE "EventLog"
  ADD CONSTRAINT "FK_Event_TO_EventLog"
    FOREIGN KEY ("eventId") REFERENCES "Event" (id);

ALTER TABLE "EventLog"
  ADD CONSTRAINT "FK_Faction_TO_EventLog"
    FOREIGN KEY ("factionId") REFERENCES "Faction" (id);

ALTER TABLE "EventLog"
  ADD CONSTRAINT "FK_FactionHub_TO_EventLog"
    FOREIGN KEY ("factionHubId") REFERENCES "FactionHub" (id);

ALTER TABLE "EventLog"
  ADD CONSTRAINT "FK_User_TO_EventLog"
    FOREIGN KEY ("loggedBy") REFERENCES "User" (id);

-- EventAttendance
ALTER TABLE "EventAttendance"
  ADD CONSTRAINT "FK_EventLog_TO_EventAttendance"
    FOREIGN KEY ("eventLogId") REFERENCES "EventLog" (id);

ALTER TABLE "EventAttendance"
  ADD CONSTRAINT "FK_User_TO_EventAttendance"
    FOREIGN KEY ("userId") REFERENCES "User" (id);

-- EventRequest
ALTER TABLE "EventRequest"
  ADD CONSTRAINT "FK_Faction_TO_EventRequest"
    FOREIGN KEY ("factionId") REFERENCES "Faction" (id);

ALTER TABLE "EventRequest"
  ADD CONSTRAINT "FK_FactionHub_TO_EventRequest"
    FOREIGN KEY ("factionHubId") REFERENCES "FactionHub" (id);

ALTER TABLE "EventRequest"
  ADD CONSTRAINT "FK_User_TO_EventRequest"
    FOREIGN KEY ("requestedBy") REFERENCES "User" (id);

ALTER TABLE "EventRequest"
  ADD CONSTRAINT "FK_EventType_TO_EventRequest"
    FOREIGN KEY ("eventTypeId") REFERENCES "EventType" (id);

ALTER TABLE "EventRequest"
  ADD CONSTRAINT "FK_User_TO_EventRequest1"
    FOREIGN KEY ("reviewedBy") REFERENCES "User" (id);

ALTER TABLE "EventRequest"
  ADD CONSTRAINT "FK_Event_TO_EventRequest"
    FOREIGN KEY ("eventId") REFERENCES "Event" (id);

-- WelcomeConfig
ALTER TABLE "WelcomeConfig"
  ADD CONSTRAINT "FK_Faction_TO_WelcomeConfig"
    FOREIGN KEY ("factionId") REFERENCES "Faction" (id);

ALTER TABLE "WelcomeConfig"
  ADD CONSTRAINT "FK_FactionHub_TO_WelcomeConfig"
    FOREIGN KEY ("factionHubId") REFERENCES "FactionHub" (id);

ALTER TABLE "WelcomeConfig"
  ADD CONSTRAINT "FK_EmbedTemplate_TO_WelcomeConfig"
    FOREIGN KEY ("embedTemplateId") REFERENCES "EmbedTemplate" (id);

ALTER TABLE "WelcomeConfig"
  ADD CONSTRAINT "FK_TextTemplate_TO_WelcomeConfig"
    FOREIGN KEY ("textTemplateId") REFERENCES "TextTemplate" (id);

ALTER TABLE "WelcomeConfig"
  ADD CONSTRAINT "FK_ContainerTemplate_TO_WelcomeConfig"
    FOREIGN KEY ("containerTemplateId") REFERENCES "ContainerTemplate" (id);

-- ReactionRole
ALTER TABLE "ReactionRole"
  ADD CONSTRAINT "FK_ContainerTemplate_TO_ReactionRole"
    FOREIGN KEY ("containerTemplateId") REFERENCES "ContainerTemplate" (id);

ALTER TABLE "ReactionRole"
  ADD CONSTRAINT "FK_EmbedTemplate_TO_ReactionRole"
    FOREIGN KEY ("embedTemplateId") REFERENCES "EmbedTemplate" (id);

ALTER TABLE "ReactionRole"
  ADD CONSTRAINT "FK_TextTemplate_TO_ReactionRole"
    FOREIGN KEY ("textTemplateId") REFERENCES "TextTemplate" (id);

-- ScheduledMessage
ALTER TABLE "ScheduledMessage"
  ADD CONSTRAINT "FK_Faction_TO_ScheduledMessage"
    FOREIGN KEY ("factionId") REFERENCES "Faction" (id);

ALTER TABLE "ScheduledMessage"
  ADD CONSTRAINT "FK_FactionHub_TO_ScheduledMessage"
    FOREIGN KEY ("factionHubId") REFERENCES "FactionHub" (id);

ALTER TABLE "ScheduledMessage"
  ADD CONSTRAINT "FK_EmbedTemplate_TO_ScheduledMessage"
    FOREIGN KEY ("embedTemplateId") REFERENCES "EmbedTemplate" (id);

ALTER TABLE "ScheduledMessage"
  ADD CONSTRAINT "FK_TextTemplate_TO_ScheduledMessage"
    FOREIGN KEY ("textTemplateId") REFERENCES "TextTemplate" (id);

ALTER TABLE "ScheduledMessage"
  ADD CONSTRAINT "FK_ContainerTemplate_TO_ScheduledMessage"
    FOREIGN KEY ("containerTemplateId") REFERENCES "ContainerTemplate" (id);

ALTER TABLE "ScheduledMessage"
  ADD CONSTRAINT "FK_User_TO_ScheduledMessage"
    FOREIGN KEY ("createdByUserId") REFERENCES "User" (id);

-- FactionBlacklist
ALTER TABLE "FactionBlacklist"
  ADD CONSTRAINT "FK_Faction_TO_FactionBlacklist"
    FOREIGN KEY ("factionId") REFERENCES "Faction" (id);

ALTER TABLE "FactionBlacklist"
  ADD CONSTRAINT "FK_User_TO_FactionBlacklist"
    FOREIGN KEY ("issuedBy") REFERENCES "User" (id);

-- FactionWarning
ALTER TABLE "FactionWarning"
  ADD CONSTRAINT "FK_Faction_TO_FactionWarning"
    FOREIGN KEY ("factionId") REFERENCES "Faction" (id);

ALTER TABLE "FactionWarning"
  ADD CONSTRAINT "FK_User_TO_FactionWarning"
    FOREIGN KEY ("issuedBy") REFERENCES "User" (id);

-- UserBlacklist
ALTER TABLE "UserBlacklist"
  ADD CONSTRAINT "FK_User_TO_UserBlacklist"
    FOREIGN KEY ("userId") REFERENCES "User" (id);

ALTER TABLE "UserBlacklist"
  ADD CONSTRAINT "FK_User_TO_UserBlacklist1"
    FOREIGN KEY ("issuedBy") REFERENCES "User" (id);

-- UserWarning
ALTER TABLE "UserWarning"
  ADD CONSTRAINT "FK_User_TO_UserWarning"
    FOREIGN KEY ("userId") REFERENCES "User" (id);

ALTER TABLE "UserWarning"
  ADD CONSTRAINT "FK_User_TO_UserWarning1"
    FOREIGN KEY ("issuedBy") REFERENCES "User" (id);

-- Punishment
ALTER TABLE "Punishment"
  ADD CONSTRAINT "FK_Faction_TO_Punishment"
    FOREIGN KEY ("factionId") REFERENCES "Faction" (id);

ALTER TABLE "Punishment"
  ADD CONSTRAINT "FK_FactionHub_TO_Punishment"
    FOREIGN KEY ("factionHubId") REFERENCES "FactionHub" (id);

ALTER TABLE "Punishment"
  ADD CONSTRAINT "FK_User_TO_Punishment"
    FOREIGN KEY ("userId") REFERENCES "User" (id);

ALTER TABLE "Punishment"
  ADD CONSTRAINT "FK_User_TO_Punishment1"
    FOREIGN KEY ("issuedBy") REFERENCES "User" (id);

ALTER TABLE "Punishment"
  ADD CONSTRAINT "FK_FactionBlacklist_TO_Punishment"
    FOREIGN KEY ("factionBlacklistId") REFERENCES "FactionBlacklist" (id);

ALTER TABLE "Punishment"
  ADD CONSTRAINT "FK_FactionWarning_TO_Punishment"
    FOREIGN KEY ("factionWarningId") REFERENCES "FactionWarning" (id);

ALTER TABLE "Punishment"
  ADD CONSTRAINT "FK_UserBlacklist_TO_Punishment"
    FOREIGN KEY ("userBlacklistId") REFERENCES "UserBlacklist" (id);

ALTER TABLE "Punishment"
  ADD CONSTRAINT "FK_UserWarning_TO_Punishment"
    FOREIGN KEY ("userWarningId") REFERENCES "UserWarning" (id);

ALTER TABLE "Punishment"
  ADD CONSTRAINT "FK_Punishment_TO_Punishment_parent"
    FOREIGN KEY ("parentPunishmentId") REFERENCES "Punishment" (id);

-- PunishmentNotification
ALTER TABLE "PunishmentNotification"
  ADD CONSTRAINT "FK_Punishment_TO_PunishmentNotification"
    FOREIGN KEY ("punishmentId") REFERENCES "Punishment" (id);

ALTER TABLE "PunishmentNotification"
  ADD CONSTRAINT "FK_Faction_TO_PunishmentNotification"
    FOREIGN KEY ("factionId") REFERENCES "Faction" (id);

ALTER TABLE "PunishmentNotification"
  ADD CONSTRAINT "FK_FactionHub_TO_PunishmentNotification"
    FOREIGN KEY ("factionHubId") REFERENCES "FactionHub" (id);

ALTER TABLE "PunishmentNotification"
  ADD CONSTRAINT "FK_User_TO_PunishmentNotification"
    FOREIGN KEY ("userId") REFERENCES "User" (id);

ALTER TABLE "PunishmentNotification"
  ADD CONSTRAINT "FK_Punishment_TO_PunishmentNotification_action"
    FOREIGN KEY ("actionPunishmentId") REFERENCES "Punishment" (id);

ALTER TABLE "PunishmentNotification"
  ADD CONSTRAINT "FK_User_TO_PunishmentNotification_reviewer"
    FOREIGN KEY ("reviewedBy") REFERENCES "User" (id);

-- PunishmentNotificationConfig
ALTER TABLE "PunishmentNotificationConfig"
  ADD CONSTRAINT "FK_Faction_TO_PunishmentNotificationConfig"
    FOREIGN KEY ("factionId") REFERENCES "Faction" (id);

ALTER TABLE "PunishmentNotificationConfig"
  ADD CONSTRAINT "FK_FactionHub_TO_PunishmentNotificationConfig"
    FOREIGN KEY ("factionHubId") REFERENCES "FactionHub" (id);

-- AutoModerationConfig
ALTER TABLE "AutoModerationConfig"
  ADD CONSTRAINT "FK_Faction_TO_AutoModerationConfig"
    FOREIGN KEY ("factionId") REFERENCES "Faction" (id);

ALTER TABLE "AutoModerationConfig"
  ADD CONSTRAINT "FK_FactionHub_TO_AutoModerationConfig"
    FOREIGN KEY ("factionHubId") REFERENCES "FactionHub" (id);

-- CrossFactionCheck
ALTER TABLE "CrossFactionCheck"
  ADD CONSTRAINT "FK_Faction_TO_CrossFactionCheck"
    FOREIGN KEY ("factionId") REFERENCES "Faction" (id);

ALTER TABLE "CrossFactionCheck"
  ADD CONSTRAINT "FK_FactionHub_TO_CrossFactionCheck"
    FOREIGN KEY ("factionHubId") REFERENCES "FactionHub" (id);

ALTER TABLE "CrossFactionCheck"
  ADD CONSTRAINT "FK_User_TO_CrossFactionCheck_checker"
    FOREIGN KEY ("checkedBy") REFERENCES "User" (id);

ALTER TABLE "CrossFactionCheck"
  ADD CONSTRAINT "FK_User_TO_CrossFactionCheck_target"
    FOREIGN KEY ("userId") REFERENCES "User" (id);

ALTER TABLE "CrossFactionCheck"
  ADD CONSTRAINT "FK_Punishment_TO_CrossFactionCheck"
    FOREIGN KEY ("resultPunishmentId") REFERENCES "Punishment" (id);

-- PunishmentAppeal
ALTER TABLE "PunishmentAppeal"
  ADD CONSTRAINT "FK_Punishment_TO_PunishmentAppeal"
    FOREIGN KEY ("punishmentId") REFERENCES "Punishment" (id);

ALTER TABLE "PunishmentAppeal"
  ADD CONSTRAINT "FK_User_TO_PunishmentAppeal"
    FOREIGN KEY ("userId") REFERENCES "User" (id);

ALTER TABLE "PunishmentAppeal"
  ADD CONSTRAINT "FK_User_TO_PunishmentAppeal_reviewer"
    FOREIGN KEY ("reviewedBy") REFERENCES "User" (id);

-- UserPoints
ALTER TABLE "UserPoints"
  ADD CONSTRAINT "FK_FactionUser_TO_UserPoints"
    FOREIGN KEY ("factionUserId") REFERENCES "FactionUser" (id);

ALTER TABLE "UserPoints"
  ADD CONSTRAINT "FK_FactionHubUser_TO_UserPoints"
    FOREIGN KEY ("factionHubUserId") REFERENCES "FactionHubUser" (id);

-- PointTransaction
ALTER TABLE "PointTransaction"
  ADD CONSTRAINT "FK_UserPoints_TO_PointTransaction"
    FOREIGN KEY ("userPointsId") REFERENCES "UserPoints" (id);

ALTER TABLE "PointTransaction"
  ADD CONSTRAINT "FK_EventLog_TO_PointTransaction"
    FOREIGN KEY ("eventLogId") REFERENCES "EventLog" (id);

ALTER TABLE "PointTransaction"
  ADD CONSTRAINT "FK_User_TO_PointTransaction"
    FOREIGN KEY ("grantedBy") REFERENCES "User" (id);

-- PromotionThreshold
ALTER TABLE "PromotionThreshold"
  ADD CONSTRAINT "FK_Rank_TO_PromotionThreshold"
    FOREIGN KEY ("rankId") REFERENCES "Rank" (id);

-- PromotionFlag
ALTER TABLE "PromotionFlag"
  ADD CONSTRAINT "FK_FactionUser_TO_PromotionFlag"
    FOREIGN KEY ("factionUserId") REFERENCES "FactionUser" (id);

ALTER TABLE "PromotionFlag"
  ADD CONSTRAINT "FK_FactionHubUser_TO_PromotionFlag"
    FOREIGN KEY ("factionHubUserId") REFERENCES "FactionHubUser" (id);

ALTER TABLE "PromotionFlag"
  ADD CONSTRAINT "FK_Rank_TO_PromotionFlag"
    FOREIGN KEY ("currentRankId") REFERENCES "Rank" (id);

ALTER TABLE "PromotionFlag"
  ADD CONSTRAINT "FK_User_TO_PromotionFlag"
    FOREIGN KEY ("reviewedBy") REFERENCES "User" (id);

-- PromoLock
ALTER TABLE "PromoLock"
  ADD CONSTRAINT "FK_FactionUser_TO_PromoLock"
    FOREIGN KEY ("factionUserId") REFERENCES "FactionUser" (id);

ALTER TABLE "PromoLock"
  ADD CONSTRAINT "FK_FactionHubUser_TO_PromoLock"
    FOREIGN KEY ("factionHubUserId") REFERENCES "FactionHubUser" (id);

ALTER TABLE "PromoLock"
  ADD CONSTRAINT "FK_User_TO_PromoLock"
    FOREIGN KEY ("lockedBy") REFERENCES "User" (id);

-- Stats FKs
ALTER TABLE "UserStats"
  ADD CONSTRAINT "FK_User_TO_UserStats"
    FOREIGN KEY ("userId") REFERENCES "User" (id);

ALTER TABLE "FactionStats"
  ADD CONSTRAINT "FK_Faction_TO_FactionStats"
    FOREIGN KEY ("factionId") REFERENCES "Faction" (id);

ALTER TABLE "FactionHubStats"
  ADD CONSTRAINT "FK_FactionHub_TO_FactionHubStats"
    FOREIGN KEY ("factionHubId") REFERENCES "FactionHub" (id);

ALTER TABLE "UserDailyStats"
  ADD CONSTRAINT "FK_User_TO_UserDailyStats"
    FOREIGN KEY ("userId") REFERENCES "User" (id);

ALTER TABLE "GuildDailyStats"
  ADD CONSTRAINT "FK_Faction_TO_GuildDailyStats"
    FOREIGN KEY ("factionId") REFERENCES "Faction" (id);

ALTER TABLE "FactionHubDailyStats"
  ADD CONSTRAINT "FK_FactionHub_TO_FactionHubDailyStats"
    FOREIGN KEY ("factionHubId") REFERENCES "FactionHub" (id);

-- ============================================================
-- INDEXES for new moderation tables
-- ============================================================

CREATE INDEX "idx_punishment_notification_faction" ON "PunishmentNotification" ("factionId", status);
CREATE INDEX "idx_punishment_notification_hub" ON "PunishmentNotification" ("factionHubId", status);
CREATE INDEX "idx_punishment_notification_user" ON "PunishmentNotification" ("userId");
CREATE INDEX "idx_punishment_notification_punishment" ON "PunishmentNotification" ("punishmentId");
CREATE INDEX "idx_cross_faction_check_faction" ON "CrossFactionCheck" ("factionId");
CREATE INDEX "idx_cross_faction_check_hub" ON "CrossFactionCheck" ("factionHubId");
CREATE INDEX "idx_cross_faction_check_user" ON "CrossFactionCheck" ("userId");
CREATE INDEX "idx_punishment_appeal_punishment" ON "PunishmentAppeal" ("punishmentId");
CREATE INDEX "idx_punishment_parent" ON "Punishment" ("parentPunishmentId");
CREATE INDEX "idx_punishment_source" ON "Punishment" (source);