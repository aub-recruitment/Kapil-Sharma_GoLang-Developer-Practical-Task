package models

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ContentType string

const (
	ContentTypeMovie       ContentType = "movie"
	ContentTypeSeries      ContentType = "series"
	ContentTypeDocumentary ContentType = "documentary"
	ContentTypeShort       ContentType = "short"
)

type Genre struct {
	ID          uuid.UUID      `gorm:"type:uuid;primary_key" json:"id"`
	Name        string         `gorm:"uniqueIndex;not null;size:100" json:"name"`
	Description string         `gorm:"type:text" json:"description"`
	CreatedAt   time.Time      `json:"created_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

func (g *Genre) BeforeCreate(tx *gorm.DB) error {
	if g.ID == uuid.Nil {
		g.ID = uuid.New()
	}
	return nil
}

type Content struct {
	ID                 uuid.UUID      `gorm:"type:uuid;primary_key" json:"id"`
	Title              string         `gorm:"not null;size:255" json:"title"`
	Description        string         `gorm:"type:text;not null" json:"description"`
	ContentType        ContentType    `gorm:"type:varchar(20);not null;default:'movie'" json:"content_type"`
	AccessLevel        AccessLevel    `gorm:"type:varchar(20);not null;default:'basic';index" json:"access_level"`
	IsPublic           bool           `gorm:"default:false" json:"is_public"`
	Thumbnail          string         `gorm:"size:500" json:"thumbnail"`
	VideoURL           string         `gorm:"size:500;not null" json:"video_url"`
	TrailerURL         string         `gorm:"size:500" json:"trailer_url"`
	DurationMinutes    int            `gorm:"not null" json:"duration_minutes"`
	ReleaseDate        time.Time      `gorm:"not null;index" json:"release_date"`
	Rating             float64        `gorm:"default:0" json:"rating"`
	TotalViews         int            `gorm:"default:0" json:"total_views"`
	Director           string         `gorm:"size:255" json:"director"`
	Cast               string         `gorm:"type:text" json:"cast"`
	Language           string         `gorm:"size:100;default:'English'" json:"language"`
	SubtitlesAvailable bool           `gorm:"default:false" json:"subtitles_available"`
	IsActive           bool           `gorm:"default:true;index" json:"is_active"`
	IsFeatured         bool           `gorm:"default:false" json:"is_featured"`
	CreatedAt          time.Time      `json:"created_at"`
	UpdatedAt          time.Time      `json:"updated_at"`
	DeletedAt          gorm.DeletedAt `gorm:"index" json:"-"`

	// Relationships
	Genres   []Genre        `gorm:"many2many:content_genres;" json:"genres,omitempty"`
	Seasons  []Season       `gorm:"foreignKey:ContentID" json:"seasons,omitempty"`
}

func (c *Content) BeforeCreate(tx *gorm.DB) error {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	return nil
}

func (c *Content) CastList() []string {
	if c.Cast == "" {
		return []string{}
	}
	castMembers := strings.Split(c.Cast, ",")
	result := make([]string, 0, len(castMembers))
	for _, member := range castMembers {
		trimmed := strings.TrimSpace(member)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

type Season struct {
	ID           uuid.UUID      `gorm:"type:uuid;primary_key" json:"id"`
	ContentID    uuid.UUID      `gorm:"type:uuid;not null;index" json:"content_id"`
	SeasonNumber int            `gorm:"not null" json:"season_number"`
	Title        string         `gorm:"size:255" json:"title"`
	Description  string         `gorm:"type:text" json:"description"`
	ReleaseDate  *time.Time     `json:"release_date,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`

	// Relationships
	Content  Content   `gorm:"foreignKey:ContentID" json:"content,omitempty"`
	Episodes []Episode `gorm:"foreignKey:SeasonID" json:"episodes,omitempty"`
}

func (s *Season) BeforeCreate(tx *gorm.DB) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	return nil
}

type Episode struct {
	ID              uuid.UUID      `gorm:"type:uuid;primary_key" json:"id"`
	SeasonID        uuid.UUID      `gorm:"type:uuid;not null;index" json:"season_id"`
	EpisodeNumber   int            `gorm:"not null" json:"episode_number"`
	Title           string         `gorm:"not null;size:255" json:"title"`
	Description     string         `gorm:"type:text" json:"description"`
	DurationMinutes int            `gorm:"not null" json:"duration_minutes"`
	VideoURL        string         `gorm:"size:500;not null" json:"video_url"`
	Thumbnail       string         `gorm:"size:500" json:"thumbnail"`
	ReleaseDate     *time.Time     `json:"release_date,omitempty"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`

	// Relationships
	Season Season `gorm:"foreignKey:SeasonID" json:"season,omitempty"`
}

func (e *Episode) BeforeCreate(tx *gorm.DB) error {
	if e.ID == uuid.Nil {
		e.ID = uuid.New()
	}
	return nil
}
