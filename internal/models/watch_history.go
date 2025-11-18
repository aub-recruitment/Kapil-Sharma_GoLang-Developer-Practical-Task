package models

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type WatchStatus string

const (
	WatchStatusStarted   WatchStatus = "started"
	WatchStatusPaused    WatchStatus = "paused"
	WatchStatusCompleted WatchStatus = "completed"
)

type WatchHistory struct {
	ID                   uuid.UUID      `gorm:"type:uuid;primary_key" json:"id"`
	UserID               uuid.UUID      `gorm:"type:uuid;not null;index" json:"user_id"`
	ContentID            uuid.UUID      `gorm:"type:uuid;not null" json:"content_id"`
	EpisodeID            *uuid.UUID     `gorm:"type:uuid" json:"episode_id,omitempty"`
	ProgressSeconds      int            `gorm:"default:0" json:"progress_seconds"`
	TotalDurationSeconds int            `gorm:"not null" json:"total_duration_seconds"`
	ProgressPercentage   float64        `gorm:"default:0" json:"progress_percentage"`
	Status               WatchStatus    `gorm:"type:varchar(20);default:'started'" json:"status"`
	StartedAt            time.Time      `gorm:"autoCreateTime" json:"started_at"`
	LastWatchedAt        time.Time      `gorm:"autoUpdateTime;index" json:"last_watched_at"`
	CompletedAt          *time.Time     `json:"completed_at,omitempty"`
	DeviceID             string         `gorm:"size:255" json:"device_id"`
	DeletedAt            gorm.DeletedAt `gorm:"index" json:"-"`

	// Relationships
	User    User     `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Content Content  `gorm:"foreignKey:ContentID" json:"content,omitempty"`
	Episode *Episode `gorm:"foreignKey:EpisodeID" json:"episode,omitempty"`
}

func (w *WatchHistory) BeforeCreate(tx *gorm.DB) error {
	if w.ID == uuid.Nil {
		w.ID = uuid.New()
	}
	return nil
}

func (w *WatchHistory) BeforeSave(tx *gorm.DB) error {
	// Calculate progress percentage
	if w.TotalDurationSeconds > 0 {
		w.ProgressPercentage = (float64(w.ProgressSeconds) / float64(w.TotalDurationSeconds)) * 100
	}

	// Auto-update status based on progress
	if w.ProgressPercentage >= 95 {
		w.Status = WatchStatusCompleted
		if w.CompletedAt == nil {
			now := time.Now()
			w.CompletedAt = &now
		}
	} else if w.ProgressSeconds > 0 {
		w.Status = WatchStatusPaused
	}

	return nil
}

func (w *WatchHistory) IsCompleted() bool {
	return w.Status == WatchStatusCompleted
}

func (w *WatchHistory) ResumePositionFormatted() string {
	hours := w.ProgressSeconds / 3600
	minutes := (w.ProgressSeconds % 3600) / 60
	seconds := w.ProgressSeconds % 60

	if hours > 0 {
		return fmt.Sprintf("%02d:%02d:%02d", hours, minutes, seconds)
	}
	return fmt.Sprintf("%02d:%02d", minutes, seconds)
}

type ContentRecommendation struct {
	ID        uuid.UUID      `gorm:"type:uuid;primary_key" json:"id"`
	UserID    uuid.UUID      `gorm:"type:uuid;not null;index" json:"user_id"`
	ContentID uuid.UUID      `gorm:"type:uuid;not null" json:"content_id"`
	Score     float64        `gorm:"default:0" json:"score"`
	Reason    string         `gorm:"size:255" json:"reason"`
	IsActive  bool           `gorm:"default:true" json:"is_active"`
	CreatedAt time.Time      `json:"created_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// Relationships
	User    User    `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Content Content `gorm:"foreignKey:ContentID" json:"content,omitempty"`
}

func (r *ContentRecommendation) BeforeCreate(tx *gorm.DB) error {
	if r.ID == uuid.Nil {
		r.ID = uuid.New()
	}
	return nil
}
