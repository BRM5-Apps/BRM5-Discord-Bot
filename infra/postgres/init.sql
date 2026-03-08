
CREATE TABLE ContainerTemplate
(
  id           uuid         NOT NULL GENERATED ALWAYS AS IDENTITY,
  factionId    uuid         DEFAULT NULL,
  factionHubId uuid         DEFAULT NULL,
  name         VARCHAR(100) NOT NULL,
  content      JSONB        NOT NULL,
  createdBy    uuid         DEFAULT NULL,
  createdAt    TIMESTAMP    NOT NULL,
  updatedAt    TIMESTAMP    NOT NULL,
  PRIMARY KEY (id)
);

COMMENT ON TABLE ContainerTemplate IS 'Reusable Discord Components V2 container templates per faction/hub';

COMMENT ON COLUMN ContainerTemplate.id IS 'Primary key';

COMMENT ON COLUMN ContainerTemplate.factionId IS 'FK to Faction (null if hub template)';

COMMENT ON COLUMN ContainerTemplate.factionHubId IS 'FK to FactionHub (null if faction template)';

COMMENT ON COLUMN ContainerTemplate.name IS 'Template name for easy identification';

COMMENT ON COLUMN ContainerTemplate.content IS 'Container component structure as JSON';

COMMENT ON COLUMN ContainerTemplate.createdBy IS 'FK to User who created this template';

COMMENT ON COLUMN ContainerTemplate.createdAt IS 'Record creation timestamp';

COMMENT ON COLUMN ContainerTemplate.updatedAt IS 'Record last update timestamp';

CREATE TABLE EmbedTemplate
(
  id           uuid         NOT NULL GENERATED ALWAYS AS IDENTITY,
  factionId    uuid         DEFAULT NULL,
  factionHubId uuid         DEFAULT NULL,
  name         VARCHAR(100) NOT NULL,
  content      JSONB        NOT NULL,
  createdBy    uuid         DEFAULT NULL,
  createdAt    TIMESTAMP    NOT NULL,
  updatedAt    TIMESTAMP    NOT NULL,
  PRIMARY KEY (id)
);

COMMENT ON TABLE EmbedTemplate IS 'Reusable embed templates per faction/hub';

COMMENT ON COLUMN EmbedTemplate.id IS 'Primary key';

COMMENT ON COLUMN EmbedTemplate.factionId IS 'FK to Faction (null if hub template)';

COMMENT ON COLUMN EmbedTemplate.factionHubId IS 'FK to FactionHub (null if faction template)';

COMMENT ON COLUMN EmbedTemplate.name IS 'Template name for easy identification';

COMMENT ON COLUMN EmbedTemplate.content IS 'Full embed content as JSON (title, description, fields, color, images, etc.)';

COMMENT ON COLUMN EmbedTemplate.createdBy IS 'FK to User who created this template';

COMMENT ON COLUMN EmbedTemplate.createdAt IS 'Record creation timestamp';

COMMENT ON COLUMN EmbedTemplate.updatedAt IS 'Record last update timestamp';

CREATE TABLE Event
(
  id               uuid         NOT NULL GENERATED ALWAYS AS IDENTITY,
  factionId        uuid         DEFAULT NULL,
  factionHubId     uuid         DEFAULT NULL,
  eventTypeId      uuid         DEFAULT NULL,
  title            VARCHAR(200) NOT NULL,
  description      TEXT         DEFAULT NULL,
  scheduledStart   TIMESTAMPTZ  NOT NULL,
  scheduledEnd     TIMESTAMPTZ  DEFAULT NULL,
  hostUserId       uuid         DEFAULT NULL,
  channelId        BIGINT       DEFAULT NULL,
  vcChannelId      BIGINT       DEFAULT NULL,
  messageId        BIGINT       DEFAULT NULL,
  threadId         BIGINT       DEFAULT NULL,
  googleCalendarId VARCHAR(255) DEFAULT NULL,
  status           VARCHAR(20)  NOT NULL DEFAULT scheduled,
  createdAt        TIMESTAMP    NOT NULL,
  updatedAt        TIMESTAMP    NOT NULL,
  PRIMARY KEY (id)
);

COMMENT ON TABLE Event IS 'Scheduled events for factions and hubs';

COMMENT ON COLUMN Event.id IS 'Primary key';

COMMENT ON COLUMN Event.factionId IS 'FK to Faction (null if hub event)';

COMMENT ON COLUMN Event.factionHubId IS 'FK to FactionHub (null if faction event)';

COMMENT ON COLUMN Event.eventTypeId IS 'FK to EventType (nullable)';

COMMENT ON COLUMN Event.title IS 'Event title';

COMMENT ON COLUMN Event.description IS 'Event description';

COMMENT ON COLUMN Event.scheduledStart IS 'When the event is scheduled to begin';

COMMENT ON COLUMN Event.scheduledEnd IS 'When the event is scheduled to end';

COMMENT ON COLUMN Event.hostUserId IS 'FK to User who is hosting';

COMMENT ON COLUMN Event.channelId IS 'Discord channel ID where event is posted';

COMMENT ON COLUMN Event.vcChannelId IS 'Discord VC channel ID for the event';

COMMENT ON COLUMN Event.messageId IS 'Discord message ID of the event post';

COMMENT ON COLUMN Event.threadId IS 'Discord thread ID if auto-threading enabled';

COMMENT ON COLUMN Event.googleCalendarId IS 'Google Calendar event ID for sync';

COMMENT ON COLUMN Event.status IS 'Event status: scheduled, active, completed, cancelled';

COMMENT ON COLUMN Event.createdAt IS 'Record creation timestamp';

COMMENT ON COLUMN Event.updatedAt IS 'Record last update timestamp';

CREATE TABLE EventAttendance
(
  id                uuid        NOT NULL GENERATED ALWAYS AS IDENTITY,
  eventLogId        uuid        NOT NULL,
  userId            uuid        NOT NULL,
  joinedVcAt        TIMESTAMPTZ DEFAULT NULL,
  leftVcAt          TIMESTAMPTZ DEFAULT NULL,
  totalSeconds      INT         DEFAULT NULL,
  attendancePercent INT         DEFAULT NULL,
  metThreshold      BOOLEAN     NOT NULL DEFAULT false,
  createdAt         TIMESTAMP   NOT NULL,
  PRIMARY KEY (id)
);

COMMENT ON TABLE EventAttendance IS 'Per-user attendance for a logged event';

COMMENT ON COLUMN EventAttendance.id IS 'Primary key';

COMMENT ON COLUMN EventAttendance.eventLogId IS 'FK to EventLog';

COMMENT ON COLUMN EventAttendance.userId IS 'FK to User';

COMMENT ON COLUMN EventAttendance.joinedVcAt IS 'When user joined the VC';

COMMENT ON COLUMN EventAttendance.leftVcAt IS 'When user left the VC';

COMMENT ON COLUMN EventAttendance.totalSeconds IS 'Total seconds in VC during event';

COMMENT ON COLUMN EventAttendance.attendancePercent IS 'Percentage of event duration attended';

COMMENT ON COLUMN EventAttendance.metThreshold IS 'Whether this user met the minimum threshold';

COMMENT ON COLUMN EventAttendance.createdAt IS 'Record creation timestamp';

CREATE TABLE EventButton
(
  id             uuid        NOT NULL GENERATED ALWAYS AS IDENTITY,
  factionId      uuid        DEFAULT NULL,
  factionHubId   uuid        DEFAULT NULL,
  label          VARCHAR(50) NOT NULL,
  emoji          VARCHAR(20) DEFAULT NULL,
  style          VARCHAR(10) NOT NULL DEFAULT primary,
  maxSlots       INT         DEFAULT NULL,
  requiredRankId uuid        DEFAULT NULL,
  isDefault      BOOLEAN     NOT NULL DEFAULT true,
  sortOrder      INT         NOT NULL DEFAULT 0,
  createdAt      TIMESTAMP   NOT NULL,
  PRIMARY KEY (id)
);

COMMENT ON TABLE EventButton IS 'Configurable RSVP buttons per faction/hub';

COMMENT ON COLUMN EventButton.id IS 'Primary key';

COMMENT ON COLUMN EventButton.factionId IS 'FK to Faction (null if hub buttons)';

COMMENT ON COLUMN EventButton.factionHubId IS 'FK to FactionHub (null if faction buttons)';

COMMENT ON COLUMN EventButton.label IS 'Button label text (e.g. Coming, Not Coming)';

COMMENT ON COLUMN EventButton.emoji IS 'Optional emoji for the button';

COMMENT ON COLUMN EventButton.style IS 'Discord button style: primary, secondary, success, danger';

COMMENT ON COLUMN EventButton.maxSlots IS 'Max number of people who can select this (null=unlimited)';

COMMENT ON COLUMN EventButton.requiredRankId IS 'FK to Rank required to use this button (null=anyone)';

COMMENT ON COLUMN EventButton.isDefault IS 'Whether this is a default button or custom (premium)';

COMMENT ON COLUMN EventButton.sortOrder IS 'Display order of the button';

COMMENT ON COLUMN EventButton.createdAt IS 'Record creation timestamp';

CREATE TABLE EventLog
(
  id               uuid        NOT NULL GENERATED ALWAYS AS IDENTITY,
  eventId          uuid        DEFAULT NULL,
  factionId        uuid        DEFAULT NULL,
  factionHubId     uuid        DEFAULT NULL,
  loggedBy         uuid        NOT NULL,
  vcChannelId      BIGINT      DEFAULT NULL,
  eventStartedAt   TIMESTAMPTZ NOT NULL,
  eventEndedAt     TIMESTAMPTZ NOT NULL,
  thresholdPercent INT         NOT NULL DEFAULT 50,
  createdAt        TIMESTAMP   NOT NULL,
  PRIMARY KEY (id)
);

COMMENT ON TABLE EventLog IS 'Created when /log or /end-event is run';

COMMENT ON COLUMN EventLog.id IS 'Primary key';

COMMENT ON COLUMN EventLog.eventId IS 'FK to Event (null if ad-hoc log)';

COMMENT ON COLUMN EventLog.factionId IS 'FK to Faction';

COMMENT ON COLUMN EventLog.factionHubId IS 'FK to FactionHub (for hub events forwarded to factions)';

COMMENT ON COLUMN EventLog.loggedBy IS 'FK to User who ran /log or /end-event';

COMMENT ON COLUMN EventLog.vcChannelId IS 'Discord VC channel ID that was logged';

COMMENT ON COLUMN EventLog.eventStartedAt IS 'When the event actually started';

COMMENT ON COLUMN EventLog.eventEndedAt IS 'When the command was run (event end)';

COMMENT ON COLUMN EventLog.thresholdPercent IS 'Attendance threshold used for this log';

COMMENT ON COLUMN EventLog.createdAt IS 'Record creation timestamp';

CREATE TABLE EventRequest
(
  id            uuid        NOT NULL GENERATED ALWAYS AS IDENTITY,
  factionId     uuid        DEFAULT NULL,
  factionHubId  uuid        DEFAULT NULL,
  requestedBy   uuid        NOT NULL,
  eventTypeId   uuid        DEFAULT NULL,
  preferredDate TIMESTAMPTZ NOT NULL,
  description   TEXT        DEFAULT NULL,
  status        VARCHAR(20) NOT NULL DEFAULT pending,
  reviewedBy    uuid        DEFAULT NULL,
  reviewedAt    TIMESTAMP   DEFAULT NULL,
  reviewNote    TEXT        DEFAULT NULL,
  eventId       uuid        DEFAULT NULL,
  messageId     BIGINT      DEFAULT NULL,
  createdAt     TIMESTAMP   NOT NULL,
  updatedAt     TIMESTAMP   NOT NULL,
  PRIMARY KEY (id)
);

COMMENT ON TABLE EventRequest IS 'Members request events, reviewed by NCO/HR/HC';

COMMENT ON COLUMN EventRequest.id IS 'Primary key';

COMMENT ON COLUMN EventRequest.factionId IS 'FK to Faction (null if hub request)';

COMMENT ON COLUMN EventRequest.factionHubId IS 'FK to FactionHub (null if faction request)';

COMMENT ON COLUMN EventRequest.requestedBy IS 'FK to User who submitted the request';

COMMENT ON COLUMN EventRequest.eventTypeId IS 'FK to EventType requested';

COMMENT ON COLUMN EventRequest.preferredDate IS 'Preferred date/time (auto-converted from user timezone)';

COMMENT ON COLUMN EventRequest.description IS 'Additional info about the request';

COMMENT ON COLUMN EventRequest.status IS 'Status: pending, approved, denied';

COMMENT ON COLUMN EventRequest.reviewedBy IS 'FK to User who approved/denied';

COMMENT ON COLUMN EventRequest.reviewedAt IS 'When it was reviewed';

COMMENT ON COLUMN EventRequest.reviewNote IS 'Note from reviewer';

COMMENT ON COLUMN EventRequest.eventId IS 'FK to Event created on approval (null until approved)';

COMMENT ON COLUMN EventRequest.messageId IS 'Discord message ID of the request embed/container';

