package services

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/streaming-platform/internal/database"
	"github.com/streaming-platform/internal/models"
)

func TestWatchHistoryService_UpdateProgress(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	service := NewWatchHistoryService()

	// Create user and content
	user := &models.User{
		Email:     "watch@example.com",
		Password:  "hashed",
		FirstName: "Test",
		LastName:  "User",
		IsActive:  true,
	}
	database.GetDB().Create(user)

	content := &models.Content{
		Title:           "Test Movie",
		Description:     "A test movie",
		ContentType:     models.ContentTypeMovie,
		AccessLevel:     models.AccessLevelBasic,
		VideoURL:        "https://example.com/video.mp4",
		DurationMinutes: 120,
		ReleaseDate:     time.Now(),
		IsActive:        true,
	}
	database.GetDB().Create(content)

	t.Run("create new watch history", func(t *testing.T) {
		history, err := service.UpdateProgress(user.ID, content.ID, nil, 600, 7200, "device-1")
		if err != nil {
			t.Errorf("UpdateProgress() error = %v", err)
			return
		}

		if history == nil {
			t.Error("UpdateProgress() returned nil")
			return
		}

		if history.UserID != user.ID {
			t.Errorf("UpdateProgress() user_id = %v, want %v", history.UserID, user.ID)
		}

		if history.ContentID != content.ID {
			t.Errorf("UpdateProgress() content_id = %v, want %v", history.ContentID, content.ID)
		}

		if history.ProgressSeconds != 600 {
			t.Errorf("UpdateProgress() progress_seconds = %v, want 600", history.ProgressSeconds)
		}

		if history.TotalDurationSeconds != 7200 {
			t.Errorf("UpdateProgress() total_duration_seconds = %v, want 7200", history.TotalDurationSeconds)
		}

		if history.DeviceID != "device-1" {
			t.Errorf("UpdateProgress() device_id = %v, want device-1", history.DeviceID)
		}

		// Note: BeforeSave hook sets status to "paused" when progress > 0 but < 95%
		if history.Status != models.WatchStatusPaused {
			t.Errorf("UpdateProgress() status = %v, want %v", history.Status, models.WatchStatusPaused)
		}

		// Check progress percentage (calculated by BeforeSave hook)
		expectedPercentage := (600.0 / 7200.0) * 100
		if history.ProgressPercentage < expectedPercentage-0.01 || history.ProgressPercentage > expectedPercentage+0.01 {
			t.Errorf("ProgressPercentage = %v, want approximately %v", history.ProgressPercentage, expectedPercentage)
		}
	})

	t.Run("update existing watch history", func(t *testing.T) {
		history, err := service.UpdateProgress(user.ID, content.ID, nil, 3600, 7200, "device-2")
		if err != nil {
			t.Errorf("UpdateProgress() error = %v", err)
			return
		}

		if history.ProgressSeconds != 3600 {
			t.Errorf("UpdateProgress() progress_seconds = %v, want 3600", history.ProgressSeconds)
		}

		if history.DeviceID != "device-2" {
			t.Errorf("UpdateProgress() device_id = %v, want device-2", history.DeviceID)
		}
	})

	t.Run("track episode progress", func(t *testing.T) {
		// Create series with season and episode
		series := &models.Content{
			Title:           "Test Series",
			Description:     "A test series",
			ContentType:     models.ContentTypeSeries,
			AccessLevel:     models.AccessLevelBasic,
			VideoURL:        "https://example.com/series.mp4",
			DurationMinutes: 0,
			ReleaseDate:     time.Now(),
			IsActive:        true,
		}
		database.GetDB().Create(series)

		season := &models.Season{
			ContentID:    series.ID,
			SeasonNumber: 1,
			Title:        "Season 1",
		}
		database.GetDB().Create(season)

		episode := &models.Episode{
			SeasonID:        season.ID,
			EpisodeNumber:   1,
			Title:           "Pilot",
			DurationMinutes: 45,
			VideoURL:        "https://example.com/s01e01.mp4",
		}
		database.GetDB().Create(episode)

		history, err := service.UpdateProgress(user.ID, series.ID, &episode.ID, 1200, 2700, "device-1")
		if err != nil {
			t.Errorf("UpdateProgress() with episode error = %v", err)
			return
		}

		if history.EpisodeID == nil || *history.EpisodeID != episode.ID {
			t.Errorf("UpdateProgress() episode_id not set correctly")
		}
	})
}

