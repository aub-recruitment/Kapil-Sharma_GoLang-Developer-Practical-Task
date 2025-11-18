package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/streaming-platform/internal/middleware"
	"github.com/streaming-platform/internal/models"
	"github.com/streaming-platform/internal/services"
	"github.com/streaming-platform/internal/utils"
	"github.com/streaming-platform/pkg/validator"
)

type ContentHandler struct {
	contentService      *services.ContentService
	subscriptionService *services.SubscriptionService
}

func NewContentHandler(contentService *services.ContentService, subscriptionService *services.SubscriptionService) *ContentHandler {
	return &ContentHandler{
		contentService:      contentService,
		subscriptionService: subscriptionService,
	}
}

// CreateGenre godoc
// @Summary Create a new genre (Admin only)
// @Description Create a new content genre
// @Tags genres
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateGenreRequest true "Genre details"
// @Success 201 {object} utils.Response
// @Failure 400 {object} utils.Response
// @Failure 403 {object} utils.Response
// @Router /admin/genres [post]
func (h *ContentHandler) CreateGenre(w http.ResponseWriter, r *http.Request) {
	var req CreateGenreRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := validator.Get().Struct(req); err != nil {
		utils.RespondWithValidationError(w, validator.FormatValidationErrors(err))
		return
	}

	genre := &models.Genre{
		Name:        req.Name,
		Description: req.Description,
	}

	if err := h.contentService.CreateGenre(genre); err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, "Failed to create genre")
		return
	}

	utils.RespondWithSuccess(w, http.StatusCreated, "Genre created successfully", genre)
}

// GetAllGenres godoc
// @Summary Get all genres
// @Description Get all content genres
// @Tags genres
// @Produce json
// @Success 200 {object} utils.Response
// @Router /genres [get]
func (h *ContentHandler) GetAllGenres(w http.ResponseWriter, r *http.Request) {
	genres, err := h.contentService.GetAllGenres()
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, "Failed to retrieve genres")
		return
	}

	utils.RespondWithSuccess(w, http.StatusOK, "Genres retrieved successfully", genres)
}

// CreateContent godoc
// @Summary Create new content (Admin only)
// @Description Create new video content
// @Tags content
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateContentRequest true "Content details"
// @Success 201 {object} utils.Response
// @Failure 400 {object} utils.Response
// @Failure 403 {object} utils.Response
// @Router /admin/content [post]
func (h *ContentHandler) CreateContent(w http.ResponseWriter, r *http.Request) {
	var req CreateContentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := validator.Get().Struct(req); err != nil {
		utils.RespondWithValidationError(w, validator.FormatValidationErrors(err))
		return
	}

	content := &models.Content{
		Title:              req.Title,
		Description:        req.Description,
		ContentType:        req.ContentType,
		AccessLevel:        req.AccessLevel,
		IsPublic:           req.IsPublic,
		Thumbnail:          req.Thumbnail,
		VideoURL:           req.VideoURL,
		TrailerURL:         req.TrailerURL,
		DurationMinutes:    req.DurationMinutes,
		ReleaseDate:        req.ReleaseDate,
		Director:           req.Director,
		Cast:               req.Cast,
		Language:           req.Language,
		SubtitlesAvailable: req.SubtitlesAvailable,
		IsFeatured:         req.IsFeatured,
		IsActive:           true,
	}

	if err := h.contentService.CreateContent(content, req.GenreIDs); err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, "Failed to create content")
		return
	}

	utils.RespondWithSuccess(w, http.StatusCreated, "Content created successfully", content)
}