COMMENT ON COLUMN EventRequest.createdAt IS 'When the request was submitted';

COMMENT ON COLUMN EventRequest.updatedAt IS 'Last update timestamp';

CREATE TABLE EventRSVP
(
  id            uuid      NOT NULL GENERATED ALWAYS AS IDENTITY,
  eventId       uuid      NOT NULL,
  userId        uuid      NOT NULL,
  eventButtonId uuid      NOT NULL,
  respondedAt   TIMESTAMP NOT NULL,
  updatedAt     TIMESTAMP NOT NULL,
  PRIMARY KEY (id)
);

COMMENT ON TABLE EventRSVP IS 'Tracks user responses to event polls';

COMMENT ON COLUMN EventRSVP.id IS 'Primary key';

COMMENT ON COLUMN EventRSVP.eventId IS 'FK to Event';

COMMENT ON COLUMN EventRSVP.userId IS 'FK to User who responded';

COMMENT ON COLUMN EventRSVP.eventButtonId IS 'FK to EventButton they selected';

COMMENT ON COLUMN EventRSVP.respondedAt IS 'When the user responded';

COMMENT ON COLUMN EventRSVP.updatedAt IS 'Last time they changed their response';

CREATE TABLE EventType
(
  id            uuid         NOT NULL GENERATED ALWAYS AS IDENTITY,
  factionId     uuid         DEFAULT NULL,
  factionHubId  uuid         DEFAULT NULL,
  name          VARCHAR(100) NOT NULL,
  description   VARCHAR(500) DEFAULT NULL,
  defaultPoints INT          NOT NULL DEFAULT 1,
  createdAt     TIMESTAMP    NOT NULL,
  PRIMARY KEY (id)
);

COMMENT ON TABLE EventType IS 'Configurable event types per faction/hub (e.g. Training, Patrol, Rally)';

COMMENT ON COLUMN EventType.id IS 'Primary key';

COMMENT ON COLUMN EventType.factionId IS 'FK to Faction (null if hub type)';

COMMENT ON COLUMN EventType.factionHubId IS 'FK to FactionHub (null if faction type)';

COMMENT ON COLUMN EventType.name IS 'Event type name';

COMMENT ON COLUMN EventType.description IS 'Description of this event type';

COMMENT ON COLUMN EventType.defaultPoints IS 'Default points awarded for attending this type';

COMMENT ON COLUMN EventType.createdAt IS 'Record creation timestamp';

CREATE TABLE Faction
(
  id          uuid        NOT NULL GENERATED ALWAYS AS IDENTITY,
  guildId     INT         NOT NULL,
  ownerId     uuid        NOT NULL,
  naam        VARCHAR(50) NOT NULL,
  description TEXT       ,
  hasPremium  BOOLEAN     NOT NULL,
  PRIMARY KEY (id)
);

COMMENT ON COLUMN Faction.id IS 'Primary key';

COMMENT ON COLUMN Faction.guildId IS 'Discord server (guild) snowflake ID';

COMMENT ON COLUMN Faction.ownerId IS 'FK to User who owns this faction';

COMMENT ON COLUMN Faction.naam IS 'Display name of the Faction';

COMMENT ON COLUMN Faction.description IS 'Description of the Faction';

COMMENT ON COLUMN Faction.hasPremium IS 'Whether this faction has premium features enabled';

CREATE TABLE FactionConfig
(
  id                       uuid      NOT NULL GENERATED ALWAYS AS IDENTITY,
  factionId                uuid      NOT NULL,
  eventAttendanceThreshold INT       NOT NULL DEFAULT 50,
  autoThreadEvents         BOOLEAN   NOT NULL DEFAULT false,
  createdAt                TIMESTAMP NOT NULL,
  updatedAt                TIMESTAMP NOT NULL,
  PRIMARY KEY (id)
);

COMMENT ON TABLE FactionConfig IS 'Configurable settings per faction';

COMMENT ON COLUMN FactionConfig.id IS 'Primary key';

COMMENT ON COLUMN FactionConfig.factionId IS 'FK to Faction';

COMMENT ON COLUMN FactionConfig.eventAttendanceThreshold IS 'Minimum VC attendance percentage to count (default 50)';

COMMENT ON COLUMN FactionConfig.autoThreadEvents IS 'Auto-create threads for events';

COMMENT ON COLUMN FactionConfig.createdAt IS 'Record creation timestamp';

COMMENT ON COLUMN FactionConfig.updatedAt IS 'Record last update timestamp';

CREATE TABLE FactionGenre
(
  id        uuid NOT NULL GENERATED ALWAYS AS IDENTITY,
  factionId uuid NOT NULL,
  genreId   uuid NOT NULL,
  PRIMARY KEY (id)
);

COMMENT ON COLUMN FactionGenre.id IS 'Primary key';

COMMENT ON COLUMN FactionGenre.factionId IS 'FK to Faction';

COMMENT ON COLUMN FactionGenre.genreId IS 'FK to Genre';

CREATE TABLE FactionHub
(
  id          uuid         NOT NULL GENERATED ALWAYS AS IDENTITY,
  guildId     INT          NOT NULL,
  ownerId     uuid         NOT NULL,
  naam        VARCHAR(100) NOT NULL,
  description VARCHAR(500),
  hasPremium  BOOLEAN      NOT NULL,
  PRIMARY KEY (id)
);

COMMENT ON COLUMN FactionHub.id IS 'Primary key';

COMMENT ON COLUMN FactionHub.guildId IS 'Discord server (guild) snowflake ID';

COMMENT ON COLUMN FactionHub.ownerId IS 'FK to User who owns this hub';

COMMENT ON COLUMN FactionHub.naam IS 'Display name of the FactionHub';

COMMENT ON COLUMN FactionHub.description IS 'Description of the FactionHub (max 500 chars)';

COMMENT ON COLUMN FactionHub.hasPremium IS 'Whether this hub has premium features enabled';

CREATE TABLE FactionHubConfig
(
  id                       uuid      NOT NULL GENERATED ALWAYS AS IDENTITY,
  factionHubId             uuid      NOT NULL,
  eventAttendanceThreshold INT       NOT NULL DEFAULT 50,
  autoThreadEvents         BOOLEAN   NOT NULL DEFAULT false,
  createdAt                TIMESTAMP NOT NULL,
  updatedAt                TIMESTAMP NOT NULL,
  PRIMARY KEY (id)
);

COMMENT ON TABLE FactionHubConfig IS 'Configurable settings per faction hub';

COMMENT ON COLUMN FactionHubConfig.id IS 'Primary key';

COMMENT ON COLUMN FactionHubConfig.factionHubId IS 'FK to FactionHub';

COMMENT ON COLUMN FactionHubConfig.eventAttendanceThreshold IS 'Minimum VC attendance percentage to count (default 50)';

COMMENT ON COLUMN FactionHubConfig.autoThreadEvents IS 'Auto-create threads for events';

COMMENT ON COLUMN FactionHubConfig.createdAt IS 'Record creation timestamp';

COMMENT ON COLUMN FactionHubConfig.updatedAt IS 'Record last update timestamp';

CREATE TABLE FactionHubDailyStats
(
  id                uuid        NOT NULL GENERATED ALWAYS AS IDENTITY,
  factionHubId      uuid        NOT NULL,
  dateKey           VARCHAR(10) NOT NULL,
  messageCount      BIGINT      DEFAULT NULL,
  voiceSeconds      BIGINT      DEFAULT NULL,
  eventParticipants BIGINT      DEFAULT NULL,
  eventCount        BIGINT      DEFAULT NULL,
  createdAt         TIMESTAMP   NOT NULL,
  updatedAt         TIMESTAMP   NOT NULL,
  PRIMARY KEY (id)
);

COMMENT ON COLUMN FactionHubDailyStats.id IS 'Primary key';

COMMENT ON COLUMN FactionHubDailyStats.factionHubId IS 'FK to FactionHub';

COMMENT ON COLUMN FactionHubDailyStats.dateKey IS 'The date this daily snapshot represents';

COMMENT ON COLUMN FactionHubDailyStats.messageCount IS 'Messages sent in this hub on this date (nullable, created on first use)';

COMMENT ON COLUMN FactionHubDailyStats.voiceSeconds IS 'Voice chat seconds in this hub on this date (nullable, created on first use)';

COMMENT ON COLUMN FactionHubDailyStats.eventParticipants IS 'Number of people who joined events on this date (nullable, created on first use)';

COMMENT ON COLUMN FactionHubDailyStats.eventCount IS 'Number of events on this date (nullable, created on first use)';

COMMENT ON COLUMN FactionHubDailyStats.createdAt IS 'Record creation timestamp';

COMMENT ON COLUMN FactionHubDailyStats.updatedAt IS 'Record last update timestamp';

CREATE TABLE FactionHubFaction
(
  id           uuid NOT NULL GENERATED ALWAYS AS IDENTITY,
  factionHubId uuid UNIQUE,
  factionId    uuid UNIQUE,
  PRIMARY KEY (id)
);

COMMENT ON TABLE FactionHubFaction IS 'Many-to-many join table between FactionHub and Faction';

COMMENT ON COLUMN FactionHubFaction.id IS 'Primary key';

COMMENT ON COLUMN FactionHubFaction.factionHubId IS 'FK to FactionHub';

COMMENT ON COLUMN FactionHubFaction.factionId IS 'FK to Faction';

CREATE TABLE FactionHubGenre
(
  id           uuid NOT NULL GENERATED ALWAYS AS IDENTITY,
  factionHubId uuid NOT NULL,
  genreId      uuid NOT NULL,
  PRIMARY KEY (id)
);

COMMENT ON COLUMN FactionHubGenre.id IS 'Primary key';

COMMENT ON COLUMN FactionHubGenre.factionHubId IS 'FK to FactionHub';

COMMENT ON COLUMN FactionHubGenre.genreId IS 'FK to Genre';

CREATE TABLE FactionHubStats
(
  id                             uuid        NOT NULL GENERATED ALWAYS AS IDENTITY,
  factionHubId                   uuid        NOT NULL,
  messageAllTime                 BIGINT      DEFAULT NULL,
  messageDaily                   BIGINT      DEFAULT NULL,
  messageWeekly                  BIGINT      DEFAULT NULL,
  messageMonthly                 BIGINT      DEFAULT NULL,
  messageDayKey                  VARCHAR(10) DEFAULT NULL,
  messageWeekKey                 VARCHAR(10) DEFAULT NULL,
  messageMonthKey                VARCHAR(10) DEFAULT NULL,
  voiceSecondsAllTime            BIGINT      DEFAULT NULL,
  voiceSecondsDaily              BIGINT      DEFAULT NULL,
  voiceSecondsWeekly             BIGINT      DEFAULT NULL,
  voiceSecondsMonthly            BIGINT      DEFAULT NULL,
  voiceDayKey                    VARCHAR(10) DEFAULT NULL,
  voiceWeekKey                   VARCHAR(10) DEFAULT NULL,
  voiceMonthKey                  VARCHAR(10) DEFAULT NULL,
  eventAllTime                   BIGINT      DEFAULT NULL,
  eventDaily                     BIGINT      DEFAULT NULL,
  eventWeekly                    BIGINT      DEFAULT NULL,
  eventMonthly                   BIGINT      DEFAULT NULL,
  eventDayKey                    VARCHAR(10) DEFAULT NULL,
  eventWeekKey                   VARCHAR(10) DEFAULT NULL,
  eventMonthKey                  VARCHAR(10) DEFAULT NULL,
  eventFirstAt                   TIMESTAMP   DEFAULT NULL,
  commandsUsedAllTime            BIGINT      DEFAULT NULL,
  commandsUsedDaily              BIGINT      DEFAULT NULL,
  commandsUsedWeekly             BIGINT      DEFAULT NULL,
  commandsUsedMonthly            BIGINT      DEFAULT NULL,
  functionsUsedAllTime           BIGINT      DEFAULT NULL,
  functionsUsedDaily             BIGINT      DEFAULT NULL,
  functionsUsedWeekly            BIGINT      DEFAULT NULL,
  functionsUsedMonthly           BIGINT      DEFAULT NULL,
  textMessagesMadeAllTime        BIGINT      DEFAULT NULL,
  textMessagesMadeDaily          BIGINT      DEFAULT NULL,
  textMessagesMadeWeekly         BIGINT      DEFAULT NULL,
  textMessagesMadeMonthly        BIGINT      DEFAULT NULL,
  embedsMadeAllTime              BIGINT      DEFAULT NULL,
  embedsMadeDaily                BIGINT      DEFAULT NULL,
  embedsMadeWeekly               BIGINT      DEFAULT NULL,
  embedsMadeMonthly              BIGINT      DEFAULT NULL,
  containeredMessagesMadeAllTime BIGINT      DEFAULT NULL,
  containeredMessagesMadeDaily   BIGINT      DEFAULT NULL,
  containeredMessagesMadeWeekly  BIGINT      DEFAULT NULL,
  containeredMessagesMadeMonthly BIGINT      DEFAULT NULL,
  createdAt                      TIMESTAMP   NOT NULL,
  updatedAt                      TIMESTAMP   NOT NULL,
  PRIMARY KEY (id)
);

