package handlers

import (
	"time"

	"github.com/google/uuid"
	"github.com/streaming-platform/internal/models"
)

// Auth DTOs
type RegisterRequest struct {
	Email     string `json:"email" validate:"required,email"`
	Password  string `json:"password" validate:"required,password"`
	FirstName string `json:"first_name" validate:"required,min=1,max=100"`
	LastName  string `json:"last_name" validate:"required,min=1,max=100"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type UpdateProfileRequest struct {
	FirstName      string `json:"first_name" validate:"omitempty,min=1,max=100"`
	LastName       string `json:"last_name" validate:"omitempty,min=1,max=100"`
	Bio            string `json:"bio" validate:"omitempty,max=500"`
	ProfilePicture string `json:"profile_picture" validate:"omitempty,url"`
	PhoneNumber    string `json:"phone_number" validate:"omitempty,phone"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" validate:"required"`
	NewPassword     string `json:"new_password" validate:"required,password"`
}

// Subscription DTOs
type CreatePlanRequest struct {
	Name              string             `json:"name" validate:"required,min=1,max=100"`
	Description       string             `json:"description" validate:"required"`
	Price             float64            `json:"price" validate:"required,gte=0"`
	ValidityDays      int                `json:"validity_days" validate:"required,gte=1"`
	AccessLevel       models.AccessLevel `json:"access_level" validate:"required,oneof=free basic premium"`
	MaxDevicesAllowed int                `json:"max_devices_allowed" validate:"required,gte=1"`
	Resolution        models.Resolution  `json:"resolution" validate:"required,oneof=480p 720p 1080p 4K"`
}

type UpdatePlanRequest struct {
	Name              string             `json:"name" validate:"omitempty,min=1,max=100"`
	Description       string             `json:"description" validate:"omitempty"`
	Price             float64            `json:"price" validate:"omitempty,gte=0"`
	ValidityDays      int                `json:"validity_days" validate:"omitempty,gte=1"`
	AccessLevel       models.AccessLevel `json:"access_level" validate:"omitempty,oneof=free basic premium"`
	MaxDevicesAllowed int                `json:"max_devices_allowed" validate:"omitempty,gte=1"`
	Resolution        models.Resolution  `json:"resolution" validate:"omitempty,oneof=480p 720p 1080p 4K"`
	IsActive          *bool              `json:"is_active" validate:"omitempty"`
}

type SubscribeRequest struct {
	PlanID    uuid.UUID `json:"plan_id" validate:"required"`
	PaymentID string    `json:"payment_id" validate:"required"`
	AutoRenew bool      `json:"auto_renew"`
}

// Content DTOs
type CreateGenreRequest struct {
	Name        string `json:"name" validate:"required,min=1,max=100"`
	Description string `json:"description"`
}

type CreateContentRequest struct {
	Title              string              `json:"title" validate:"required,min=1,max=255"`
	Description        string              `json:"description" validate:"required"`
	ContentType        models.ContentType  `json:"content_type" validate:"required,oneof=movie series documentary short"`
	GenreIDs           []uuid.UUID         `json:"genre_ids" validate:"required,min=1"`
	AccessLevel        models.AccessLevel  `json:"access_level" validate:"required,oneof=free basic premium"`
	IsPublic           bool                `json:"is_public"`
	Thumbnail          string              `json:"thumbnail" validate:"omitempty,url"`
	VideoURL           string              `json:"video_url" validate:"required,url"`
	TrailerURL         string              `json:"trailer_url" validate:"omitempty,url"`
	DurationMinutes    int                 `json:"duration_minutes" validate:"required,gte=1"`
	ReleaseDate        time.Time           `json:"release_date" validate:"required"`
	Director           string              `json:"director"`
	Cast               string              `json:"cast"`
	Language           string              `json:"language"`
	SubtitlesAvailable bool                `json:"subtitles_available"`
	IsFeatured         bool                `json:"is_featured"`
}

type UpdateContentRequest struct {
	Title              string              `json:"title" validate:"omitempty,min=1,max=255"`
	Description        string              `json:"description"`
	ContentType        models.ContentType  `json:"content_type" validate:"omitempty,oneof=movie series documentary short"`
	GenreIDs           []uuid.UUID         `json:"genre_ids"`
	AccessLevel        models.AccessLevel  `json:"access_level" validate:"omitempty,oneof=free basic premium"`
	IsPublic           *bool               `json:"is_public"`
	Thumbnail          string              `json:"thumbnail" validate:"omitempty,url"`
	VideoURL           string              `json:"video_url" validate:"omitempty,url"`
	TrailerURL         string              `json:"trailer_url" validate:"omitempty,url"`
	DurationMinutes    int                 `json:"duration_minutes" validate:"omitempty,gte=1"`
	ReleaseDate        *time.Time          `json:"release_date"`
	Director           string              `json:"director"`
	Cast               string              `json:"cast"`
	Language           string              `json:"language"`
	SubtitlesAvailable *bool               `json:"subtitles_available"`
	IsFeatured         *bool               `json:"is_featured"`
	IsActive           *bool               `json:"is_active"`
}

type CreateSeasonRequest struct {
	SeasonNumber int        `json:"season_number" validate:"required,gte=1"`
	Title        string     `json:"title"`
	Description  string     `json:"description"`
	ReleaseDate  *time.Time `json:"release_date"`
}

type CreateEpisodeRequest struct {
	EpisodeNumber   int        `json:"episode_number" validate:"required,gte=1"`
	Title           string     `json:"title" validate:"required,min=1,max=255"`
	Description     string     `json:"description"`
	DurationMinutes int        `json:"duration_minutes" validate:"required,gte=1"`
	VideoURL        string     `json:"video_url" validate:"required,url"`
	Thumbnail       string     `json:"thumbnail" validate:"omitempty,url"`
	ReleaseDate     *time.Time `json:"release_date"`
}

// Watch History DTOs
type UpdateWatchProgressRequest struct {
	ContentID            uuid.UUID  `json:"content_id" validate:"required"`
	EpisodeID            *uuid.UUID `json:"episode_id"`
	ProgressSeconds      int        `json:"progress_seconds" validate:"required,gte=0"`
	TotalDurationSeconds int        `json:"total_duration_seconds" validate:"required,gte=1"`
	DeviceID             string     `json:"device_id"`
}

// Active Session DTOs
type RegisterSessionRequest struct {
	DeviceID   string `json:"device_id" validate:"required"`
	DeviceName string `json:"device_name"`
	DeviceType string `json:"device_type"`
}