func TestWatchHistoryService_GetContinueWatching(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	service := NewWatchHistoryService()

	user := &models.User{
		Email:     "continue@example.com",
		Password:  "hashed",
		FirstName: "Test",
		LastName:  "User",
		IsActive:  true,
	}
	database.GetDB().Create(user)

	// Create content and watch histories
	for i := 0; i < 3; i++ {
		content := &models.Content{
			Title:           "Movie " + string(rune('A'+i)),
			Description:     "Description",
			ContentType:     models.ContentTypeMovie,
			AccessLevel:     models.AccessLevelBasic,
			VideoURL:        "https://example.com/video.mp4",
			DurationMinutes: 120,
			ReleaseDate:     time.Now(),
			IsActive:        true,
		}
		database.GetDB().Create(content)

		// BeforeSave hook auto-sets status based on progress percentage
		// 95%+ = completed, < 95% with progress > 0 = paused
		progressSeconds := 1800 // 25% - will be "paused"
		if i == 2 {
			progressSeconds = 6900 // 95.8% - will be "completed"
		}

		history := &models.WatchHistory{
			UserID:               user.ID,
			ContentID:            content.ID,
			ProgressSeconds:      progressSeconds,
			TotalDurationSeconds: 7200,
		}
		database.GetDB().Create(history)
	}

	histories, err := service.GetContinueWatching(user.ID, 10)
	if err != nil {
		t.Errorf("GetContinueWatching() error = %v", err)
		return
	}

	// Should return 2 (excluding completed)
	if len(histories) != 2 {
		t.Errorf("GetContinueWatching() count = %v, want 2", len(histories))
	}

	// All returned should NOT be completed
	for _, h := range histories {
		if h.Status == models.WatchStatusCompleted {
			t.Error("GetContinueWatching() returned completed content")
		}
	}
}

func TestWatchHistoryService_GetRecentlyWatched(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	service := NewWatchHistoryService()

	user := &models.User{
		Email:     "recent@example.com",
		Password:  "hashed",
		FirstName: "Test",
		LastName:  "User",
		IsActive:  true,
	}
	database.GetDB().Create(user)

	// Create 5 watch histories
	for i := 0; i < 5; i++ {
		content := &models.Content{
			Title:           "Movie " + string(rune('A'+i)),
			Description:     "Description",
			ContentType:     models.ContentTypeMovie,
			AccessLevel:     models.AccessLevelBasic,
			VideoURL:        "https://example.com/video.mp4",
			DurationMinutes: 120,
			ReleaseDate:     time.Now(),
			IsActive:        true,
		}
		database.GetDB().Create(content)

		history := &models.WatchHistory{
			UserID:               user.ID,
			ContentID:            content.ID,
			ProgressSeconds:      1800,
			TotalDurationSeconds: 7200,
			Status:               models.WatchStatusStarted,
		}
		database.GetDB().Create(history)
	}

	t.Run("get all recent", func(t *testing.T) {
		histories, err := service.GetRecentlyWatched(user.ID, 10)
		if err != nil {
			t.Errorf("GetRecentlyWatched() error = %v", err)
			return
		}

		if len(histories) != 5 {
			t.Errorf("GetRecentlyWatched() count = %v, want 5", len(histories))
		}
	})

	t.Run("limit results", func(t *testing.T) {
		histories, err := service.GetRecentlyWatched(user.ID, 2)
		if err != nil {
			t.Errorf("GetRecentlyWatched() error = %v", err)
			return
		}

		if len(histories) != 2 {
			t.Errorf("GetRecentlyWatched() count = %v, want 2", len(histories))
		}
	})
}