COMMENT ON COLUMN FactionHubStats.id IS 'Primary key';

COMMENT ON COLUMN FactionHubStats.factionHubId IS 'FK to FactionHub';

COMMENT ON COLUMN FactionHubStats.messageAllTime IS 'Total messages sent (all time) (nullable, created on first use)';

COMMENT ON COLUMN FactionHubStats.messageDaily IS 'Messages sent in current day (nullable, created on first use)';

COMMENT ON COLUMN FactionHubStats.messageWeekly IS 'Messages sent in current week (nullable, created on first use)';

COMMENT ON COLUMN FactionHubStats.messageMonthly IS 'Messages sent in current month (nullable, created on first use)';

COMMENT ON COLUMN FactionHubStats.messageDayKey IS 'Date key for daily message reset (nullable, created on first use)';

COMMENT ON COLUMN FactionHubStats.messageWeekKey IS 'Date key for weekly message reset (nullable, created on first use)';

COMMENT ON COLUMN FactionHubStats.messageMonthKey IS 'Date key for monthly message reset (nullable, created on first use)';

COMMENT ON COLUMN FactionHubStats.voiceSecondsAllTime IS 'Total voice chat seconds (all time) (nullable, created on first use)';

COMMENT ON COLUMN FactionHubStats.voiceSecondsDaily IS 'Voice chat seconds in current day (nullable, created on first use)';

COMMENT ON COLUMN FactionHubStats.voiceSecondsWeekly IS 'Voice chat seconds in current week (nullable, created on first use)';

COMMENT ON COLUMN FactionHubStats.voiceSecondsMonthly IS 'Voice chat seconds in current month (nullable, created on first use)';

COMMENT ON COLUMN FactionHubStats.voiceDayKey IS 'Date key for daily voice reset (nullable, created on first use)';

COMMENT ON COLUMN FactionHubStats.voiceWeekKey IS 'Date key for weekly voice reset (nullable, created on first use)';

COMMENT ON COLUMN FactionHubStats.voiceMonthKey IS 'Date key for monthly voice reset (nullable, created on first use)';

COMMENT ON COLUMN FactionHubStats.eventAllTime IS 'Total events participated in (all time) (nullable, created on first use)';

COMMENT ON COLUMN FactionHubStats.eventDaily IS 'Events participated in current day (nullable, created on first use)';

COMMENT ON COLUMN FactionHubStats.eventWeekly IS 'Events participated in current week (nullable, created on first use)';

COMMENT ON COLUMN FactionHubStats.eventMonthly IS 'Events participated in current month (nullable, created on first use)';

COMMENT ON COLUMN FactionHubStats.eventDayKey IS 'Date key for daily event reset (nullable, created on first use)';

COMMENT ON COLUMN FactionHubStats.eventWeekKey IS 'Date key for weekly event reset (nullable, created on first use)';

COMMENT ON COLUMN FactionHubStats.eventMonthKey IS 'Date key for monthly event reset (nullable, created on first use)';

COMMENT ON COLUMN FactionHubStats.eventFirstAt IS 'Timestamp of first event participation (nullable, created on first use)';

COMMENT ON COLUMN FactionHubStats.commandsUsedAllTime IS 'Total slash commands used (all time) (nullable, created on first use)';

COMMENT ON COLUMN FactionHubStats.commandsUsedDaily IS 'Slash commands used in current day (nullable, created on first use)';

COMMENT ON COLUMN FactionHubStats.commandsUsedWeekly IS 'Slash commands used in current week (nullable, created on first use)';

COMMENT ON COLUMN FactionHubStats.commandsUsedMonthly IS 'Slash commands used in current month (nullable, created on first use)';

COMMENT ON COLUMN FactionHubStats.functionsUsedAllTime IS 'Total auto-triggered functions (all time, e.g. welcome/goodbye) (nullable, created on first use)';

COMMENT ON COLUMN FactionHubStats.functionsUsedDaily IS 'Auto-triggered functions in current day (nullable, created on first use)';

COMMENT ON COLUMN FactionHubStats.functionsUsedWeekly IS 'Auto-triggered functions in current week (nullable, created on first use)';

COMMENT ON COLUMN FactionHubStats.functionsUsedMonthly IS 'Auto-triggered functions in current month (nullable, created on first use)';

COMMENT ON COLUMN FactionHubStats.textMessagesMadeAllTime IS 'Total text messages sent by bot (all time) (nullable, created on first use)';

COMMENT ON COLUMN FactionHubStats.textMessagesMadeDaily IS 'Bot text messages in current day (nullable, created on first use)';

COMMENT ON COLUMN FactionHubStats.textMessagesMadeWeekly IS 'Bot text messages in current week (nullable, created on first use)';

COMMENT ON COLUMN FactionHubStats.textMessagesMadeMonthly IS 'Bot text messages in current month (nullable, created on first use)';

COMMENT ON COLUMN FactionHubStats.embedsMadeAllTime IS 'Total embed messages sent by bot (all time) (nullable, created on first use)';

COMMENT ON COLUMN FactionHubStats.embedsMadeDaily IS 'Bot embed messages in current day (nullable, created on first use)';

COMMENT ON COLUMN FactionHubStats.embedsMadeWeekly IS 'Bot embed messages in current week (nullable, created on first use)';

COMMENT ON COLUMN FactionHubStats.embedsMadeMonthly IS 'Bot embed messages in current month (nullable, created on first use)';

COMMENT ON COLUMN FactionHubStats.containeredMessagesMadeAllTime IS 'Total Discord Components V2 messages made (all time) (nullable, created on first use)';

COMMENT ON COLUMN FactionHubStats.containeredMessagesMadeDaily IS 'Components V2 messages in current day (nullable, created on first use)';

COMMENT ON COLUMN FactionHubStats.containeredMessagesMadeWeekly IS 'Components V2 messages in current week (nullable, created on first use)';

COMMENT ON COLUMN FactionHubStats.containeredMessagesMadeMonthly IS 'Components V2 messages in current month (nullable, created on first use)';

COMMENT ON COLUMN FactionHubStats.createdAt IS 'Record creation timestamp';

COMMENT ON COLUMN FactionHubStats.updatedAt IS 'Record last update timestamp';

CREATE TABLE FactionHubUser
(
  id             uuid        NOT NULL GENERATED ALWAYS AS IDENTITY,
  factionHubId   uuid        UNIQUE,
  userId         uuid        UNIQUE,
  rankId         uuid        DEFAULT NULL,
  lastRankUpdate timestamptz DEFAULT NULL,
  modNotes       TEXT        DEFAULT NULL,
  rankNotes      TEXT        DEFAULT NULL,
  joinedAt       timestamptz NOT NULL,
  PRIMARY KEY (id)
);

COMMENT ON TABLE FactionHubUser IS 'Many-to-many join table between FactionHub and User';

COMMENT ON COLUMN FactionHubUser.id IS 'Primary key';

COMMENT ON COLUMN FactionHubUser.factionHubId IS 'FK to FactionHub';

COMMENT ON COLUMN FactionHubUser.userId IS 'FK to User';

COMMENT ON COLUMN FactionHubUser.rankId IS 'FK to Rank - user's current rank in this hub';

COMMENT ON COLUMN FactionHubUser.lastRankUpdate IS 'Last time this user's rank was changed in this hub';

COMMENT ON COLUMN FactionHubUser.modNotes IS 'Moderator notes about this user in this hub';

COMMENT ON COLUMN FactionHubUser.rankNotes IS 'Notes about this user's rank in this hub';

COMMENT ON COLUMN FactionHubUser.joinedAt IS 'When the user joined this hub';

CREATE TABLE FactionStats
(
  id                             uuid        NOT NULL GENERATED ALWAYS AS IDENTITY,
  factionId                      uuid        NOT NULL,
  messageAllTime                 BIGINT      DEFAULT NULL,
  messageDaily                   BIGINT      DEFAULT NULL,
  messageWeekly                  BIGINT      DEFAULT NULL,
  messageMonthly                 BIGINT      DEFAULT NULL,
  messageDayKey                  VARCHAR(10) DEFAULT NULL,
  messageWeekKey                 VARCHAR(10) DEFAULT NULL,
  messageMonthKey                VARCHAR(10) DEFAULT NULL,
  voiceSecondsAllTime            BIGINT      DEFAULT NULL,
  voiceSecondsDaily              BIGINT      DEFAULT NULL,
  voiceSecondsWeekly             BIGINT      DEFAULT NULL,
  voiceSecondsMonthly            BIGINT      DEFAULT NULL,
  voiceDayKey                    VARCHAR(10) DEFAULT NULL,
  voiceWeekKey                   VARCHAR(10) DEFAULT NULL,
  voiceMonthKey                  VARCHAR(10) DEFAULT NULL,
  eventAllTime                   BIGINT      DEFAULT NULL,
  eventDaily                     BIGINT      DEFAULT NULL,
  eventWeekly                    BIGINT      DEFAULT NULL,
  eventMonthly                   BIGINT      DEFAULT NULL,
  eventDayKey                    VARCHAR(10) DEFAULT NULL,
  eventWeekKey                   VARCHAR(10) DEFAULT NULL,
  eventMonthKey                  VARCHAR(10) DEFAULT NULL,
  eventFirstAt                   TIMESTAMP   DEFAULT NULL,
  commandsUsedAllTime            BIGINT      DEFAULT NULL,
  commandsUsedDaily              BIGINT      DEFAULT NULL,
  commandsUsedWeekly             BIGINT      DEFAULT NULL,
  commandsUsedMonthly            BIGINT      DEFAULT NULL,
  functionsUsedAllTime           BIGINT      DEFAULT NULL,
  functionsUsedDaily             BIGINT      DEFAULT NULL,
  functionsUsedWeekly            BIGINT      DEFAULT NULL,
  functionsUsedMonthly           BIGINT      DEFAULT NULL,
  textMessagesMadeAllTime        BIGINT      DEFAULT NULL,
  textMessagesMadeDaily          BIGINT      DEFAULT NULL,
  textMessagesMadeWeekly         BIGINT      DEFAULT NULL,
  textMessagesMadeMonthly        BIGINT      DEFAULT NULL,
  embedsMadeAllTime              BIGINT      DEFAULT NULL,
  embedsMadeDaily                BIGINT      DEFAULT NULL,
  embedsMadeWeekly               BIGINT      DEFAULT NULL,
  embedsMadeMonthly              BIGINT      DEFAULT NULL,
  containeredMessagesMadeAllTime BIGINT      DEFAULT NULL,
  containeredMessagesMadeDaily   BIGINT      DEFAULT NULL,
  containeredMessagesMadeWeekly  BIGINT      DEFAULT NULL,
  containeredMessagesMadeMonthly BIGINT      DEFAULT NULL,
  createdAt                      TIMESTAMP   NOT NULL,
  updatedAt                      TIMESTAMP   NOT NULL,
  PRIMARY KEY (id)
);

COMMENT ON COLUMN FactionStats.id IS 'Primary key';

COMMENT ON COLUMN FactionStats.factionId IS 'FK to Faction';

COMMENT ON COLUMN FactionStats.messageAllTime IS 'Total messages sent (all time) (nullable, created on first use)';

COMMENT ON COLUMN FactionStats.messageDaily IS 'Messages sent in current day (nullable, created on first use)';

COMMENT ON COLUMN FactionStats.messageWeekly IS 'Messages sent in current week (nullable, created on first use)';

COMMENT ON COLUMN FactionStats.messageMonthly IS 'Messages sent in current month (nullable, created on first use)';

COMMENT ON COLUMN FactionStats.messageDayKey IS 'Date key for daily message reset (nullable, created on first use)';

COMMENT ON COLUMN FactionStats.messageWeekKey IS 'Date key for weekly message reset (nullable, created on first use)';

COMMENT ON COLUMN FactionStats.messageMonthKey IS 'Date key for monthly message reset (nullable, created on first use)';

COMMENT ON COLUMN FactionStats.voiceSecondsAllTime IS 'Total voice chat seconds (all time) (nullable, created on first use)';

COMMENT ON COLUMN FactionStats.voiceSecondsDaily IS 'Voice chat seconds in current day (nullable, created on first use)';

COMMENT ON COLUMN FactionStats.voiceSecondsWeekly IS 'Voice chat seconds in current week (nullable, created on first use)';

COMMENT ON COLUMN FactionStats.voiceSecondsMonthly IS 'Voice chat seconds in current month (nullable, created on first use)';

COMMENT ON COLUMN FactionStats.voiceDayKey IS 'Date key for daily voice reset (nullable, created on first use)';

COMMENT ON COLUMN FactionStats.voiceWeekKey IS 'Date key for weekly voice reset (nullable, created on first use)';

COMMENT ON COLUMN FactionStats.voiceMonthKey IS 'Date key for monthly voice reset (nullable, created on first use)';

COMMENT ON COLUMN FactionStats.eventAllTime IS 'Total events participated in (all time) (nullable, created on first use)';