// UpdateContent godoc
// @Summary Update content (Admin only)
// @Description Update existing content
// @Tags content
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Content ID"
// @Param request body UpdateContentRequest true "Content updates"
// @Success 200 {object} utils.Response
// @Failure 400 {object} utils.Response
// @Failure 403 {object} utils.Response
// @Failure 404 {object} utils.Response
// @Router /admin/content/{id} [put]
func (h *ContentHandler) UpdateContent(w http.ResponseWriter, r *http.Request) {
	contentIDStr := chi.URLParam(r, "id")
	contentID, err := uuid.Parse(contentIDStr)
	if err != nil {
		utils.RespondWithError(w, http.StatusBadRequest, "Invalid content ID")
		return
	}

	var req UpdateContentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := validator.Get().Struct(req); err != nil {
		utils.RespondWithValidationError(w, validator.FormatValidationErrors(err))
		return
	}

	updates := make(map[string]interface{})
	if req.Title != "" {
		updates["title"] = req.Title
	}
	if req.Description != "" {
		updates["description"] = req.Description
	}
	if req.ContentType != "" {
		updates["content_type"] = req.ContentType
	}
	if req.AccessLevel != "" {
		updates["access_level"] = req.AccessLevel
	}
	if req.IsPublic != nil {
		updates["is_public"] = *req.IsPublic
	}
	if req.Thumbnail != "" {
		updates["thumbnail"] = req.Thumbnail
	}
	if req.VideoURL != "" {
		updates["video_url"] = req.VideoURL
	}
	if req.TrailerURL != "" {
		updates["trailer_url"] = req.TrailerURL
	}
	if req.DurationMinutes > 0 {
		updates["duration_minutes"] = req.DurationMinutes
	}
	if req.ReleaseDate != nil {
		updates["release_date"] = *req.ReleaseDate
	}
	if req.Director != "" {
		updates["director"] = req.Director
	}
	if req.Cast != "" {
		updates["cast"] = req.Cast
	}
	if req.Language != "" {
		updates["language"] = req.Language
	}
	if req.SubtitlesAvailable != nil {
		updates["subtitles_available"] = *req.SubtitlesAvailable
	}
	if req.IsFeatured != nil {
		updates["is_featured"] = *req.IsFeatured
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}

	content, err := h.contentService.UpdateContent(contentID, updates, req.GenreIDs)
	if err != nil {
		if err == services.ErrContentNotFound {
			utils.RespondWithError(w, http.StatusNotFound, "Content not found")
			return
		}
		utils.RespondWithError(w, http.StatusInternalServerError, "Failed to update content")
		return
	}

	utils.RespondWithSuccess(w, http.StatusOK, "Content updated successfully", content)
}

// DeleteContent godoc
// @Summary Delete content (Admin only)
// @Description Delete video content
// @Tags content
// @Produce json
// @Security BearerAuth
// @Param id path string true "Content ID"
// @Success 200 {object} utils.Response
// @Failure 403 {object} utils.Response
// @Failure 404 {object} utils.Response
// @Router /admin/content/{id} [delete]
func (h *ContentHandler) DeleteContent(w http.ResponseWriter, r *http.Request) {
	contentIDStr := chi.URLParam(r, "id")
	contentID, err := uuid.Parse(contentIDStr)
	if err != nil {
		utils.RespondWithError(w, http.StatusBadRequest, "Invalid content ID")
		return
	}

	if err := h.contentService.DeleteContent(contentID); err != nil {
		if err == services.ErrContentNotFound {
			utils.RespondWithError(w, http.StatusNotFound, "Content not found")
			return
		}
		utils.RespondWithError(w, http.StatusInternalServerError, "Failed to delete content")
		return
	}

	utils.RespondWithSuccess(w, http.StatusOK, "Content deleted successfully", nil)
}

