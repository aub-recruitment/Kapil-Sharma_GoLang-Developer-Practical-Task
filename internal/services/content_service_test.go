package services

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/streaming-platform/internal/models"
)

func TestContentService_CreateGenre(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	service := NewContentService()

	genre := &models.Genre{
		Name:        "Action",
		Description: "Action movies and series",
	}

	err := service.CreateGenre(genre)
	if err != nil {
		t.Errorf("CreateGenre() error = %v", err)
		return
	}

	if genre.ID == uuid.Nil {
		t.Error("CreateGenre() did not set genre ID")
	}

	// Verify genre was saved
	savedGenre, err := service.GetGenreByID(genre.ID)
	if err != nil {
		t.Errorf("GetGenreByID() error = %v", err)
		return
	}

	if savedGenre.Name != genre.Name {
		t.Errorf("CreateGenre() name = %v, want %v", savedGenre.Name, genre.Name)
	}
}

func TestContentService_CreateContent(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	service := NewContentService()

	// Create genres first
	genre1 := &models.Genre{Name: "Action", Description: "Action"}
	genre2 := &models.Genre{Name: "Thriller", Description: "Thriller"}
	service.CreateGenre(genre1)
	service.CreateGenre(genre2)

	content := &models.Content{
		Title:           "Test Movie",
		Description:     "A test movie",
		ContentType:     models.ContentTypeMovie,
		AccessLevel:     models.AccessLevelBasic,
		IsPublic:        false,
		VideoURL:        "https://example.com/video.mp4",
		TrailerURL:      "https://example.com/trailer.mp4",
		DurationMinutes: 120,
		ReleaseDate:     time.Now(),
		Director:        "Test Director",
		Cast:            "Actor 1, Actor 2",
		Language:        "English",
		IsActive:        true,
		IsFeatured:      true,
	}

	genreIDs := []uuid.UUID{genre1.ID, genre2.ID}

	err := service.CreateContent(content, genreIDs)
	if err != nil {
		t.Errorf("CreateContent() error = %v", err)
		return
	}

	if content.ID == uuid.Nil {
		t.Error("CreateContent() did not set content ID")
	}

	// Verify content was saved with genres
	savedContent, err := service.GetContentByID(content.ID)
	if err != nil {
		t.Errorf("GetContentByID() error = %v", err)
		return
	}

	if savedContent.Title != content.Title {
		t.Errorf("CreateContent() title = %v, want %v", savedContent.Title, content.Title)
	}

	if len(savedContent.Genres) != 2 {
		t.Errorf("CreateContent() genres count = %v, want 2", len(savedContent.Genres))
	}
}

func TestContentService_ListContent(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	service := NewContentService()

	// Create test content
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
			IsFeatured:      i%2 == 0,
		}
		service.CreateContent(content, nil)
	}

	t.Run("list all content", func(t *testing.T) {
		filter := ContentFilter{
			Page:     1,
			PageSize: 10,
		}
		contents, totalCount, err := service.ListContent(filter)
		if err != nil {
			t.Errorf("ListContent() error = %v", err)
			return
		}

		if totalCount != 5 {
			t.Errorf("ListContent() totalCount = %v, want 5", totalCount)
		}

		if len(contents) != 5 {
			t.Errorf("ListContent() count = %v, want 5", len(contents))
		}
	})

	t.Run("filter featured content", func(t *testing.T) {
		isFeatured := true
		filter := ContentFilter{
			IsFeatured: &isFeatured,
			Page:       1,
			PageSize:   10,
		}
		contents, _, err := service.ListContent(filter)
		if err != nil {
			t.Errorf("ListContent() error = %v", err)
			return
		}

		if len(contents) != 3 {
			t.Errorf("ListContent() featured count = %v, want 3", len(contents))
		}
	})

	t.Run("pagination", func(t *testing.T) {
		filter := ContentFilter{
			Page:     1,
			PageSize: 2,
		}
		contents, totalCount, err := service.ListContent(filter)
		if err != nil {
			t.Errorf("ListContent() error = %v", err)
			return
		}

		if totalCount != 5 {
			t.Errorf("ListContent() totalCount = %v, want 5", totalCount)
		}

		if len(contents) != 2 {
			t.Errorf("ListContent() page size = %v, want 2", len(contents))
		}
	})

	t.Run("search content", func(t *testing.T) {
		filter := ContentFilter{
			Search:   "Movie A",
			Page:     1,
			PageSize: 10,
		}
		contents, _, err := service.ListContent(filter)
		if err != nil {
			t.Errorf("ListContent() error = %v", err)
			return
		}

		if len(contents) != 1 {
			t.Errorf("ListContent() search count = %v, want 1", len(contents))
		}
	})
}