COMMENT ON COLUMN FactionStats.eventDaily IS 'Events participated in current day (nullable, created on first use)';

COMMENT ON COLUMN FactionStats.eventWeekly IS 'Events participated in current week (nullable, created on first use)';

COMMENT ON COLUMN FactionStats.eventMonthly IS 'Events participated in current month (nullable, created on first use)';

COMMENT ON COLUMN FactionStats.eventDayKey IS 'Date key for daily event reset (nullable, created on first use)';

COMMENT ON COLUMN FactionStats.eventWeekKey IS 'Date key for weekly event reset (nullable, created on first use)';

COMMENT ON COLUMN FactionStats.eventMonthKey IS 'Date key for monthly event reset (nullable, created on first use)';

COMMENT ON COLUMN FactionStats.eventFirstAt IS 'Timestamp of first event participation (nullable, created on first use)';

COMMENT ON COLUMN FactionStats.commandsUsedAllTime IS 'Total slash commands used (all time) (nullable, created on first use)';

COMMENT ON COLUMN FactionStats.commandsUsedDaily IS 'Slash commands used in current day (nullable, created on first use)';

COMMENT ON COLUMN FactionStats.commandsUsedWeekly IS 'Slash commands used in current week (nullable, created on first use)';

COMMENT ON COLUMN FactionStats.commandsUsedMonthly IS 'Slash commands used in current month (nullable, created on first use)';

COMMENT ON COLUMN FactionStats.functionsUsedAllTime IS 'Total auto-triggered functions (all time, e.g. welcome/goodbye) (nullable, created on first use)';

COMMENT ON COLUMN FactionStats.functionsUsedDaily IS 'Auto-triggered functions in current day (nullable, created on first use)';

COMMENT ON COLUMN FactionStats.functionsUsedWeekly IS 'Auto-triggered functions in current week (nullable, created on first use)';

COMMENT ON COLUMN FactionStats.functionsUsedMonthly IS 'Auto-triggered functions in current month (nullable, created on first use)';

COMMENT ON COLUMN FactionStats.textMessagesMadeAllTime IS 'Total text messages sent by bot (all time) (nullable, created on first use)';

COMMENT ON COLUMN FactionStats.textMessagesMadeDaily IS 'Bot text messages in current day (nullable, created on first use)';

COMMENT ON COLUMN FactionStats.textMessagesMadeWeekly IS 'Bot text messages in current week (nullable, created on first use)';

COMMENT ON COLUMN FactionStats.textMessagesMadeMonthly IS 'Bot text messages in current month (nullable, created on first use)';

COMMENT ON COLUMN FactionStats.embedsMadeAllTime IS 'Total embed messages sent by bot (all time) (nullable, created on first use)';

COMMENT ON COLUMN FactionStats.embedsMadeDaily IS 'Bot embed messages in current day (nullable, created on first use)';

COMMENT ON COLUMN FactionStats.embedsMadeWeekly IS 'Bot embed messages in current week (nullable, created on first use)';

COMMENT ON COLUMN FactionStats.embedsMadeMonthly IS 'Bot embed messages in current month (nullable, created on first use)';

COMMENT ON COLUMN FactionStats.containeredMessagesMadeAllTime IS 'Total Discord Components V2 messages made (all time) (nullable, created on first use)';

COMMENT ON COLUMN FactionStats.containeredMessagesMadeDaily IS 'Components V2 messages in current day (nullable, created on first use)';

COMMENT ON COLUMN FactionStats.containeredMessagesMadeWeekly IS 'Components V2 messages in current week (nullable, created on first use)';

COMMENT ON COLUMN FactionStats.containeredMessagesMadeMonthly IS 'Components V2 messages in current month (nullable, created on first use)';

COMMENT ON COLUMN FactionStats.createdAt IS 'Record creation timestamp';

COMMENT ON COLUMN FactionStats.updatedAt IS 'Record last update timestamp';

CREATE TABLE FactionUser
(
  id             uuid        NOT NULL GENERATED ALWAYS AS IDENTITY,
  factionId      uuid        NOT NULL,
  userId         uuid        NOT NULL,
  rankId         uuid        DEFAULT NULL,
  lastRankUpdate timestamptz DEFAULT NULL,
  modNotes       TEXT        DEFAULT NULL,
  rankNotes      TEXT        DEFAULT NULL,
  joinedAt       timestamptz NOT NULL,
  PRIMARY KEY (id)
);

COMMENT ON COLUMN FactionUser.id IS 'Primary key';

COMMENT ON COLUMN FactionUser.factionId IS 'FK to Faction (many-to-many join)';

COMMENT ON COLUMN FactionUser.userId IS 'FK to User (many-to-many join)';

COMMENT ON COLUMN FactionUser.rankId IS 'FK to Rank - user's current rank in this faction';

COMMENT ON COLUMN FactionUser.lastRankUpdate IS 'Last time this user's rank was changed in this faction';

COMMENT ON COLUMN FactionUser.modNotes IS 'Moderator notes about this user in this faction';

COMMENT ON COLUMN FactionUser.rankNotes IS 'Notes about this user's rank in this faction';

COMMENT ON COLUMN FactionUser.joinedAt IS 'When the user joined this faction';

CREATE TABLE Genre
(
  id        uuid        NOT NULL GENERATED ALWAYS AS IDENTITY,
  genreType VARCHAR(50) NOT NULL,
  PRIMARY KEY (id)
);

COMMENT ON COLUMN Genre.id IS 'Primary key';

COMMENT ON COLUMN Genre.genreType IS 'The genre category (e.g. FPS, RPG, etc.)';

CREATE TABLE GuildDailyStats
(
  id                uuid        NOT NULL GENERATED ALWAYS AS IDENTITY,
  factionId         uuid        NOT NULL,
  dateKey           VARCHAR(10) NOT NULL,
  messageCount      BIGINT      DEFAULT NULL,
  voiceSeconds      BIGINT      DEFAULT NULL,
  eventParticipants BIGINT      DEFAULT NULL,
  eventCount        BIGINT      DEFAULT NULL,
  createdAt         TIMESTAMP   NOT NULL,
  updatedAt         TIMESTAMP   NOT NULL,
  PRIMARY KEY (id)
);

COMMENT ON COLUMN GuildDailyStats.id IS 'Primary key';

COMMENT ON COLUMN GuildDailyStats.factionId IS 'FK to Faction';

COMMENT ON COLUMN GuildDailyStats.dateKey IS 'The date this daily snapshot represents';

COMMENT ON COLUMN GuildDailyStats.messageCount IS 'Messages sent in this faction on this date (nullable, created on first use)';

COMMENT ON COLUMN GuildDailyStats.voiceSeconds IS 'Voice chat seconds in this faction on this date (nullable, created on first use)';

COMMENT ON COLUMN GuildDailyStats.eventParticipants IS 'Number of people who joined events on this date (nullable, created on first use)';

COMMENT ON COLUMN GuildDailyStats.eventCount IS 'Number of events on this date (nullable, created on first use)';

COMMENT ON COLUMN GuildDailyStats.createdAt IS 'Record creation timestamp';

COMMENT ON COLUMN GuildDailyStats.updatedAt IS 'Record last update timestamp';

CREATE TABLE Permission
(
  id          uuid         NOT NULL GENERATED ALWAYS AS IDENTITY,
  name        VARCHAR(50)  NOT NULL,
  description VARCHAR(255) DEFAULT NULL,
  createdAt   TIMESTAMP    NOT NULL,
  PRIMARY KEY (id)
);

COMMENT ON TABLE Permission IS 'Defines available named permissions for rank-based access control';

COMMENT ON COLUMN Permission.id IS 'Primary key';

COMMENT ON COLUMN Permission.name IS 'Permission identifier (e.g. can_promote, can_kick)';

COMMENT ON COLUMN Permission.description IS 'Human-readable description of what this permission allows';

COMMENT ON COLUMN Permission.createdAt IS 'Record creation timestamp';

CREATE TABLE PL5Blacklist
(
  id           uuid        NOT NULL GENERATED ALWAYS AS IDENTITY,
  userId       uuid        NOT NULL,
  reason       TEXT        NOT NULL,
  severity     INT         NOT NULL DEFAULT 1,
  issuedBy     uuid        DEFAULT NULL,
  isActive     BOOLEAN     NOT NULL DEFAULT true,
  appealStatus VARCHAR(20) NOT NULL DEFAULT none,
  appealReason TEXT        DEFAULT NULL,
  createdAt    TIMESTAMP   NOT NULL,
  updatedAt    TIMESTAMP   NOT NULL,
  PRIMARY KEY (id)
);

COMMENT ON TABLE PL5Blacklist IS 'Global PL5 blacklist. All factions/hubs must respond per their config.';

COMMENT ON COLUMN PL5Blacklist.id IS 'Primary key';

COMMENT ON COLUMN PL5Blacklist.userId IS 'FK to User who is blacklisted';

COMMENT ON COLUMN PL5Blacklist.reason IS 'Reason for the blacklist';

COMMENT ON COLUMN PL5Blacklist.severity IS 'Severity level (1-5)';

COMMENT ON COLUMN PL5Blacklist.issuedBy IS 'FK to User who issued the blacklist';

COMMENT ON COLUMN PL5Blacklist.isActive IS 'Whether the blacklist is currently active';

COMMENT ON COLUMN PL5Blacklist.appealStatus IS 'Appeal status: none, pending, approved, denied';

COMMENT ON COLUMN PL5Blacklist.appealReason IS 'Reason given in appeal';

COMMENT ON COLUMN PL5Blacklist.createdAt IS 'When the blacklist was issued';

COMMENT ON COLUMN PL5Blacklist.updatedAt IS 'Last update timestamp';

CREATE TABLE PL5BlacklistConfig
(
  id              uuid        NOT NULL GENERATED ALWAYS AS IDENTITY,
  factionId       uuid        DEFAULT NULL,
  factionHubId    uuid        DEFAULT NULL,
  severity        INT         NOT NULL,
  action          VARCHAR(20) NOT NULL DEFAULT flag_only,
  banDurationDays INT         DEFAULT NULL,
  notifyChannelId BIGINT      DEFAULT NULL,
  createdAt       TIMESTAMP   NOT NULL,
  updatedAt       TIMESTAMP   NOT NULL,
  PRIMARY KEY (id)
);

COMMENT ON TABLE PL5BlacklistConfig IS 'Per-faction/hub config for how to respond to PL5 blacklists';

COMMENT ON COLUMN PL5BlacklistConfig.id IS 'Primary key';

COMMENT ON COLUMN PL5BlacklistConfig.factionId IS 'FK to Faction (null if hub config)';

COMMENT ON COLUMN PL5BlacklistConfig.factionHubId IS 'FK to FactionHub (null if faction config)';

COMMENT ON COLUMN PL5BlacklistConfig.severity IS 'Which severity level this config applies to (1-5)';

COMMENT ON COLUMN PL5BlacklistConfig.action IS 'Action: auto_ban_perm, auto_ban_temp, flag_only, do_nothing, auto_unban_appeal';

COMMENT ON COLUMN PL5BlacklistConfig.banDurationDays IS 'Duration of temp ban in days (null if perm or n/a)';

COMMENT ON COLUMN PL5BlacklistConfig.notifyChannelId IS 'Discord channel to notify when triggered';

COMMENT ON COLUMN PL5BlacklistConfig.createdAt IS 'Record creation timestamp';

COMMENT ON COLUMN PL5BlacklistConfig.updatedAt IS 'Last update timestamp';

CREATE TABLE PointTransaction
(
  id           uuid         NOT NULL GENERATED ALWAYS AS IDENTITY,
  userPointsId uuid         NOT NULL,
  amount       INT          NOT NULL,
  reason       VARCHAR(255) DEFAULT NULL,
  sourceType   VARCHAR(20)  NOT NULL,
  eventLogId   uuid         DEFAULT NULL,
  grantedBy    uuid         DEFAULT NULL,
  createdAt    TIMESTAMP    NOT NULL,
  PRIMARY KEY (id)
);

COMMENT ON TABLE PointTransaction IS 'Log of every point earned or deducted';

COMMENT ON COLUMN PointTransaction.id IS 'Primary key';

COMMENT ON COLUMN PointTransaction.userPointsId IS 'FK to UserPoints record';

COMMENT ON COLUMN PointTransaction.amount IS 'Points added (positive) or deducted (negative)';

COMMENT ON COLUMN PointTransaction.reason IS 'Why points were given/deducted';

COMMENT ON COLUMN PointTransaction.sourceType IS 'Source: event_attendance, manual, bonus, deduction';

COMMENT ON COLUMN PointTransaction.eventLogId IS 'FK to EventLog if earned from event (nullable)';

COMMENT ON COLUMN PointTransaction.grantedBy IS 'FK to User who granted points (null if automatic)';

COMMENT ON COLUMN PointTransaction.createdAt IS 'When the transaction occurred';

