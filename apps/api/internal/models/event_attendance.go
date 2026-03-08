package models

import (
	"github.com/google/uuid"
	"time"
)

type EventAttendance struct {
	ID               uuid.UUID  `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	EventLogID       uuid.UUID  `gorm:"type:uuid;not null;index" json:"event_log_id"`   // FK to EventLog
	UserID           uuid.UUID  `gorm:"type:uuid;not null;index" json:"user_id"`       // FK to User
	JoinedVcAt       *time.Time `gorm:"type:timestamptz" json:"joined_vc_at"`         // when user joined VC
	LeftVcAt         *time.Time `gorm:"type:timestamptz" json:"left_vc_at"`           // when user left VC
	TotalSeconds     *int       `json:"total_seconds"`                                  // total seconds in VC
	AttendancePercent *int      `json:"attendance_percent"`                             // percentage of event duration
	MetThreshold     bool       `gorm:"not null;default:false" json:"met_threshold"`   // met minimum threshold
	CreatedAt        time.Time  `gorm:"autoCreateTime" json:"created_at"`

	// Relations
	EventLog *EventLog `gorm:"foreignKey:EventLogID;references:ID;constraint:OnDelete:CASCADE" json:"event_log,omitempty"`
	User     *User     `gorm:"foreignKey:UserID;references:ID;constraint:OnDelete:CASCADE" json:"user,omitempty"`
}

func (EventAttendance) TableName() string {
	return "EventAttendance"
}