func TestContentService_CheckContentAccess(t *testing.T) {
	service := NewContentService()

	tests := []struct {
		name            string
		contentAccess   models.AccessLevel
		userAccess      models.AccessLevel
		expectedAllowed bool
	}{
		{
			name:            "premium user accesses premium content",
			contentAccess:   models.AccessLevelPremium,
			userAccess:      models.AccessLevelPremium,
			expectedAllowed: true,
		},
		{
			name:            "premium user accesses basic content",
			contentAccess:   models.AccessLevelBasic,
			userAccess:      models.AccessLevelPremium,
			expectedAllowed: true,
		},
		{
			name:            "premium user accesses free content",
			contentAccess:   models.AccessLevelFree,
			userAccess:      models.AccessLevelPremium,
			expectedAllowed: true,
		},
		{
			name:            "basic user accesses basic content",
			contentAccess:   models.AccessLevelBasic,
			userAccess:      models.AccessLevelBasic,
			expectedAllowed: true,
		},
		{
			name:            "basic user accesses free content",
			contentAccess:   models.AccessLevelFree,
			userAccess:      models.AccessLevelBasic,
			expectedAllowed: true,
		},
		{
			name:            "basic user accesses premium content",
			contentAccess:   models.AccessLevelPremium,
			userAccess:      models.AccessLevelBasic,
			expectedAllowed: false,
		},
		{
			name:            "free user accesses free content",
			contentAccess:   models.AccessLevelFree,
			userAccess:      models.AccessLevelFree,
			expectedAllowed: true,
		},
		{
			name:            "free user accesses basic content",
			contentAccess:   models.AccessLevelBasic,
			userAccess:      models.AccessLevelFree,
			expectedAllowed: false,
		},
		{
			name:            "free user accesses premium content",
			contentAccess:   models.AccessLevelPremium,
			userAccess:      models.AccessLevelFree,
			expectedAllowed: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			content := &models.Content{
				AccessLevel: tt.contentAccess,
			}

			allowed := service.CheckContentAccess(content, tt.userAccess)
			if allowed != tt.expectedAllowed {
				t.Errorf("CheckContentAccess() = %v, want %v", allowed, tt.expectedAllowed)
			}
		})
	}
}

func TestContentModel_CastList(t *testing.T) {
	tests := []struct {
		name     string
		cast     string
		expected []string
	}{
		{
			name:     "single actor",
			cast:     "John Doe",
			expected: []string{"John Doe"},
		},
		{
			name:     "multiple actors",
			cast:     "John Doe, Jane Smith, Bob Johnson",
			expected: []string{"John Doe", "Jane Smith", "Bob Johnson"},
		},
		{
			name:     "actors with extra spaces",
			cast:     " John Doe ,  Jane Smith , Bob Johnson ",
			expected: []string{"John Doe", "Jane Smith", "Bob Johnson"},
		},
		{
			name:     "empty cast",
			cast:     "",
			expected: []string{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			content := &models.Content{Cast: tt.cast}
			result := content.CastList()

			if len(result) != len(tt.expected) {
				t.Errorf("CastList() count = %v, want %v", len(result), len(tt.expected))
				return
			}

			for i, name := range result {
				if name != tt.expected[i] {
					t.Errorf("CastList()[%d] = %v, want %v", i, name, tt.expected[i])
				}
			}
		})
	}
}

func TestContentService_CreateSeason(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	service := NewContentService()

	// Create series content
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
	service.CreateContent(series, nil)

	releaseDate := time.Now()
	season := &models.Season{
		ContentID:    series.ID,
		SeasonNumber: 1,
		Title:        "Season 1",
		Description:  "First season",
		ReleaseDate:  &releaseDate,
	}

	err := service.CreateSeason(season)
	if err != nil {
		t.Errorf("CreateSeason() error = %v", err)
		return
	}

	if season.ID == uuid.Nil {
		t.Error("CreateSeason() did not set season ID")
	}

	// Verify season was saved
	savedSeason, err := service.GetSeasonByID(season.ID)
	if err != nil {
		t.Errorf("GetSeasonByID() error = %v", err)
		return
	}

	if savedSeason.SeasonNumber != season.SeasonNumber {
		t.Errorf("CreateSeason() season_number = %v, want %v", savedSeason.SeasonNumber, season.SeasonNumber)
	}
}

func TestContentService_CreateEpisode(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	service := NewContentService()

	// Create series and season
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
	service.CreateContent(series, nil)

	season := &models.Season{
		ContentID:    series.ID,
		SeasonNumber: 1,
		Title:        "Season 1",
	}
	service.CreateSeason(season)

	releaseDate := time.Now()
	episode := &models.Episode{
		SeasonID:        season.ID,
		EpisodeNumber:   1,
		Title:           "Pilot",
		Description:     "First episode",
		DurationMinutes: 45,
		VideoURL:        "https://example.com/s01e01.mp4",
		ReleaseDate:     &releaseDate,
	}

	err := service.CreateEpisode(episode)
	if err != nil {
		t.Errorf("CreateEpisode() error = %v", err)
		return
	}

	if episode.ID == uuid.Nil {
		t.Error("CreateEpisode() did not set episode ID")
	}

	// Verify episode was saved
	savedEpisode, err := service.GetEpisodeByID(episode.ID)
	if err != nil {
		t.Errorf("GetEpisodeByID() error = %v", err)
		return
	}

	if savedEpisode.Title != episode.Title {
		t.Errorf("CreateEpisode() title = %v, want %v", savedEpisode.Title, episode.Title)
	}
}
