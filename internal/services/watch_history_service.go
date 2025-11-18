package services

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/streaming-platform/internal/database"
	"github.com/streaming-platform/internal/models"
	"gorm.io/gorm"
)

var (
	ErrWatchHistoryNotFound = errors.New("watch history not found")
)

// WatchHistoryService tracks user viewing progress, manages watch history,
// and generates personalized content recommendations based on viewing patterns.
type WatchHistoryService struct{}

func NewWatchHistoryService() *WatchHistoryService {
	return &WatchHistoryService{}
}

func (s *WatchHistoryService) UpdateProgress(userID, contentID uuid.UUID, episodeID *uuid.UUID, progressSeconds, totalDurationSeconds int, deviceID string) (*models.WatchHistory, error) {
	var history models.WatchHistory

	// Try to find existing record
	query := database.GetDB().Where("user_id = ? AND content_id = ?", userID, contentID)
	if episodeID != nil {
		query = query.Where("episode_id = ?", *episodeID)
	} else {
		query = query.Where("episode_id IS NULL")
	}

	err := query.First(&history).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		// Create new record
		history = models.WatchHistory{
			UserID:               userID,
			ContentID:            contentID,
			EpisodeID:            episodeID,
			ProgressSeconds:      progressSeconds,
			TotalDurationSeconds: totalDurationSeconds,
			Status:               models.WatchStatusStarted,
			DeviceID:             deviceID,
		}
		if err := database.GetDB().Create(&history).Error; err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	} else {
		// Update existing record
		history.ProgressSeconds = progressSeconds
		history.TotalDurationSeconds = totalDurationSeconds
		history.DeviceID = deviceID
		history.LastWatchedAt = time.Now()
		if err := database.GetDB().Save(&history).Error; err != nil {
			return nil, err
		}
	}

	// Load relationships
	database.GetDB().Preload("Content.Genres").Preload("Episode.Season").First(&history, "id = ?", history.ID)

	return &history, nil
}

func (s *WatchHistoryService) GetWatchHistory(userID uuid.UUID, page, pageSize int) ([]models.WatchHistory, int64, error) {
	var histories []models.WatchHistory
	var totalCount int64

	query := database.GetDB().Model(&models.WatchHistory{}).Where("user_id = ?", userID)

	if err := query.Count(&totalCount).Error; err != nil {
		return nil, 0, err
	}

	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	if err := query.Preload("Content.Genres").Preload("Episode.Season").
		Offset(offset).
		Limit(pageSize).
		Order("last_watched_at DESC").
		Find(&histories).Error; err != nil {
		return nil, 0, err
	}

	return histories, totalCount, nil
}

func (s *WatchHistoryService) GetContinueWatching(userID uuid.UUID, limit int) ([]models.WatchHistory, error) {
	var histories []models.WatchHistory

	if err := database.GetDB().Preload("Content.Genres").Preload("Episode.Season").
		Where("user_id = ? AND status != ?", userID, models.WatchStatusCompleted).
		Order("last_watched_at DESC").
		Limit(limit).
		Find(&histories).Error; err != nil {
		return nil, err
	}

	return histories, nil
}

func (s *WatchHistoryService) GetRecentlyWatched(userID uuid.UUID, limit int) ([]models.WatchHistory, error) {
	var histories []models.WatchHistory

	if err := database.GetDB().Preload("Content.Genres").Preload("Episode.Season").
		Where("user_id = ?", userID).
		Order("last_watched_at DESC").
		Limit(limit).
		Find(&histories).Error; err != nil {
		return nil, err
	}

	return histories, nil
}

func (s *WatchHistoryService) GetCompletedContent(userID uuid.UUID, limit int) ([]models.WatchHistory, error) {
	var histories []models.WatchHistory

	if err := database.GetDB().Preload("Content.Genres").Preload("Episode.Season").
		Where("user_id = ? AND status = ?", userID, models.WatchStatusCompleted).
		Order("completed_at DESC").
		Limit(limit).
		Find(&histories).Error; err != nil {
		return nil, err
	}

	return histories, nil
}