CREATE TABLE PromoLock
(
  id               uuid        NOT NULL GENERATED ALWAYS AS IDENTITY,
  factionUserId    uuid        DEFAULT NULL,
  factionHubUserId uuid        DEFAULT NULL,
  reason           TEXT        DEFAULT NULL,
  triggerType      VARCHAR(20) NOT NULL DEFAULT manual,
  lockedBy         uuid        DEFAULT NULL,
  lockedAt         TIMESTAMP   NOT NULL,
  expiresAt        TIMESTAMP   DEFAULT NULL,
  isActive         BOOLEAN     NOT NULL DEFAULT true,
  createdAt        TIMESTAMP   NOT NULL,
  PRIMARY KEY (id)
);

COMMENT ON TABLE PromoLock IS 'Locks a user's rank from being changed for a duration';

COMMENT ON COLUMN PromoLock.id IS 'Primary key';

COMMENT ON COLUMN PromoLock.factionUserId IS 'FK to FactionUser (null if hub lock)';

COMMENT ON COLUMN PromoLock.factionHubUserId IS 'FK to FactionHubUser (null if faction lock)';

COMMENT ON COLUMN PromoLock.reason IS 'Reason for the lock';

COMMENT ON COLUMN PromoLock.triggerType IS 'How it was triggered: manual, threshold, cooldown';

COMMENT ON COLUMN PromoLock.lockedBy IS 'FK to User who applied the lock (null if automatic)';

COMMENT ON COLUMN PromoLock.lockedAt IS 'When the lock was applied';

COMMENT ON COLUMN PromoLock.expiresAt IS 'When the lock expires (null if indefinite)';

COMMENT ON COLUMN PromoLock.isActive IS 'Whether the lock is currently active';

COMMENT ON COLUMN PromoLock.createdAt IS 'Record creation timestamp';

CREATE TABLE PromotionFlag
(
  id               uuid        NOT NULL GENERATED ALWAYS AS IDENTITY,
  factionUserId    uuid        DEFAULT NULL,
  factionHubUserId uuid        DEFAULT NULL,
  currentRankId    uuid        NOT NULL,
  pointsAtFlag     INT         NOT NULL,
  status           VARCHAR(20) NOT NULL DEFAULT pending,
  reviewedBy       uuid        DEFAULT NULL,
  reviewedAt       TIMESTAMP   DEFAULT NULL,
  createdAt        TIMESTAMP   NOT NULL,
  PRIMARY KEY (id)
);

COMMENT ON TABLE PromotionFlag IS 'Users flagged for promotion after reaching point threshold';

COMMENT ON COLUMN PromotionFlag.id IS 'Primary key';

COMMENT ON COLUMN PromotionFlag.factionUserId IS 'FK to FactionUser (null if hub)';

COMMENT ON COLUMN PromotionFlag.factionHubUserId IS 'FK to FactionHubUser (null if faction)';

COMMENT ON COLUMN PromotionFlag.currentRankId IS 'FK to Rank they currently hold';

COMMENT ON COLUMN PromotionFlag.pointsAtFlag IS 'Points they had when flagged';

COMMENT ON COLUMN PromotionFlag.status IS 'Status: pending, approved, denied, expired';

COMMENT ON COLUMN PromotionFlag.reviewedBy IS 'FK to User who reviewed (null if pending)';

COMMENT ON COLUMN PromotionFlag.reviewedAt IS 'When it was reviewed';

COMMENT ON COLUMN PromotionFlag.createdAt IS 'When the flag was created';

CREATE TABLE PromotionThreshold
(
  id             uuid      NOT NULL GENERATED ALWAYS AS IDENTITY,
  rankId         uuid      NOT NULL,
  pointsRequired INT       NOT NULL,
  createdAt      TIMESTAMP NOT NULL,
  updatedAt      TIMESTAMP NOT NULL,
  PRIMARY KEY (id)
);

COMMENT ON TABLE PromotionThreshold IS 'Point thresholds per rank for promotion flagging';

COMMENT ON COLUMN PromotionThreshold.id IS 'Primary key';

COMMENT ON COLUMN PromotionThreshold.rankId IS 'FK to Rank this threshold applies to';

COMMENT ON COLUMN PromotionThreshold.pointsRequired IS 'Points needed to be flagged for promotion';

COMMENT ON COLUMN PromotionThreshold.createdAt IS 'Record creation timestamp';

COMMENT ON COLUMN PromotionThreshold.updatedAt IS 'Last update timestamp';

CREATE TABLE Punishment
(
  id                  uuid        NOT NULL GENERATED ALWAYS AS IDENTITY,
  factionId           uuid        DEFAULT NULL,
  factionHubId        uuid        DEFAULT NULL,
  userId              uuid        NOT NULL,
  type                VARCHAR(20) NOT NULL,
  severity            INT         NOT NULL DEFAULT 1,
  reason              TEXT        NOT NULL,
  issuedBy            uuid        DEFAULT NULL,
  durationDays        INT         DEFAULT NULL,
  expiresAt           TIMESTAMP   DEFAULT NULL,
  isActive            BOOLEAN     NOT NULL DEFAULT true,
  appealStatus        VARCHAR(20) NOT NULL DEFAULT none,
  crossFactionVisible BOOLEAN     NOT NULL DEFAULT false,
  pl5BlacklistId      uuid        DEFAULT NULL,
  createdAt           TIMESTAMP   NOT NULL,
  updatedAt           TIMESTAMP   NOT NULL,
  PRIMARY KEY (id)
);

COMMENT ON TABLE Punishment IS 'Tracks punishments (warns, bans, kicks, blacklists) per user per faction/hub';

COMMENT ON COLUMN Punishment.id IS 'Primary key';

COMMENT ON COLUMN Punishment.factionId IS 'FK to Faction (null if hub punishment)';

COMMENT ON COLUMN Punishment.factionHubId IS 'FK to FactionHub (null if faction punishment)';

COMMENT ON COLUMN Punishment.userId IS 'FK to User who was punished';

COMMENT ON COLUMN Punishment.type IS 'Type: warn, kick, ban, tempban, blacklist';

COMMENT ON COLUMN Punishment.severity IS 'Severity level (1-5)';

COMMENT ON COLUMN Punishment.reason IS 'Reason for the punishment';

COMMENT ON COLUMN Punishment.issuedBy IS 'FK to User who issued the punishment';

COMMENT ON COLUMN Punishment.durationDays IS 'Duration in days (null if permanent)';

COMMENT ON COLUMN Punishment.expiresAt IS 'GENERATED: createdAt + durationDays (null if permanent)';

COMMENT ON COLUMN Punishment.isActive IS 'Whether the punishment is currently active';

COMMENT ON COLUMN Punishment.appealStatus IS 'Appeal status: none, pending, approved, denied';

COMMENT ON COLUMN Punishment.crossFactionVisible IS 'Whether Officer+ in other factions can see this (premium)';

COMMENT ON COLUMN Punishment.pl5BlacklistId IS 'FK to PL5Blacklist if triggered by PL5 (nullable)';

COMMENT ON COLUMN Punishment.createdAt IS 'When the punishment was issued';

COMMENT ON COLUMN Punishment.updatedAt IS 'Last update timestamp';

CREATE TABLE Rank
(
  id           uuid        NOT NULL GENERATED ALWAYS AS IDENTITY,
  factionId    uuid        DEFAULT NULL,
  factionHubId uuid        DEFAULT NULL,
  name         VARCHAR(50) NOT NULL,
  abbreviation VARCHAR(10) DEFAULT NULL,
  level        INT         NOT NULL,
  createdAt    TIMESTAMP   NOT NULL,
  updatedAt    TIMESTAMP   NOT NULL,
  PRIMARY KEY (id)
);

COMMENT ON TABLE Rank IS 'Defines available ranks per faction. Each faction has its own rank structure.';

COMMENT ON COLUMN Rank.id IS 'Primary key';

COMMENT ON COLUMN Rank.factionId IS 'FK to Faction (null if rank belongs to a FactionHub)';

COMMENT ON COLUMN Rank.factionHubId IS 'FK to FactionHub (null if rank belongs to a Faction)';

COMMENT ON COLUMN Rank.name IS 'Full rank name (e.g. Specialist, Corporal)';

COMMENT ON COLUMN Rank.abbreviation IS 'Short rank code (e.g. E-4, O-1)';

COMMENT ON COLUMN Rank.level IS 'Numeric level for sorting/display order';

COMMENT ON COLUMN Rank.createdAt IS 'Record creation timestamp';

COMMENT ON COLUMN Rank.updatedAt IS 'Record last update timestamp';

CREATE TABLE RankHistory
(
  id               uuid      NOT NULL GENERATED ALWAYS AS IDENTITY,
  factionUserId    uuid      DEFAULT NULL,
  factionHubUserId uuid      DEFAULT NULL,
  oldRankId        uuid      DEFAULT NULL,
  newRankId        uuid      NOT NULL,
  reason           TEXT      DEFAULT NULL,
  changedBy        uuid      DEFAULT NULL,
  createdAt        TIMESTAMP NOT NULL,
  PRIMARY KEY (id)
);

COMMENT ON TABLE RankHistory IS 'Logs all rank changes (promotions/demotions) for audit trail.';

COMMENT ON COLUMN RankHistory.id IS 'Primary key';

COMMENT ON COLUMN RankHistory.factionUserId IS 'FK to FactionUser (null if rank change is in a FactionHub)';

COMMENT ON COLUMN RankHistory.factionHubUserId IS 'FK to FactionHubUser (null if rank change is in a Faction)';

COMMENT ON COLUMN RankHistory.oldRankId IS 'FK to Rank - the previous rank (null if first rank)';

COMMENT ON COLUMN RankHistory.newRankId IS 'FK to Rank - the new rank';

COMMENT ON COLUMN RankHistory.reason IS 'Reason for the rank change';

COMMENT ON COLUMN RankHistory.changedBy IS 'FK to User who made the rank change';

COMMENT ON COLUMN RankHistory.createdAt IS 'When the rank change happened';

CREATE TABLE RankPermission
(
  id           uuid      NOT NULL GENERATED ALWAYS AS IDENTITY,
  rankId       uuid      NOT NULL,
  permissionId uuid      NOT NULL,
  createdAt    TIMESTAMP NOT NULL,
  PRIMARY KEY (id)
);

COMMENT ON TABLE RankPermission IS 'Links ranks to permissions (many-to-many)';

COMMENT ON COLUMN RankPermission.id IS 'Primary key';

COMMENT ON COLUMN RankPermission.rankId IS 'FK to Rank';

COMMENT ON COLUMN RankPermission.permissionId IS 'FK to Permission';

COMMENT ON COLUMN RankPermission.createdAt IS 'Record creation timestamp';

CREATE TABLE RankPromotion
(
  id         uuid        NOT NULL GENERATED ALWAYS AS IDENTITY,
  fromRankId uuid        NOT NULL,
  toRankId   uuid        NOT NULL,
  type       VARCHAR(10) NOT NULL DEFAULT promotion,
  createdAt  TIMESTAMP   NOT NULL,
  PRIMARY KEY (id)
);

COMMENT ON TABLE RankPromotion IS 'Defines allowed promotion paths between ranks. Enables branching rank trees.';

COMMENT ON COLUMN RankPromotion.id IS 'Primary key';

COMMENT ON COLUMN RankPromotion.fromRankId IS 'FK to Rank being promoted from';

COMMENT ON COLUMN RankPromotion.toRankId IS 'FK to Rank being promoted to';

COMMENT ON COLUMN RankPromotion.type IS 'Movement type: promotion, demotion, or lateral';

COMMENT ON COLUMN RankPromotion.createdAt IS 'Record creation timestamp';

CREATE TABLE ReactionRole
(
  id                  uuid         NOT NULL GENERATED ALWAYS AS IDENTITY,
  containerTemplateId uuid         NOT NULL,
  embedTemplateId     uuid        ,
  textTemplateId      uuid        ,
  componentType       VARCHAR(20)  NOT NULL,
  label               VARCHAR(100) NOT NULL,
  emoji               VARCHAR(20)  DEFAULT NULL,
  discordRoleId       BIGINT       NOT NULL,
  action              VARCHAR(10)  NOT NULL DEFAULT toggle,
  sortOrder           INT          NOT NULL DEFAULT 0,
  createdAt           TIMESTAMP    NOT NULL,
  PRIMARY KEY (id)
);

COMMENT ON TABLE ReactionRole IS 'Links container buttons/select menus to Discord roles';

COMMENT ON COLUMN ReactionRole.id IS 'Primary key';

COMMENT ON COLUMN ReactionRole.containerTemplateId IS 'FK to ContainerTemplate this belongs to';

COMMENT ON COLUMN ReactionRole.embedTemplateId IS 'FK to EmbedTemplate (nullable, exactly one template required)';

COMMENT ON COLUMN ReactionRole.textTemplateId IS 'FK to TextTemplate (nullable, exactly one template required)';

COMMENT ON COLUMN ReactionRole.componentType IS 'Type: button or select_option';

COMMENT ON COLUMN ReactionRole.label IS 'Button/option label text';

COMMENT ON COLUMN ReactionRole.emoji IS 'Optional emoji';

