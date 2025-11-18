package services

import (
	"errors"

	"github.com/google/uuid"
	"github.com/streaming-platform/internal/database"
	"github.com/streaming-platform/internal/models"
	"gorm.io/gorm"
)

var (
	ErrContentNotFound   = errors.New("content not found")
	ErrAccessDenied      = errors.New("access denied: subscription level insufficient")
	ErrGenreNotFound     = errors.New("genre not found")
	ErrSeasonNotFound    = errors.New("season not found")
	ErrEpisodeNotFound   = errors.New("episode not found")
)

// ContentService manages content catalog including movies, series,
// documentaries, genres, seasons, and episodes. It also handles
// content access control based on subscription tiers.
type ContentService struct{}

func NewContentService() *ContentService {
	return &ContentService{}
}

// Genre Management
func (s *ContentService) CreateGenre(genre *models.Genre) error {
	return database.GetDB().Create(genre).Error
}

func (s *ContentService) GetAllGenres() ([]models.Genre, error) {
	var genres []models.Genre
	if err := database.GetDB().Order("name ASC").Find(&genres).Error; err != nil {
		return nil, err
	}
	return genres, nil
}

func (s *ContentService) GetGenreByID(genreID uuid.UUID) (*models.Genre, error) {
	var genre models.Genre
	if err := database.GetDB().First(&genre, "id = ?", genreID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrGenreNotFound
		}
		return nil, err
	}
	return &genre, nil
}

// Content Management
func (s *ContentService) CreateContent(content *models.Content, genreIDs []uuid.UUID) error {
	// Start transaction
	return database.GetDB().Transaction(func(tx *gorm.DB) error {
		// Create content
		if err := tx.Create(content).Error; err != nil {
			return err
		}

		// Associate genres
		if len(genreIDs) > 0 {
			var genres []models.Genre
			if err := tx.Where("id IN ?", genreIDs).Find(&genres).Error; err != nil {
				return err
			}
			if err := tx.Model(content).Association("Genres").Replace(genres); err != nil {
				return err
			}
		}

		return nil
	})
}