// ListContent godoc
// @Summary List all content
// @Description List content with optional filtering (unauthenticated users see public content only)
// @Tags content
// @Produce json
// @Param type query string false "Content type (movie, series, documentary, short)"
// @Param genre query string false "Genre ID"
// @Param access_level query string false "Access level (free, basic, premium)"
// @Param featured query bool false "Featured content only"
// @Param search query string false "Search term"
// @Param page query int false "Page number"
// @Param page_size query int false "Page size"
// @Success 200 {object} utils.PaginatedResponse
// @Router /content [get]
func (h *ContentHandler) ListContent(w http.ResponseWriter, r *http.Request) {
	filter := services.ContentFilter{
		Page:     1,
		PageSize: 20,
	}

	// Parse query parameters
	if contentType := r.URL.Query().Get("type"); contentType != "" {
		filter.ContentType = models.ContentType(contentType)
	}
	if genreIDStr := r.URL.Query().Get("genre"); genreIDStr != "" {
		if genreID, err := uuid.Parse(genreIDStr); err == nil {
			filter.GenreID = genreID
		}
	}
	if accessLevel := r.URL.Query().Get("access_level"); accessLevel != "" {
		filter.AccessLevel = models.AccessLevel(accessLevel)
	}
	if featured := r.URL.Query().Get("featured"); featured == "true" {
		val := true
		filter.IsFeatured = &val
	}
	if search := r.URL.Query().Get("search"); search != "" {
		filter.Search = search
	}
	if page := r.URL.Query().Get("page"); page != "" {
		if p, err := strconv.Atoi(page); err == nil {
			filter.Page = p
		}
	}
	if pageSize := r.URL.Query().Get("page_size"); pageSize != "" {
		if ps, err := strconv.Atoi(pageSize); err == nil {
			filter.PageSize = ps
		}
	}

	contents, totalCount, err := h.contentService.ListContent(filter)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, "Failed to retrieve content")
		return
	}

	utils.RespondWithPagination(w, contents, filter.Page, filter.PageSize, totalCount)
}

// GetContentByID godoc
// @Summary Get content by ID
// @Description Get detailed information about a specific content
// @Tags content
// @Produce json
// @Param id path string true "Content ID"
// @Success 200 {object} utils.Response
// @Failure 404 {object} utils.Response
// @Router /content/{id} [get]
func (h *ContentHandler) GetContentByID(w http.ResponseWriter, r *http.Request) {
	contentIDStr := chi.URLParam(r, "id")
	contentID, err := uuid.Parse(contentIDStr)
	if err != nil {
		utils.RespondWithError(w, http.StatusBadRequest, "Invalid content ID")
		return
	}

	content, err := h.contentService.GetContentByID(contentID)
	if err != nil {
		if err == services.ErrContentNotFound {
			utils.RespondWithError(w, http.StatusNotFound, "Content not found")
			return
		}
		utils.RespondWithError(w, http.StatusInternalServerError, "Failed to retrieve content")
		return
	}

	utils.RespondWithSuccess(w, http.StatusOK, "Content retrieved successfully", content)
}

// StreamContent godoc
// @Summary Stream content
// @Description Get streaming URL for content (checks subscription access)
// @Tags content
// @Produce json
// @Security BearerAuth
// @Param id path string true "Content ID"
// @Success 200 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Failure 403 {object} utils.Response
// @Failure 404 {object} utils.Response
// @Router /content/{id}/stream [get]
func (h *ContentHandler) StreamContent(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		utils.RespondWithError(w, http.StatusUnauthorized, "Authentication required")
		return
	}

	contentIDStr := chi.URLParam(r, "id")
	contentID, err := uuid.Parse(contentIDStr)
	if err != nil {
		utils.RespondWithError(w, http.StatusBadRequest, "Invalid content ID")
		return
	}

	content, err := h.contentService.GetContentByID(contentID)
	if err != nil {
		if err == services.ErrContentNotFound {
			utils.RespondWithError(w, http.StatusNotFound, "Content not found")
			return
		}
		utils.RespondWithError(w, http.StatusInternalServerError, "Failed to retrieve content")
		return
	}

	// Check access level
	userAccessLevel := models.AccessLevelFree
	subscription, err := h.subscriptionService.GetActiveSubscription(user.ID)
	if err == nil {
		userAccessLevel = subscription.Plan.AccessLevel
	}

	if !h.contentService.CheckContentAccess(content, userAccessLevel) {
		utils.RespondWithError(w, http.StatusForbidden, "Your subscription does not allow access to this content")
		return
	}

	// Increment views
	h.contentService.IncrementViews(contentID)

	// Return streaming info
	streamInfo := map[string]interface{}{
		"video_url":  content.VideoURL,
		"title":      content.Title,
		"resolution": "720p", // Default resolution
	}

	if subscription != nil {
		streamInfo["resolution"] = subscription.Plan.Resolution
	}

	utils.RespondWithSuccess(w, http.StatusOK, "Stream URL retrieved successfully", streamInfo)
}