COMMENT ON COLUMN ReactionRole.discordRoleId IS 'Discord role ID to assign/remove';

COMMENT ON COLUMN ReactionRole.action IS 'Action: toggle, add, remove';

COMMENT ON COLUMN ReactionRole.sortOrder IS 'Display order';

COMMENT ON COLUMN ReactionRole.createdAt IS 'Record creation timestamp';

CREATE TABLE ScheduledMessage
(
  id                  uuid      NOT NULL GENERATED ALWAYS AS IDENTITY,
  factionId           uuid      NOT NULL,
  factionHubId        uuid     ,
  embedTemplateId     uuid     ,
  textTemplateId      uuid     ,
  containerTemplateId uuid     ,
  channelId           BIGINT    NOT NULL,
  scheduledAt         TIMESTAMP NOT NULL,
  repeatInterval      INTERVAL ,
  isActive            BOOLEAN   NOT NULL DEFAULT true,
  lastSentAt          TIMESTAMP,
  createdByUserId     uuid      NOT NULL,
  createdAt           TIMESTAMP NOT NULL DEFAULT now(),
  PRIMARY KEY (id)
);

COMMENT ON TABLE ScheduledMessage IS 'Scheduled/repeating messages using any template type';

COMMENT ON COLUMN ScheduledMessage.id IS 'Primary key';

COMMENT ON COLUMN ScheduledMessage.factionId IS 'FK to Faction (required scope)';

COMMENT ON COLUMN ScheduledMessage.factionHubId IS 'FK to FactionHub (optional scope)';

COMMENT ON COLUMN ScheduledMessage.embedTemplateId IS 'FK to EmbedTemplate (exactly one template required)';

COMMENT ON COLUMN ScheduledMessage.textTemplateId IS 'FK to TextTemplate (exactly one template required)';

COMMENT ON COLUMN ScheduledMessage.containerTemplateId IS 'FK to ContainerTemplate (exactly one template required)';

COMMENT ON COLUMN ScheduledMessage.channelId IS 'Discord channel to send to';

COMMENT ON COLUMN ScheduledMessage.scheduledAt IS 'When to send the message';

COMMENT ON COLUMN ScheduledMessage.repeatInterval IS 'Repeat interval (null = one-shot, min 1 minute)';

COMMENT ON COLUMN ScheduledMessage.isActive IS 'Whether scheduling is active';

COMMENT ON COLUMN ScheduledMessage.lastSentAt IS 'Last time the message was sent';

COMMENT ON COLUMN ScheduledMessage.createdByUserId IS 'FK to User who created this schedule';

COMMENT ON COLUMN ScheduledMessage.createdAt IS 'Record creation timestamp';

CREATE TABLE TextTemplate
(
  id           uuid         NOT NULL GENERATED ALWAYS AS IDENTITY,
  factionId    uuid         DEFAULT NULL,
  factionHubId uuid         DEFAULT NULL,
  name         VARCHAR(100) NOT NULL,
  content      TEXT         NOT NULL,
  createdBy    uuid         DEFAULT NULL,
  createdAt    TIMESTAMP    NOT NULL,
  updatedAt    TIMESTAMP    NOT NULL,
  PRIMARY KEY (id)
);

COMMENT ON TABLE TextTemplate IS 'Reusable plain text message templates per faction/hub';

COMMENT ON COLUMN TextTemplate.id IS 'Primary key';

COMMENT ON COLUMN TextTemplate.factionId IS 'FK to Faction (null if hub template)';

COMMENT ON COLUMN TextTemplate.factionHubId IS 'FK to FactionHub (null if faction template)';

COMMENT ON COLUMN TextTemplate.name IS 'Template name for easy identification';

COMMENT ON COLUMN TextTemplate.content IS 'Plain text message content';

COMMENT ON COLUMN TextTemplate.createdBy IS 'FK to User who created this template';

COMMENT ON COLUMN TextTemplate.createdAt IS 'Record creation timestamp';

COMMENT ON COLUMN TextTemplate.updatedAt IS 'Record last update timestamp';

CREATE TABLE User
(
  id          uuid         NOT NULL GENERATED ALWAYS AS IDENTITY,
  displayName VARCHAR(30)  NOT NULL DEFAULT John Doe,
  username    VARCHAR(30)  NOT NULL DEFAULT John Doe,
  discordId   INT          NOT NULL,
  robloxId    INT         ,
  age         INT         ,
  timezone    VARCHAR(255),
  lastSeen    timestamptz  DEFAULT 0,
  lastActive  timestamptz  DEFAULT 0,
  joindate    date         DEFAULT 01/01/1970,
  updatedAt   timestamptz  DEFAULT 0,
  PRIMARY KEY (id)
);

COMMENT ON COLUMN User.id IS 'Primary key';

COMMENT ON COLUMN User.displayName IS 'User display name (max 30 chars)';

COMMENT ON COLUMN User.username IS 'Unique username (max 30 chars)';

COMMENT ON COLUMN User.discordId IS 'The user's Discord snowflake ID';

COMMENT ON COLUMN User.robloxId IS 'The user's Roblox account ID';

COMMENT ON COLUMN User.age IS 'User's age';

COMMENT ON COLUMN User.timezone IS 'User's timezone string';

COMMENT ON COLUMN User.lastSeen IS 'Last time user was seen (sent a message or was in voice chat)';

COMMENT ON COLUMN User.lastActive IS 'Last time user participated in an event';

COMMENT ON COLUMN User.joindate IS 'Date the user first joined';

COMMENT ON COLUMN User.updatedAt IS 'Timestamp of last record update';

CREATE TABLE UserDailyStats
(
  id                uudi        NOT NULL GENERATED ALWAYS AS IDENTITY,
  userId            uuid        NOT NULL,
  dateKey           VARCHAR(10) NOT NULL,
  messageCount      BIGINT      DEFAULT NULL,
  voiceSeconds      BIGINT      DEFAULT NULL,
  eventParticipants BIGINT      DEFAULT NULL,
  eventCount        BIGINT      DEFAULT NULL,
  createdAt         TIMESTAMP   NOT NULL,
  updatedAt         TIMESTAMP   NOT NULL,
  PRIMARY KEY (id)
);

COMMENT ON COLUMN UserDailyStats.id IS 'Primary key';

COMMENT ON COLUMN UserDailyStats.userId IS 'FK to User';

COMMENT ON COLUMN UserDailyStats.dateKey IS 'The date this daily snapshot represents';

COMMENT ON COLUMN UserDailyStats.messageCount IS 'Messages sent on this date (nullable, created on first use)';

COMMENT ON COLUMN UserDailyStats.voiceSeconds IS 'Voice chat seconds on this date (nullable, created on first use)';

COMMENT ON COLUMN UserDailyStats.eventParticipants IS 'Number of people who joined events on this date (nullable, created on first use)';

COMMENT ON COLUMN UserDailyStats.eventCount IS 'Number of events on this date (nullable, created on first use)';

COMMENT ON COLUMN UserDailyStats.createdAt IS 'Record creation timestamp';

COMMENT ON COLUMN UserDailyStats.updatedAt IS 'Record last update timestamp';

CREATE TABLE UserPoints
(
  id               uuid      NOT NULL GENERATED ALWAYS AS IDENTITY,
  factionUserId    uuid      DEFAULT NULL,
  factionHubUserId uuid      DEFAULT NULL,
  totalPoints      INT       NOT NULL DEFAULT 0,
  lifetimePoints   INT       NOT NULL DEFAULT 0,
  lastEarnedAt     TIMESTAMP DEFAULT NULL,
  createdAt        TIMESTAMP NOT NULL,
  updatedAt        TIMESTAMP NOT NULL,
  PRIMARY KEY (id)
);

COMMENT ON TABLE UserPoints IS 'Running event point total per user per faction (optionally per hub)';

COMMENT ON COLUMN UserPoints.id IS 'Primary key';

COMMENT ON COLUMN UserPoints.factionUserId IS 'FK to FactionUser (null if hub points)';

COMMENT ON COLUMN UserPoints.factionHubUserId IS 'FK to FactionHubUser (null if faction points)';

COMMENT ON COLUMN UserPoints.totalPoints IS 'Current running point total';

COMMENT ON COLUMN UserPoints.lifetimePoints IS 'Total points ever earned (never decreases)';

COMMENT ON COLUMN UserPoints.lastEarnedAt IS 'When points were last earned';

COMMENT ON COLUMN UserPoints.createdAt IS 'Record creation timestamp';

COMMENT ON COLUMN UserPoints.updatedAt IS 'Last update timestamp';

CREATE TABLE UserStats
(
  id                             uudi        NOT NULL GENERATED ALWAYS AS IDENTITY,
  userId                         uuid        NOT NULL,
  messageAllTime                 BIGINT      DEFAULT NULL,
  messageDaily                   BIGINT      DEFAULT NULL,
  messageWeekly                  BIGINT      DEFAULT NULL,
  messageMonthly                 BIGINT      DEFAULT NULL,
  messageDayKey                  VARCHAR(10) DEFAULT NULL,
  messageWeekKey                 VARCHAR(10) DEFAULT NULL,
  messageMonthKey                VARCHAR(10) DEFAULT NULL,
  voiceSecondsAllTime            BIGINT      DEFAULT NULL,
  voiceSecondsDaily              BIGINT      DEFAULT NULL,
  voiceSecondsWeekly             BIGINT      DEFAULT NULL,
  voiceSecondsMonthly            BIGINT      DEFAULT NULL,
  voiceDayKey                    VARCHAR(10) DEFAULT NULL,
  voiceWeekKey                   VARCHAR(10) DEFAULT NULL,
  voiceMonthKey                  VARCHAR(10) DEFAULT NULL,
  eventAllTime                   BIGINT      DEFAULT NULL,
  eventDaily                     BIGINT      DEFAULT NULL,
  eventWeekly                    BIGINT      DEFAULT NULL,
  eventMonthly                   BIGINT      DEFAULT NULL,
  eventDayKey                    VARCHAR(10) DEFAULT NULL,
  eventWeekKey                   VARCHAR(10) DEFAULT NULL,
  eventMonthKey                  VARCHAR(10) DEFAULT NULL,
  eventFirstAt                   TIMESTAMP   DEFAULT NULL,
  commandsUsedAllTime            BIGINT      DEFAULT NULL,
  commandsUsedDaily              BIGINT      DEFAULT NULL,
  commandsUsedWeekly             BIGINT      DEFAULT NULL,
  commandsUsedMonthly            BIGINT      DEFAULT NULL,
  functionsUsedAllTime           BIGINT      DEFAULT NULL,
  functionsUsedDaily             BIGINT      DEFAULT NULL,
  functionsUsedWeekly            BIGINT      DEFAULT NULL,
  functionsUsedMonthly           BIGINT      DEFAULT NULL,
  textMessagesMadeAllTime        BIGINT      DEFAULT NULL,
  textMessagesMadeDaily          BIGINT      DEFAULT NULL,
  textMessagesMadeWeekly         BIGINT      DEFAULT NULL,
  textMessagesMadeMonthly        BIGINT      DEFAULT NULL,
  embedsMadeAllTime              BIGINT      DEFAULT NULL,
  embedsMadeDaily                BIGINT      DEFAULT NULL,
  embedsMadeWeekly               BIGINT      DEFAULT NULL,
  embedsMadeMonthly              BIGINT      DEFAULT NULL,
  containeredMessagesMadeAllTime BIGINT      DEFAULT NULL,
  containeredMessagesMadeDaily   BIGINT      DEFAULT NULL,
  containeredMessagesMadeWeekly  BIGINT      DEFAULT NULL,
  containeredMessagesMadeMonthly BIGINT      DEFAULT NULL,
  createdAt                      TIMESTAMP   NOT NULL,
  updatedAt                      TIMESTAMP   NOT NULL,
  PRIMARY KEY (id)
);

COMMENT ON COLUMN UserStats.id IS 'Primary key';

COMMENT ON COLUMN UserStats.userId IS 'FK to User';

COMMENT ON COLUMN UserStats.messageAllTime IS 'Total messages sent (all time) (nullable, created on first use)';

COMMENT ON COLUMN UserStats.messageDaily IS 'Messages sent in current day (nullable, created on first use)';

COMMENT ON COLUMN UserStats.messageWeekly IS 'Messages sent in current week (nullable, created on first use)';

COMMENT ON COLUMN UserStats.messageMonthly IS 'Messages sent in current month (nullable, created on first use)';

COMMENT ON COLUMN UserStats.messageDayKey IS 'Date key for daily message reset (nullable, created on first use)';

COMMENT ON COLUMN UserStats.messageWeekKey IS 'Date key for weekly message reset (nullable, created on first use)';

COMMENT ON COLUMN UserStats.messageMonthKey IS 'Date key for monthly message reset (nullable, created on first use)';

COMMENT ON COLUMN UserStats.voiceSecondsAllTime IS 'Total voice chat seconds (all time) (nullable, created on first use)';

COMMENT ON COLUMN UserStats.voiceSecondsDaily IS 'Voice chat seconds in current day (nullable, created on first use)';