func TestWatchHistoryService_GetWatchHistory(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	service := NewWatchHistoryService()

	user := &models.User{
		Email:     "history@example.com",
		Password:  "hashed",
		FirstName: "Test",
		LastName:  "User",
		IsActive:  true,
	}
	database.GetDB().Create(user)

	// Create 10 watch histories
	for i := 0; i < 10; i++ {
		content := &models.Content{
			Title:           "Movie " + string(rune('A'+i)),
			Description:     "Description",
			ContentType:     models.ContentTypeMovie,
			AccessLevel:     models.AccessLevelBasic,
			VideoURL:        "https://example.com/video.mp4",
			DurationMinutes: 120,
			ReleaseDate:     time.Now(),
			IsActive:        true,
		}
		database.GetDB().Create(content)

		history := &models.WatchHistory{
			UserID:               user.ID,
			ContentID:            content.ID,
			ProgressSeconds:      1800,
			TotalDurationSeconds: 7200,
			Status:               models.WatchStatusStarted,
		}
		database.GetDB().Create(history)
	}

	t.Run("first page", func(t *testing.T) {
		histories, totalCount, err := service.GetWatchHistory(user.ID, 1, 5)
		if err != nil {
			t.Errorf("GetWatchHistory() error = %v", err)
			return
		}

		if totalCount != 10 {
			t.Errorf("GetWatchHistory() totalCount = %v, want 10", totalCount)
		}

		if len(histories) != 5 {
			t.Errorf("GetWatchHistory() page size = %v, want 5", len(histories))
		}
	})

	t.Run("second page", func(t *testing.T) {
		histories, totalCount, err := service.GetWatchHistory(user.ID, 2, 5)
		if err != nil {
			t.Errorf("GetWatchHistory() error = %v", err)
			return
		}

		if totalCount != 10 {
			t.Errorf("GetWatchHistory() totalCount = %v, want 10", totalCount)
		}

		if len(histories) != 5 {
			t.Errorf("GetWatchHistory() page size = %v, want 5", len(histories))
		}
	})
}

func TestWatchHistoryService_DeleteWatchHistory(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	service := NewWatchHistoryService()

	user := &models.User{
		Email:     "delete@example.com",
		Password:  "hashed",
		FirstName: "Test",
		LastName:  "User",
		IsActive:  true,
	}
	database.GetDB().Create(user)

	content := &models.Content{
		Title:           "Test Movie",
		Description:     "A test movie",
		ContentType:     models.ContentTypeMovie,
		AccessLevel:     models.AccessLevelBasic,
		VideoURL:        "https://example.com/video.mp4",
		DurationMinutes: 120,
		ReleaseDate:     time.Now(),
		IsActive:        true,
	}
	database.GetDB().Create(content)

	history := &models.WatchHistory{
		UserID:               user.ID,
		ContentID:            content.ID,
		ProgressSeconds:      1800,
		TotalDurationSeconds: 7200,
		Status:               models.WatchStatusStarted,
	}
	database.GetDB().Create(history)

	t.Run("successful deletion", func(t *testing.T) {
		err := service.DeleteWatchHistory(user.ID, history.ID)
		if err != nil {
			t.Errorf("DeleteWatchHistory() error = %v", err)
			return
		}

		// Verify deletion
		_, err = service.GetContentProgress(user.ID, content.ID, nil)
		if err != ErrWatchHistoryNotFound {
			t.Errorf("DeleteWatchHistory() did not delete record")
		}
	})

	t.Run("delete non-existent", func(t *testing.T) {
		err := service.DeleteWatchHistory(user.ID, uuid.New())
		if err != ErrWatchHistoryNotFound {
			t.Errorf("DeleteWatchHistory() error = %v, want %v", err, ErrWatchHistoryNotFound)
		}
	})
}

func TestWatchHistoryService_GetContentProgress(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	service := NewWatchHistoryService()

	user := &models.User{
		Email:     "progress@example.com",
		Password:  "hashed",
		FirstName: "Test",
		LastName:  "User",
		IsActive:  true,
	}
	database.GetDB().Create(user)

	content := &models.Content{
		Title:           "Test Movie",
		Description:     "A test movie",
		ContentType:     models.ContentTypeMovie,
		AccessLevel:     models.AccessLevelBasic,
		VideoURL:        "https://example.com/video.mp4",
		DurationMinutes: 120,
		ReleaseDate:     time.Now(),
		IsActive:        true,
	}
	database.GetDB().Create(content)

	service.UpdateProgress(user.ID, content.ID, nil, 3600, 7200, "device-1")

	t.Run("get existing progress", func(t *testing.T) {
		history, err := service.GetContentProgress(user.ID, content.ID, nil)
		if err != nil {
			t.Errorf("GetContentProgress() error = %v", err)
			return
		}

		if history.ProgressSeconds != 3600 {
			t.Errorf("GetContentProgress() progress_seconds = %v, want 3600", history.ProgressSeconds)
		}
	})

	t.Run("get non-existent progress", func(t *testing.T) {
		_, err := service.GetContentProgress(user.ID, uuid.New(), nil)
		if err != ErrWatchHistoryNotFound {
			t.Errorf("GetContentProgress() error = %v, want %v", err, ErrWatchHistoryNotFound)
		}
	})
}