func (s *ContentService) UpdateContent(contentID uuid.UUID, updates map[string]interface{}, genreIDs []uuid.UUID) (*models.Content, error) {
	var content models.Content
	if err := database.GetDB().First(&content, "id = ?", contentID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrContentNotFound
		}
		return nil, err
	}

	err := database.GetDB().Transaction(func(tx *gorm.DB) error {
		if len(updates) > 0 {
			if err := tx.Model(&content).Updates(updates).Error; err != nil {
				return err
			}
		}

		// Update genres if provided
		if genreIDs != nil {
			var genres []models.Genre
			if err := tx.Where("id IN ?", genreIDs).Find(&genres).Error; err != nil {
				return err
			}
			if err := tx.Model(&content).Association("Genres").Replace(genres); err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	// Reload content with genres
	if err := database.GetDB().Preload("Genres").First(&content, "id = ?", contentID).Error; err != nil {
		return nil, err
	}

	return &content, nil
}

func (s *ContentService) DeleteContent(contentID uuid.UUID) error {
	result := database.GetDB().Delete(&models.Content{}, "id = ?", contentID)
	if result.RowsAffected == 0 {
		return ErrContentNotFound
	}
	return result.Error
}

func (s *ContentService) GetContentByID(contentID uuid.UUID) (*models.Content, error) {
	var content models.Content
	if err := database.GetDB().Preload("Genres").Preload("Seasons.Episodes").First(&content, "id = ?", contentID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrContentNotFound
		}
		return nil, err
	}
	return &content, nil
}

type ContentFilter struct {
	ContentType models.ContentType
	GenreID     uuid.UUID
	AccessLevel models.AccessLevel
	IsFeatured  *bool
	IsPublic    *bool
	Search      string
	Page        int
	PageSize    int
}

func (s *ContentService) ListContent(filter ContentFilter) ([]models.Content, int64, error) {
	var contents []models.Content
	var totalCount int64

	query := database.GetDB().Model(&models.Content{}).Where("is_active = ?", true)

	// Apply filters
	if filter.ContentType != "" {
		query = query.Where("content_type = ?", filter.ContentType)
	}
	if filter.AccessLevel != "" {
		query = query.Where("access_level = ?", filter.AccessLevel)
	}
	if filter.IsFeatured != nil {
		query = query.Where("is_featured = ?", *filter.IsFeatured)
	}
	if filter.IsPublic != nil {
		query = query.Where("is_public = ?", *filter.IsPublic)
	}
	if filter.Search != "" {
		searchTerm := "%" + filter.Search + "%"
		query = query.Where("title LIKE ? OR description LIKE ?", searchTerm, searchTerm)
	}
	if filter.GenreID != uuid.Nil {
		query = query.Joins("JOIN content_genres ON content_genres.content_id = contents.id").
			Where("content_genres.genre_id = ?", filter.GenreID)
	}

	// Get total count
	if err := query.Count(&totalCount).Error; err != nil {
		return nil, 0, err
	}

	// Pagination
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PageSize < 1 {
		filter.PageSize = 20
	}
	offset := (filter.Page - 1) * filter.PageSize

	// Fetch contents
	if err := query.Preload("Genres").
		Offset(offset).
		Limit(filter.PageSize).
		Order("created_at DESC").
		Find(&contents).Error; err != nil {
		return nil, 0, err
	}

	return contents, totalCount, nil
}

func (s *ContentService) GetFeaturedContent(limit int) ([]models.Content, error) {
	var contents []models.Content
	if err := database.GetDB().Preload("Genres").
		Where("is_active = ? AND is_featured = ?", true, true).
		Limit(limit).
		Order("created_at DESC").
		Find(&contents).Error; err != nil {
		return nil, err
	}
	return contents, nil
}

func (s *ContentService) GetPublicContent() ([]models.Content, error) {
	var contents []models.Content
	if err := database.GetDB().Preload("Genres").
		Where("is_active = ? AND is_public = ?", true, true).
		Order("created_at DESC").
		Find(&contents).Error; err != nil {
		return nil, err
	}
	return contents, nil
}

// CheckContentAccess determines if a user can access content based on their subscription level.
// Premium users can access all content, Basic users can access Free and Basic content,
// Free users can only access Free content.
func (s *ContentService) CheckContentAccess(content *models.Content, userAccessLevel models.AccessLevel) bool {
	// Premium users can access everything
	if userAccessLevel == models.AccessLevelPremium {
		return true
	}

	// Basic users can access free and basic content
	if userAccessLevel == models.AccessLevelBasic {
		return content.AccessLevel == models.AccessLevelFree || content.AccessLevel == models.AccessLevelBasic
	}

	// Free users can only access free content
	return content.AccessLevel == models.AccessLevelFree
}

func (s *ContentService) IncrementViews(contentID uuid.UUID) error {
	return database.GetDB().Model(&models.Content{}).Where("id = ?", contentID).
		Update("total_views", gorm.Expr("total_views + 1")).Error
}

// Season Management
func (s *ContentService) CreateSeason(season *models.Season) error {
	return database.GetDB().Create(season).Error
}

func (s *ContentService) GetSeasonByID(seasonID uuid.UUID) (*models.Season, error) {
	var season models.Season
	if err := database.GetDB().Preload("Episodes").First(&season, "id = ?", seasonID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrSeasonNotFound
		}
		return nil, err
	}
	return &season, nil
}

// Episode Management
func (s *ContentService) CreateEpisode(episode *models.Episode) error {
	return database.GetDB().Create(episode).Error
}

func (s *ContentService) GetEpisodeByID(episodeID uuid.UUID) (*models.Episode, error) {
	var episode models.Episode
	if err := database.GetDB().Preload("Season.Content").First(&episode, "id = ?", episodeID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrEpisodeNotFound
		}
		return nil, err
	}
	return &episode, nil
}