COMMENT ON COLUMN UserStats.voiceSecondsWeekly IS 'Voice chat seconds in current week (nullable, created on first use)';

COMMENT ON COLUMN UserStats.voiceSecondsMonthly IS 'Voice chat seconds in current month (nullable, created on first use)';

COMMENT ON COLUMN UserStats.voiceDayKey IS 'Date key for daily voice reset (nullable, created on first use)';

COMMENT ON COLUMN UserStats.voiceWeekKey IS 'Date key for weekly voice reset (nullable, created on first use)';

COMMENT ON COLUMN UserStats.voiceMonthKey IS 'Date key for monthly voice reset (nullable, created on first use)';

COMMENT ON COLUMN UserStats.eventAllTime IS 'Total events participated in (all time) (nullable, created on first use)';

COMMENT ON COLUMN UserStats.eventDaily IS 'Events participated in current day (nullable, created on first use)';

COMMENT ON COLUMN UserStats.eventWeekly IS 'Events participated in current week (nullable, created on first use)';

COMMENT ON COLUMN UserStats.eventMonthly IS 'Events participated in current month (nullable, created on first use)';

COMMENT ON COLUMN UserStats.eventDayKey IS 'Date key for daily event reset (nullable, created on first use)';

COMMENT ON COLUMN UserStats.eventWeekKey IS 'Date key for weekly event reset (nullable, created on first use)';

COMMENT ON COLUMN UserStats.eventMonthKey IS 'Date key for monthly event reset (nullable, created on first use)';

COMMENT ON COLUMN UserStats.eventFirstAt IS 'Timestamp of first event participation (nullable, created on first use)';

COMMENT ON COLUMN UserStats.commandsUsedAllTime IS 'Total slash commands used (all time) (nullable, created on first use)';

COMMENT ON COLUMN UserStats.commandsUsedDaily IS 'Slash commands used in current day (nullable, created on first use)';

COMMENT ON COLUMN UserStats.commandsUsedWeekly IS 'Slash commands used in current week (nullable, created on first use)';

COMMENT ON COLUMN UserStats.commandsUsedMonthly IS 'Slash commands used in current month (nullable, created on first use)';

COMMENT ON COLUMN UserStats.functionsUsedAllTime IS 'Total auto-triggered functions (all time, e.g. welcome/goodbye) (nullable, created on first use)';

COMMENT ON COLUMN UserStats.functionsUsedDaily IS 'Auto-triggered functions in current day (nullable, created on first use)';

COMMENT ON COLUMN UserStats.functionsUsedWeekly IS 'Auto-triggered functions in current week (nullable, created on first use)';

COMMENT ON COLUMN UserStats.functionsUsedMonthly IS 'Auto-triggered functions in current month (nullable, created on first use)';

COMMENT ON COLUMN UserStats.textMessagesMadeAllTime IS 'Total text messages sent by bot (all time) (nullable, created on first use)';

COMMENT ON COLUMN UserStats.textMessagesMadeDaily IS 'Bot text messages in current day (nullable, created on first use)';

COMMENT ON COLUMN UserStats.textMessagesMadeWeekly IS 'Bot text messages in current week (nullable, created on first use)';

COMMENT ON COLUMN UserStats.textMessagesMadeMonthly IS 'Bot text messages in current month (nullable, created on first use)';

COMMENT ON COLUMN UserStats.embedsMadeAllTime IS 'Total embed messages sent by bot (all time) (nullable, created on first use)';

COMMENT ON COLUMN UserStats.embedsMadeDaily IS 'Bot embed messages in current day (nullable, created on first use)';

COMMENT ON COLUMN UserStats.embedsMadeWeekly IS 'Bot embed messages in current week (nullable, created on first use)';

COMMENT ON COLUMN UserStats.embedsMadeMonthly IS 'Bot embed messages in current month (nullable, created on first use)';

COMMENT ON COLUMN UserStats.containeredMessagesMadeAllTime IS 'Total Discord Components V2 messages made (all time) (nullable, created on first use)';

COMMENT ON COLUMN UserStats.containeredMessagesMadeDaily IS 'Components V2 messages in current day (nullable, created on first use)';

COMMENT ON COLUMN UserStats.containeredMessagesMadeWeekly IS 'Components V2 messages in current week (nullable, created on first use)';

COMMENT ON COLUMN UserStats.containeredMessagesMadeMonthly IS 'Components V2 messages in current month (nullable, created on first use)';

COMMENT ON COLUMN UserStats.createdAt IS 'Record creation timestamp';

COMMENT ON COLUMN UserStats.updatedAt IS 'Record last update timestamp';

CREATE TABLE WelcomeConfig
(
  id                  uuid        NOT NULL GENERATED ALWAYS AS IDENTITY,
  factionId           uuid        DEFAULT NULL,
  factionHubId        uuid        DEFAULT NULL,
  isEnabled           BOOLEAN     NOT NULL DEFAULT true,
  messageType         VARCHAR(10) NOT NULL DEFAULT embed,
  embedTemplateId     uuid        DEFAULT NULL,
  textTemplateId      uuid        DEFAULT NULL,
  containerTemplateId uuid        DEFAULT NULL,
  channelId           BIGINT      DEFAULT NULL,
  buttonsConfig       JSONB       DEFAULT NULL,
  isPremiumButtons    BOOLEAN     NOT NULL DEFAULT false,
  createdAt           TIMESTAMP   NOT NULL,
  updatedAt           TIMESTAMP   NOT NULL,
  PRIMARY KEY (id)
);

COMMENT ON TABLE WelcomeConfig IS 'Welcome message configuration per faction/hub';

COMMENT ON COLUMN WelcomeConfig.id IS 'Primary key';

COMMENT ON COLUMN WelcomeConfig.factionId IS 'FK to Faction (null if hub config)';

COMMENT ON COLUMN WelcomeConfig.factionHubId IS 'FK to FactionHub (null if faction config)';

COMMENT ON COLUMN WelcomeConfig.isEnabled IS 'Whether welcome messages are active';

COMMENT ON COLUMN WelcomeConfig.messageType IS 'Type: embed or container';

COMMENT ON COLUMN WelcomeConfig.embedTemplateId IS 'FK to EmbedTemplate to use (nullable)';

COMMENT ON COLUMN WelcomeConfig.textTemplateId IS 'FK to TextTemplate to use (nullable)';

COMMENT ON COLUMN WelcomeConfig.containerTemplateId IS 'FK to ContainerTemplate to use (nullable)';

COMMENT ON COLUMN WelcomeConfig.channelId IS 'Discord channel ID to send welcome message in';

COMMENT ON COLUMN WelcomeConfig.buttonsConfig IS 'Button configuration JSON (premium feature)';

COMMENT ON COLUMN WelcomeConfig.isPremiumButtons IS 'Whether premium buttons are enabled';

COMMENT ON COLUMN WelcomeConfig.createdAt IS 'Record creation timestamp';

COMMENT ON COLUMN WelcomeConfig.updatedAt IS 'Record last update timestamp';

ALTER TABLE FactionUser
  ADD CONSTRAINT FK_Faction_TO_FactionUser
    FOREIGN KEY (factionId)
    REFERENCES Faction (id);

ALTER TABLE FactionUser
  ADD CONSTRAINT FK_User_TO_FactionUser
    FOREIGN KEY (userId)
    REFERENCES User (id);

ALTER TABLE FactionHub
  ADD CONSTRAINT FK_User_TO_FactionHub
    FOREIGN KEY (ownerId)
    REFERENCES User (id);

ALTER TABLE Faction
  ADD CONSTRAINT FK_User_TO_Faction
    FOREIGN KEY (ownerId)
    REFERENCES User (id);

ALTER TABLE FactionGenre
  ADD CONSTRAINT FK_Faction_TO_FactionGenre
    FOREIGN KEY (factionId)
    REFERENCES Faction (id);

ALTER TABLE FactionGenre
  ADD CONSTRAINT FK_Genre_TO_FactionGenre
    FOREIGN KEY (genreId)
    REFERENCES Genre (id);

ALTER TABLE FactionHubGenre
  ADD CONSTRAINT FK_FactionHub_TO_FactionHubGenre
    FOREIGN KEY (factionHubId)
    REFERENCES FactionHub (id);

ALTER TABLE FactionHubGenre
  ADD CONSTRAINT FK_Genre_TO_FactionHubGenre
    FOREIGN KEY (genreId)
    REFERENCES Genre (id);

ALTER TABLE UserStats
  ADD CONSTRAINT FK_User_TO_UserStats
    FOREIGN KEY (userId)
    REFERENCES User (id);

ALTER TABLE FactionHubStats
  ADD CONSTRAINT FK_FactionHub_TO_FactionHubStats
    FOREIGN KEY (factionHubId)
    REFERENCES FactionHub (id);

ALTER TABLE FactionStats
  ADD CONSTRAINT FK_Faction_TO_FactionStats
    FOREIGN KEY (factionId)
    REFERENCES Faction (id);

ALTER TABLE UserDailyStats
  ADD CONSTRAINT FK_User_TO_UserDailyStats
    FOREIGN KEY (userId)
    REFERENCES User (id);

ALTER TABLE GuildDailyStats
  ADD CONSTRAINT FK_Faction_TO_GuildDailyStats
    FOREIGN KEY (factionId)
    REFERENCES Faction (id);

ALTER TABLE FactionHubDailyStats
  ADD CONSTRAINT FK_FactionHub_TO_FactionHubDailyStats
    FOREIGN KEY (factionHubId)
    REFERENCES FactionHub (id);

ALTER TABLE FactionHubFaction
  ADD CONSTRAINT FK_FactionHub_TO_FactionHubFaction
    FOREIGN KEY (factionHubId)
    REFERENCES FactionHub (id);

ALTER TABLE FactionHubFaction
  ADD CONSTRAINT FK_Faction_TO_FactionHubFaction
    FOREIGN KEY (factionId)
    REFERENCES Faction (id);

ALTER TABLE FactionHubUser
  ADD CONSTRAINT FK_FactionHub_TO_FactionHubUser
    FOREIGN KEY (factionHubId)
    REFERENCES FactionHub (id);

ALTER TABLE FactionHubUser
  ADD CONSTRAINT FK_User_TO_FactionHubUser
    FOREIGN KEY (userId)
    REFERENCES User (id);

ALTER TABLE Rank
  ADD CONSTRAINT FK_Faction_TO_Rank
    FOREIGN KEY (factionId)
    REFERENCES Faction (id);

ALTER TABLE RankPromotion
  ADD CONSTRAINT FK_Rank_TO_RankPromotion
    FOREIGN KEY (fromRankId)
    REFERENCES Rank (id);

ALTER TABLE RankPromotion
  ADD CONSTRAINT FK_Rank_TO_RankPromotion1
    FOREIGN KEY (toRankId)
    REFERENCES Rank (id);

ALTER TABLE FactionUser
  ADD CONSTRAINT FK_Rank_TO_FactionUser
    FOREIGN KEY (rankId)
    REFERENCES Rank (id);

ALTER TABLE RankHistory
  ADD CONSTRAINT FK_FactionUser_TO_RankHistory
    FOREIGN KEY (factionUserId)
    REFERENCES FactionUser (id);

ALTER TABLE RankHistory
  ADD CONSTRAINT FK_Rank_TO_RankHistory
    FOREIGN KEY (oldRankId)
    REFERENCES Rank (id);

ALTER TABLE RankHistory
  ADD CONSTRAINT FK_Rank_TO_RankHistory1
    FOREIGN KEY (newRankId)
    REFERENCES Rank (id);

ALTER TABLE RankHistory
  ADD CONSTRAINT FK_User_TO_RankHistory
    FOREIGN KEY (changedBy)
    REFERENCES User (id);

ALTER TABLE Rank
  ADD CONSTRAINT FK_FactionHub_TO_Rank
    FOREIGN KEY (factionHubId)
    REFERENCES FactionHub (id);

ALTER TABLE FactionHubUser
  ADD CONSTRAINT FK_Rank_TO_FactionHubUser
    FOREIGN KEY (rankId)
    REFERENCES Rank (id);

ALTER TABLE RankHistory
  ADD CONSTRAINT FK_FactionHubUser_TO_RankHistory
    FOREIGN KEY (factionHubUserId)
    REFERENCES FactionHubUser (id);

ALTER TABLE EmbedTemplate
  ADD CONSTRAINT FK_Faction_TO_EmbedTemplate
    FOREIGN KEY (factionId)
    REFERENCES Faction (id);

ALTER TABLE EmbedTemplate
  ADD CONSTRAINT FK_FactionHub_TO_EmbedTemplate
    FOREIGN KEY (factionHubId)
    REFERENCES FactionHub (id);

ALTER TABLE EmbedTemplate
  ADD CONSTRAINT FK_User_TO_EmbedTemplate
    FOREIGN KEY (createdBy)
    REFERENCES User (id);

ALTER TABLE WelcomeConfig
  ADD CONSTRAINT FK_Faction_TO_WelcomeConfig
    FOREIGN KEY (factionId)
    REFERENCES Faction (id);