// GetPublicContent godoc
// @Summary Get public content
// @Description Get content available without authentication (trailers, previews)
// @Tags content
// @Produce json
// @Success 200 {object} utils.Response
// @Router /content/public [get]
func (h *ContentHandler) GetPublicContent(w http.ResponseWriter, r *http.Request) {
	contents, err := h.contentService.GetPublicContent()
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, "Failed to retrieve public content")
		return
	}

	utils.RespondWithSuccess(w, http.StatusOK, "Public content retrieved successfully", contents)
}

// GetFeaturedContent godoc
// @Summary Get featured content
// @Description Get featured content for homepage
// @Tags content
// @Produce json
// @Success 200 {object} utils.Response
// @Router /content/featured [get]
func (h *ContentHandler) GetFeaturedContent(w http.ResponseWriter, r *http.Request) {
	contents, err := h.contentService.GetFeaturedContent(10)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, "Failed to retrieve featured content")
		return
	}

	utils.RespondWithSuccess(w, http.StatusOK, "Featured content retrieved successfully", contents)
}

// CreateSeason godoc
// @Summary Create a season for a series (Admin only)
// @Description Create a new season for series content
// @Tags seasons
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Content ID"
// @Param request body CreateSeasonRequest true "Season details"
// @Success 201 {object} utils.Response
// @Failure 400 {object} utils.Response
// @Failure 403 {object} utils.Response
// @Router /admin/content/{id}/seasons [post]
func (h *ContentHandler) CreateSeason(w http.ResponseWriter, r *http.Request) {
	contentIDStr := chi.URLParam(r, "id")
	contentID, err := uuid.Parse(contentIDStr)
	if err != nil {
		utils.RespondWithError(w, http.StatusBadRequest, "Invalid content ID")
		return
	}

	var req CreateSeasonRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := validator.Get().Struct(req); err != nil {
		utils.RespondWithValidationError(w, validator.FormatValidationErrors(err))
		return
	}

	season := &models.Season{
		ContentID:    contentID,
		SeasonNumber: req.SeasonNumber,
		Title:        req.Title,
		Description:  req.Description,
		ReleaseDate:  req.ReleaseDate,
	}

	if err := h.contentService.CreateSeason(season); err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, "Failed to create season")
		return
	}

	utils.RespondWithSuccess(w, http.StatusCreated, "Season created successfully", season)
}

// CreateEpisode godoc
// @Summary Create an episode for a season (Admin only)
// @Description Create a new episode for a series season
// @Tags episodes
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param seasonId path string true "Season ID"
// @Param request body CreateEpisodeRequest true "Episode details"
// @Success 201 {object} utils.Response
// @Failure 400 {object} utils.Response
// @Failure 403 {object} utils.Response
// @Router /admin/seasons/{seasonId}/episodes [post]
func (h *ContentHandler) CreateEpisode(w http.ResponseWriter, r *http.Request) {
	seasonIDStr := chi.URLParam(r, "seasonId")
	seasonID, err := uuid.Parse(seasonIDStr)
	if err != nil {
		utils.RespondWithError(w, http.StatusBadRequest, "Invalid season ID")
		return
	}

	var req CreateEpisodeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := validator.Get().Struct(req); err != nil {
		utils.RespondWithValidationError(w, validator.FormatValidationErrors(err))
		return
	}

	episode := &models.Episode{
		SeasonID:        seasonID,
		EpisodeNumber:   req.EpisodeNumber,
		Title:           req.Title,
		Description:     req.Description,
		DurationMinutes: req.DurationMinutes,
		VideoURL:        req.VideoURL,
		Thumbnail:       req.Thumbnail,
		ReleaseDate:     req.ReleaseDate,
	}

	if err := h.contentService.CreateEpisode(episode); err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, "Failed to create episode")
		return
	}

	utils.RespondWithSuccess(w, http.StatusCreated, "Episode created successfully", episode)
}
