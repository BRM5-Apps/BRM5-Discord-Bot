package models

import "gorm.io/gorm"

// AutoMigrate automatically creates or updates all model tables
func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		// Core Entities
		&User{},
		&Faction{},
		&FactionHub{},
		&FactionHubFaction{},

		// Membership
		&FactionUser{},
		&FactionHubUser{},

		// Ranks & Permissions
		&Rank{},
		&Permission{},
		&RankPermission{},
		&RankPromotion{},
		&RankHistory{},
		&PromoLock{},

		// Events
		&EventType{},
		&Event{},
		&EventButton{},
		&EventRSVP{},
		&EventLog{},
		&EventAttendance{},
		&EventRequest{},

		// Templates
		&EmbedTemplate{},
		&ContainerTemplate{},
		&TextTemplate{},

		// Config
		&WelcomeConfig{},
		&FactionConfig{},
		&FactionHubConfig{},

		// Moderation
		&Punishment{},
		&PL5Blacklist{},
		&PL5BlacklistConfig{},
		&PunishmentNotification{},
		&PunishmentNotificationConfig{},
		&AutoModerationConfig{},
		&CrossFactionCheck{},
		&PunishmentAppeal{},

		// Points & Promotions
		&UserPoints{},
		&PointTransaction{},
		&PromotionThreshold{},
		&PromotionFlag{},

		// Stats
		&UserStats{},
		&UserDailyStats{},
		&FactionStats{},
		&FactionHubStats{},
		&FactionHubDailyStats{},
		&GuildDailyStats{},

		// Misc
		&ReactionRole{},
		&ScheduledMessage{},
	)
}