ALTER TABLE WelcomeConfig
  ADD CONSTRAINT FK_FactionHub_TO_WelcomeConfig
    FOREIGN KEY (factionHubId)
    REFERENCES FactionHub (id);

ALTER TABLE WelcomeConfig
  ADD CONSTRAINT FK_EmbedTemplate_TO_WelcomeConfig
    FOREIGN KEY (embedTemplateId)
    REFERENCES EmbedTemplate (id);

ALTER TABLE RankPermission
  ADD CONSTRAINT FK_Rank_TO_RankPermission
    FOREIGN KEY (rankId)
    REFERENCES Rank (id);

ALTER TABLE RankPermission
  ADD CONSTRAINT FK_Permission_TO_RankPermission
    FOREIGN KEY (permissionId)
    REFERENCES Permission (id);

ALTER TABLE PromoLock
  ADD CONSTRAINT FK_FactionUser_TO_PromoLock
    FOREIGN KEY (factionUserId)
    REFERENCES FactionUser (id);

ALTER TABLE PromoLock
  ADD CONSTRAINT FK_FactionHubUser_TO_PromoLock
    FOREIGN KEY (factionHubUserId)
    REFERENCES FactionHubUser (id);

ALTER TABLE PromoLock
  ADD CONSTRAINT FK_User_TO_PromoLock
    FOREIGN KEY (lockedBy)
    REFERENCES User (id);

ALTER TABLE FactionConfig
  ADD CONSTRAINT FK_Faction_TO_FactionConfig
    FOREIGN KEY (factionId)
    REFERENCES Faction (id);

ALTER TABLE FactionHubConfig
  ADD CONSTRAINT FK_FactionHub_TO_FactionHubConfig
    FOREIGN KEY (factionHubId)
    REFERENCES FactionHub (id);

ALTER TABLE Event
  ADD CONSTRAINT FK_Faction_TO_Event
    FOREIGN KEY (factionId)
    REFERENCES Faction (id);

ALTER TABLE Event
  ADD CONSTRAINT FK_FactionHub_TO_Event
    FOREIGN KEY (factionHubId)
    REFERENCES FactionHub (id);

ALTER TABLE Event
  ADD CONSTRAINT FK_User_TO_Event
    FOREIGN KEY (hostUserId)
    REFERENCES User (id);

ALTER TABLE EventButton
  ADD CONSTRAINT FK_Faction_TO_EventButton
    FOREIGN KEY (factionId)
    REFERENCES Faction (id);

ALTER TABLE EventButton
  ADD CONSTRAINT FK_FactionHub_TO_EventButton
    FOREIGN KEY (factionHubId)
    REFERENCES FactionHub (id);

ALTER TABLE EventButton
  ADD CONSTRAINT FK_Rank_TO_EventButton
    FOREIGN KEY (requiredRankId)
    REFERENCES Rank (id);

ALTER TABLE EventRSVP
  ADD CONSTRAINT FK_Event_TO_EventRSVP
    FOREIGN KEY (eventId)
    REFERENCES Event (id);

ALTER TABLE EventRSVP
  ADD CONSTRAINT FK_User_TO_EventRSVP
    FOREIGN KEY (userId)
    REFERENCES User (id);

ALTER TABLE EventRSVP
  ADD CONSTRAINT FK_EventButton_TO_EventRSVP
    FOREIGN KEY (eventButtonId)
    REFERENCES EventButton (id);

ALTER TABLE EventLog
  ADD CONSTRAINT FK_Event_TO_EventLog
    FOREIGN KEY (eventId)
    REFERENCES Event (id);

ALTER TABLE EventLog
  ADD CONSTRAINT FK_Faction_TO_EventLog
    FOREIGN KEY (factionId)
    REFERENCES Faction (id);

ALTER TABLE EventLog
  ADD CONSTRAINT FK_FactionHub_TO_EventLog
    FOREIGN KEY (factionHubId)
    REFERENCES FactionHub (id);

ALTER TABLE EventLog
  ADD CONSTRAINT FK_User_TO_EventLog
    FOREIGN KEY (loggedBy)
    REFERENCES User (id);

ALTER TABLE EventAttendance
  ADD CONSTRAINT FK_EventLog_TO_EventAttendance
    FOREIGN KEY (eventLogId)
    REFERENCES EventLog (id);

ALTER TABLE EventAttendance
  ADD CONSTRAINT FK_User_TO_EventAttendance
    FOREIGN KEY (userId)
    REFERENCES User (id);

ALTER TABLE TextTemplate
  ADD CONSTRAINT FK_Faction_TO_TextTemplate
    FOREIGN KEY (factionId)
    REFERENCES Faction (id);

ALTER TABLE TextTemplate
  ADD CONSTRAINT FK_FactionHub_TO_TextTemplate
    FOREIGN KEY (factionHubId)
    REFERENCES FactionHub (id);

ALTER TABLE TextTemplate
  ADD CONSTRAINT FK_User_TO_TextTemplate
    FOREIGN KEY (createdBy)
    REFERENCES User (id);

ALTER TABLE ContainerTemplate
  ADD CONSTRAINT FK_Faction_TO_ContainerTemplate
    FOREIGN KEY (factionId)
    REFERENCES Faction (id);

ALTER TABLE ContainerTemplate
  ADD CONSTRAINT FK_FactionHub_TO_ContainerTemplate
    FOREIGN KEY (factionHubId)
    REFERENCES FactionHub (id);

ALTER TABLE ContainerTemplate
  ADD CONSTRAINT FK_User_TO_ContainerTemplate
    FOREIGN KEY (createdBy)
    REFERENCES User (id);

ALTER TABLE WelcomeConfig
  ADD CONSTRAINT FK_TextTemplate_TO_WelcomeConfig
    FOREIGN KEY (textTemplateId)
    REFERENCES TextTemplate (id);

ALTER TABLE WelcomeConfig
  ADD CONSTRAINT FK_ContainerTemplate_TO_WelcomeConfig
    FOREIGN KEY (containerTemplateId)
    REFERENCES ContainerTemplate (id);

ALTER TABLE PL5Blacklist
  ADD CONSTRAINT FK_User_TO_PL5Blacklist
    FOREIGN KEY (userId)
    REFERENCES User (id);

ALTER TABLE PL5Blacklist
  ADD CONSTRAINT FK_User_TO_PLBlacklist1
    FOREIGN KEY (issuedBy)
    REFERENCES User (id);

ALTER TABLE PL5BlacklistConfig
  ADD CONSTRAINT FK_Faction_TO_PL5BlacklistConfig
    FOREIGN KEY (factionId)
    REFERENCES Faction (id);

ALTER TABLE PL5BlacklistConfig
  ADD CONSTRAINT FK_FactionHub_TO_PL5BlacklistConfig
    FOREIGN KEY (factionHubId)
    REFERENCES FactionHub (id);

ALTER TABLE UserPoints
  ADD CONSTRAINT FK_FactionUser_TO_UserPoints
    FOREIGN KEY (factionUserId)
    REFERENCES FactionUser (id);

ALTER TABLE UserPoints
  ADD CONSTRAINT FK_FactionHubUser_TO_UserPoints
    FOREIGN KEY (factionHubUserId)
    REFERENCES FactionHubUser (id);

ALTER TABLE PointTransaction
  ADD CONSTRAINT FK_UserPoints_TO_PointTransaction
    FOREIGN KEY (userPointsId)
    REFERENCES UserPoints (id);

ALTER TABLE PointTransaction
  ADD CONSTRAINT FK_EventLog_TO_PointTransaction
    FOREIGN KEY (eventLogId)
    REFERENCES EventLog (id);

ALTER TABLE PointTransaction
  ADD CONSTRAINT FK_User_TO_PointTransaction
    FOREIGN KEY (grantedBy)
    REFERENCES User (id);

ALTER TABLE PromotionThreshold
  ADD CONSTRAINT FK_Rank_TO_PromotionThreshold
    FOREIGN KEY (rankId)
    REFERENCES Rank (id);

ALTER TABLE PromotionFlag
  ADD CONSTRAINT FK_FactionUser_TO_PromotionFlag
    FOREIGN KEY (factionUserId)
    REFERENCES FactionUser (id);

ALTER TABLE PromotionFlag
  ADD CONSTRAINT FK_FactionHubUser_TO_PromotionFlag
    FOREIGN KEY (factionHubUserId)
    REFERENCES FactionHubUser (id);

ALTER TABLE PromotionFlag
  ADD CONSTRAINT FK_Rank_TO_PromotionFlag
    FOREIGN KEY (currentRankId)
    REFERENCES Rank (id);

ALTER TABLE PromotionFlag
  ADD CONSTRAINT FK_User_TO_PromotionFlag
    FOREIGN KEY (reviewedBy)
    REFERENCES User (id);

ALTER TABLE EventType
  ADD CONSTRAINT FK_Faction_TO_EventType
    FOREIGN KEY (factionId)
    REFERENCES Faction (id);

ALTER TABLE EventType
  ADD CONSTRAINT FK_FactionHub_TO_EventType
    FOREIGN KEY (factionHubId)
    REFERENCES FactionHub (id);

ALTER TABLE EventRequest
  ADD CONSTRAINT FK_Faction_TO_EventRequest
    FOREIGN KEY (factionId)
    REFERENCES Faction (id);

ALTER TABLE EventRequest
  ADD CONSTRAINT FK_FactionHub_TO_EventRequest
    FOREIGN KEY (factionHubId)
    REFERENCES FactionHub (id);

ALTER TABLE EventRequest
  ADD CONSTRAINT FK_User_TO_EventRequest
    FOREIGN KEY (requestedBy)
    REFERENCES User (id);

ALTER TABLE EventRequest
  ADD CONSTRAINT FK_EventType_TO_EventRequest
    FOREIGN KEY (eventTypeId)
    REFERENCES EventType (id);

ALTER TABLE EventRequest
  ADD CONSTRAINT FK_User_TO_EventRequest1
    FOREIGN KEY (reviewedBy)
    REFERENCES User (id);

ALTER TABLE EventRequest
  ADD CONSTRAINT FK_Event_TO_EventRequest
    FOREIGN KEY (eventId)
    REFERENCES Event (id);

ALTER TABLE Event
  ADD CONSTRAINT FK_EventType_TO_Event
    FOREIGN KEY (eventTypeId)
    REFERENCES EventType (id);

ALTER TABLE Punishment
  ADD CONSTRAINT FK_Faction_TO_Punishment
    FOREIGN KEY (factionId)
    REFERENCES Faction (id);

ALTER TABLE Punishment
  ADD CONSTRAINT FK_FactionHub_TO_Punishment
    FOREIGN KEY (factionHubId)
    REFERENCES FactionHub (id);

ALTER TABLE Punishment
  ADD CONSTRAINT FK_User_TO_Punishment
    FOREIGN KEY (userId)
    REFERENCES User (id);

ALTER TABLE Punishment
  ADD CONSTRAINT FK_User_TO_Punishment1
    FOREIGN KEY (issuedBy)
    REFERENCES User (id);

ALTER TABLE Punishment
  ADD CONSTRAINT FK_PL5Blacklist_TO_Punishment
    FOREIGN KEY (pl5BlacklistId)
    REFERENCES PL5Blacklist (id);

ALTER TABLE ReactionRole
  ADD CONSTRAINT FK_ContainerTemplate_TO_ReactionRole
    FOREIGN KEY (containerTemplateId)
    REFERENCES ContainerTemplate (id);

ALTER TABLE ScheduledMessage
  ADD CONSTRAINT FK_Faction_TO_ScheduledMessage
    FOREIGN KEY (factionId)
    REFERENCES Faction (id);

ALTER TABLE ScheduledMessage
  ADD CONSTRAINT FK_FactionHub_TO_ScheduledMessage
    FOREIGN KEY (factionHubId)
    REFERENCES FactionHub (id);

ALTER TABLE ScheduledMessage
  ADD CONSTRAINT FK_EmbedTemplate_TO_ScheduledMessage
    FOREIGN KEY (embedTemplateId)
    REFERENCES EmbedTemplate (id);

ALTER TABLE ScheduledMessage
  ADD CONSTRAINT FK_TextTemplate_TO_ScheduledMessage
    FOREIGN KEY (textTemplateId)
    REFERENCES TextTemplate (id);

ALTER TABLE ScheduledMessage
  ADD CONSTRAINT FK_ContainerTemplate_TO_ScheduledMessage
    FOREIGN KEY (containerTemplateId)
    REFERENCES ContainerTemplate (id);

ALTER TABLE ScheduledMessage
  ADD CONSTRAINT FK_User_TO_ScheduledMessage
    FOREIGN KEY (createdByUserId)
    REFERENCES User (id);

ALTER TABLE ReactionRole
  ADD CONSTRAINT FK_EmbedTemplate_TO_ReactionRole
    FOREIGN KEY (embedTemplateId)
    REFERENCES EmbedTemplate (id);

ALTER TABLE ReactionRole
  ADD CONSTRAINT FK_TextTemplate_TO_ReactionRole
    FOREIGN KEY (textTemplateId)
    REFERENCES TextTemplate (id);
