/*
Package models defines the data structures and database schemas for the streaming platform.

This package contains GORM model definitions that map to database tables, along with
helper methods and type definitions. Models implement GORM hooks for automatic ID
generation and business logic like auto-updating watch status.

Core models:
  - User: User accounts with profiles and authentication
  - SubscriptionPlan: Defines subscription tiers and their features
  - UserSubscription: Links users to plans with billing info
  - ActiveSession: Tracks device sessions for concurrent stream limits
  - Content: Video content metadata (movies, series, documentaries)
  - Genre: Content categorization
  - Season/Episode: Series structure
  - WatchHistory: User viewing progress and status
  - ContentRecommendation: Personalized content suggestions
*/
package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID             uuid.UUID      `gorm:"type:uuid;primary_key" json:"id"`
	Email          string         `gorm:"uniqueIndex;not null" json:"email"`
	Password       string         `gorm:"not null" json:"-"`
	FirstName      string         `gorm:"size:100" json:"first_name"`
	LastName       string         `gorm:"size:100" json:"last_name"`
	Bio            string         `gorm:"type:text" json:"bio"`
	ProfilePicture string         `gorm:"size:500" json:"profile_picture"`
	PhoneNumber    string         `gorm:"size:20" json:"phone_number"`
	IsAdmin        bool           `gorm:"default:false" json:"is_admin"`
	IsActive       bool           `gorm:"default:true" json:"is_active"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`

	// Relationships
	Subscriptions []UserSubscription `gorm:"foreignKey:UserID" json:"subscriptions,omitempty"`
	WatchHistory  []WatchHistory     `gorm:"foreignKey:UserID" json:"watch_history,omitempty"`
}

func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	return nil
}

func (u *User) FullName() string {
	return u.FirstName + " " + u.LastName
}

// UserResponse is the response structure for user data (without sensitive info)
type UserResponse struct {
	ID             uuid.UUID `json:"id"`
	Email          string    `json:"email"`
	FirstName      string    `json:"first_name"`
	LastName       string    `json:"last_name"`
	Bio            string    `json:"bio"`
	ProfilePicture string    `json:"profile_picture"`
	PhoneNumber    string    `json:"phone_number"`
	IsAdmin        bool      `json:"is_admin"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (u *User) ToResponse() UserResponse {
	return UserResponse{
		ID:             u.ID,
		Email:          u.Email,
		FirstName:      u.FirstName,
		LastName:       u.LastName,
		Bio:            u.Bio,
		ProfilePicture: u.ProfilePicture,
		PhoneNumber:    u.PhoneNumber,
		IsAdmin:        u.IsAdmin,
		CreatedAt:      u.CreatedAt,
		UpdatedAt:      u.UpdatedAt,
	}
}