func TestWatchHistoryService_GetCompletedContent(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	service := NewWatchHistoryService()

	user := &models.User{
		Email:     "completed@example.com",
		Password:  "hashed",
		FirstName: "Test",
		LastName:  "User",
		IsActive:  true,
	}
	database.GetDB().Create(user)

	// Create some completed and some in-progress content
	for i := 0; i < 4; i++ {
		content := &models.Content{
			Title:           "Movie " + string(rune('A'+i)),
			Description:     "Description",
			ContentType:     models.ContentTypeMovie,
			AccessLevel:     models.AccessLevelBasic,
			VideoURL:        "https://example.com/video.mp4",
			DurationMinutes: 120,
			ReleaseDate:     time.Now(),
			IsActive:        true,
		}
		database.GetDB().Create(content)

		// BeforeSave hook auto-sets status based on progress percentage
		// 95%+ = completed, < 95% with progress > 0 = paused
		progressSeconds := 3600 // 50% - will be "paused"
		if i%2 == 0 {
			progressSeconds = 7200 // 100% - will be "completed"
		}

		history := &models.WatchHistory{
			UserID:               user.ID,
			ContentID:            content.ID,
			ProgressSeconds:      progressSeconds,
			TotalDurationSeconds: 7200,
		}
		database.GetDB().Create(history)
	}

	histories, err := service.GetCompletedContent(user.ID, 10)
	if err != nil {
		t.Errorf("GetCompletedContent() error = %v", err)
		return
	}

	if len(histories) != 2 {
		t.Errorf("GetCompletedContent() count = %v, want 2", len(histories))
	}

	for _, h := range histories {
		if h.Status != models.WatchStatusCompleted {
			t.Error("GetCompletedContent() returned non-completed content")
		}
	}
}

func TestWatchHistoryService_GenerateRecommendations(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	service := NewWatchHistoryService()

	user := &models.User{
		Email:     "recommend@example.com",
		Password:  "hashed",
		FirstName: "Test",
		LastName:  "User",
		IsActive:  true,
	}
	database.GetDB().Create(user)

	t.Run("recommendations without watch history", func(t *testing.T) {
		// Create featured content
		featuredContent := &models.Content{
			Title:           "Featured Movie",
			Description:     "A featured movie",
			ContentType:     models.ContentTypeMovie,
			AccessLevel:     models.AccessLevelBasic,
			VideoURL:        "https://example.com/video.mp4",
			DurationMinutes: 120,
			ReleaseDate:     time.Now(),
			IsActive:        true,
			IsFeatured:      true,
		}
		database.GetDB().Create(featuredContent)

		recommendations, err := service.GenerateRecommendations(user.ID)
		if err != nil {
			t.Errorf("GenerateRecommendations() error = %v", err)
			return
		}

		// Should return featured content
		if len(recommendations) == 0 {
			t.Error("GenerateRecommendations() returned no recommendations")
			return
		}

		if recommendations[0].Reason != "Featured content" {
			t.Errorf("GenerateRecommendations() reason = %v, want 'Featured content'", recommendations[0].Reason)
		}
	})

	t.Run("recommendations with watch history", func(t *testing.T) {
		// Create genre
		genre := &models.Genre{
			Name:        "Sci-Fi",
			Description: "Science Fiction",
		}
		database.GetDB().Create(genre)

		// Create watched content with genre
		watchedContent := &models.Content{
			Title:           "Watched Sci-Fi",
			Description:     "A sci-fi movie",
			ContentType:     models.ContentTypeMovie,
			AccessLevel:     models.AccessLevelBasic,
			VideoURL:        "https://example.com/video.mp4",
			DurationMinutes: 120,
			ReleaseDate:     time.Now(),
			IsActive:        true,
			Rating:          8.0,
		}
		database.GetDB().Create(watchedContent)
		database.GetDB().Model(watchedContent).Association("Genres").Append(genre)

		// Create watch history
		history := &models.WatchHistory{
			UserID:               user.ID,
			ContentID:            watchedContent.ID,
			ProgressSeconds:      7200,
			TotalDurationSeconds: 7200,
			Status:               models.WatchStatusCompleted,
		}
		database.GetDB().Create(history)

		// Create unwatched content in same genre
		unwatchedContent := &models.Content{
			Title:           "Unwatched Sci-Fi",
			Description:     "Another sci-fi movie",
			ContentType:     models.ContentTypeMovie,
			AccessLevel:     models.AccessLevelBasic,
			VideoURL:        "https://example.com/video2.mp4",
			DurationMinutes: 90,
			ReleaseDate:     time.Now(),
			IsActive:        true,
			Rating:          9.0,
		}
		database.GetDB().Create(unwatchedContent)
		database.GetDB().Model(unwatchedContent).Association("Genres").Append(genre)

		recommendations, err := service.GenerateRecommendations(user.ID)
		if err != nil {
			t.Errorf("GenerateRecommendations() error = %v", err)
			return
		}

		// Should recommend unwatched content based on genre preferences
		found := false
		for _, rec := range recommendations {
			if rec.ContentID == unwatchedContent.ID {
				found = true
				if rec.Reason != "Based on your watch history" {
					t.Errorf("GenerateRecommendations() reason = %v, want 'Based on your watch history'", rec.Reason)
				}
				break
			}
		}

		if !found {
			t.Error("GenerateRecommendations() did not recommend content based on genre preferences")
		}
	})
}