func (s *WatchHistoryService) DeleteWatchHistory(userID, historyID uuid.UUID) error {
	result := database.GetDB().Where("id = ? AND user_id = ?", historyID, userID).Delete(&models.WatchHistory{})
	if result.RowsAffected == 0 {
		return ErrWatchHistoryNotFound
	}
	return result.Error
}

func (s *WatchHistoryService) GetContentProgress(userID, contentID uuid.UUID, episodeID *uuid.UUID) (*models.WatchHistory, error) {
	var history models.WatchHistory

	query := database.GetDB().Where("user_id = ? AND content_id = ?", userID, contentID)
	if episodeID != nil {
		query = query.Where("episode_id = ?", *episodeID)
	} else {
		query = query.Where("episode_id IS NULL")
	}

	if err := query.Preload("Content.Genres").Preload("Episode.Season").First(&history).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrWatchHistoryNotFound
		}
		return nil, err
	}

	return &history, nil
}

// GenerateRecommendations creates personalized content suggestions based on
// the user's watch history. It analyzes genre preferences from viewed content
// and recommends similar unwatched content. For users without watch history,
// it returns featured content.
func (s *WatchHistoryService) GenerateRecommendations(userID uuid.UUID) ([]models.ContentRecommendation, error) {
	// Get user's watch history to understand preferences
	var watchedGenres []uuid.UUID
	database.GetDB().Raw(`
		SELECT DISTINCT cg.genre_id
		FROM watch_histories wh
		JOIN content_genres cg ON cg.content_id = wh.content_id
		WHERE wh.user_id = ?
	`, userID).Scan(&watchedGenres)

	if len(watchedGenres) == 0 {
		// No watch history, return featured content
		var recommendations []models.ContentRecommendation
		var featuredContent []models.Content
		database.GetDB().Where("is_active = ? AND is_featured = ?", true, true).
			Limit(10).Find(&featuredContent)

		for _, content := range featuredContent {
			rec := models.ContentRecommendation{
				UserID:    userID,
				ContentID: content.ID,
				Score:     50.0,
				Reason:    "Featured content",
				IsActive:  true,
			}
			recommendations = append(recommendations, rec)
		}
		return recommendations, nil
	}

	// Clear old recommendations
	database.GetDB().Where("user_id = ?", userID).Delete(&models.ContentRecommendation{})

	// Get content in same genres that user hasn't watched
	var recommendedContent []models.Content
	database.GetDB().Distinct("contents.*").
		Joins("JOIN content_genres cg ON cg.content_id = contents.id").
		Where("cg.genre_id IN ? AND contents.is_active = ?", watchedGenres, true).
		Where("contents.id NOT IN (SELECT content_id FROM watch_histories WHERE user_id = ?)", userID).
		Order("contents.rating DESC").
		Limit(20).
		Find(&recommendedContent)

	var recommendations []models.ContentRecommendation
	for i, content := range recommendedContent {
		score := 100.0 - float64(i*3) // Higher ranked items get higher scores
		rec := models.ContentRecommendation{
			UserID:    userID,
			ContentID: content.ID,
			Score:     score,
			Reason:    "Based on your watch history",
			IsActive:  true,
		}
		database.GetDB().Create(&rec)
		recommendations = append(recommendations, rec)
	}

	return recommendations, nil
}

func (s *WatchHistoryService) GetRecommendations(userID uuid.UUID, limit int) ([]models.ContentRecommendation, error) {
	var recommendations []models.ContentRecommendation

	if err := database.GetDB().Preload("Content.Genres").
		Where("user_id = ? AND is_active = ?", userID, true).
		Order("score DESC").
		Limit(limit).
		Find(&recommendations).Error; err != nil {
		return nil, err
	}

	return recommendations, nil
}