func TestWatchHistoryModel_Methods(t *testing.T) {
	now := time.Now()

	t.Run("ResumePositionFormatted - with hours", func(t *testing.T) {
		history := &models.WatchHistory{
			ProgressSeconds: 3725, // 1 hour, 2 minutes, 5 seconds
		}
		formatted := history.ResumePositionFormatted()
		expected := "01:02:05"
		if formatted != expected {
			t.Errorf("ResumePositionFormatted() = %v, want %v", formatted, expected)
		}
	})

	t.Run("ResumePositionFormatted - without hours", func(t *testing.T) {
		history := &models.WatchHistory{
			ProgressSeconds: 125, // 2 minutes, 5 seconds
		}
		formatted := history.ResumePositionFormatted()
		expected := "02:05"
		if formatted != expected {
			t.Errorf("ResumePositionFormatted() = %v, want %v", formatted, expected)
		}
	})

	t.Run("ResumePositionFormatted - zero", func(t *testing.T) {
		history := &models.WatchHistory{
			ProgressSeconds: 0,
		}
		formatted := history.ResumePositionFormatted()
		expected := "00:00"
		if formatted != expected {
			t.Errorf("ResumePositionFormatted() = %v, want %v", formatted, expected)
		}
	})

	t.Run("IsCompleted based on status", func(t *testing.T) {
		completedHistory := &models.WatchHistory{
			Status: models.WatchStatusCompleted,
		}
		if !completedHistory.IsCompleted() {
			t.Error("IsCompleted() should be true for completed status")
		}

		startedHistory := &models.WatchHistory{
			Status: models.WatchStatusStarted,
		}
		if startedHistory.IsCompleted() {
			t.Error("IsCompleted() should be false for started status")
		}
	})

	t.Run("BeforeUpdate auto-completion", func(t *testing.T) {
		cleanup := setupTestDB(t)
		defer cleanup()

		user := &models.User{
			Email:     "autocomplete@example.com",
			Password:  "hashed",
			FirstName: "Test",
			LastName:  "User",
			IsActive:  true,
		}
		database.GetDB().Create(user)

		content := &models.Content{
			Title:           "Test Movie",
			Description:     "A test movie",
			ContentType:     models.ContentTypeMovie,
			AccessLevel:     models.AccessLevelBasic,
			VideoURL:        "https://example.com/video.mp4",
			DurationMinutes: 120,
			ReleaseDate:     now,
			IsActive:        true,
		}
		database.GetDB().Create(content)

		// Create history with 96% progress (>95% should auto-complete)
		history := &models.WatchHistory{
			UserID:               user.ID,
			ContentID:            content.ID,
			ProgressSeconds:      6912, // 96% of 7200
			TotalDurationSeconds: 7200,
			Status:               models.WatchStatusStarted,
		}
		database.GetDB().Create(history)

		// Update to trigger BeforeUpdate hook
		database.GetDB().Model(history).Update("progress_seconds", 6912)

		// Reload and check status
		database.GetDB().First(history, "id = ?", history.ID)
		if history.Status != models.WatchStatusCompleted {
			t.Errorf("BeforeUpdate() did not auto-complete at 96%%, status = %v", history.Status)
		}

		if history.CompletedAt == nil {
			t.Error("BeforeUpdate() did not set completed_at")
		}
	})
}
