package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/streaming-platform/internal/middleware"
	"github.com/streaming-platform/internal/services"
	"github.com/streaming-platform/internal/utils"
	"github.com/streaming-platform/pkg/validator"
)

type WatchHistoryHandler struct {
	watchHistoryService *services.WatchHistoryService
}

func NewWatchHistoryHandler(watchHistoryService *services.WatchHistoryService) *WatchHistoryHandler {
	return &WatchHistoryHandler{
		watchHistoryService: watchHistoryService,
	}
}

// UpdateProgress godoc
// @Summary Update watch progress
// @Description Update the playback progress for content
// @Tags watch-history
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body UpdateWatchProgressRequest true "Progress update"
// @Success 200 {object} utils.Response
// @Failure 400 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Router /watch-history/progress [post]
func (h *WatchHistoryHandler) UpdateProgress(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		utils.RespondWithError(w, http.StatusUnauthorized, "Authentication required")
		return
	}

	var req UpdateWatchProgressRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := validator.Get().Struct(req); err != nil {
		utils.RespondWithValidationError(w, validator.FormatValidationErrors(err))
		return
	}

	history, err := h.watchHistoryService.UpdateProgress(
		user.ID,
		req.ContentID,
		req.EpisodeID,
		req.ProgressSeconds,
		req.TotalDurationSeconds,
		req.DeviceID,
	)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, "Failed to update progress")
		return
	}

	utils.RespondWithSuccess(w, http.StatusOK, "Progress updated successfully", history)
}

// GetWatchHistory godoc
// @Summary Get watch history
// @Description Get the user's complete watch history
// @Tags watch-history
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number"
// @Param page_size query int false "Page size"
// @Success 200 {object} utils.PaginatedResponse
// @Failure 401 {object} utils.Response
// @Router /watch-history [get]
func (h *WatchHistoryHandler) GetWatchHistory(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		utils.RespondWithError(w, http.StatusUnauthorized, "Authentication required")
		return
	}

	page := 1
	pageSize := 20

	if p := r.URL.Query().Get("page"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil {
			page = parsed
		}
	}
	if ps := r.URL.Query().Get("page_size"); ps != "" {
		if parsed, err := strconv.Atoi(ps); err == nil {
			pageSize = parsed
		}
	}

	histories, totalCount, err := h.watchHistoryService.GetWatchHistory(user.ID, page, pageSize)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, "Failed to retrieve watch history")
		return
	}

	utils.RespondWithPagination(w, histories, page, pageSize, totalCount)
}

// GetContinueWatching godoc
// @Summary Get continue watching list
// @Description Get content that the user has started but not completed
// @Tags watch-history
// @Produce json
// @Security BearerAuth
// @Param limit query int false "Maximum number of items"
// @Success 200 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Router /watch-history/continue [get]
func (h *WatchHistoryHandler) GetContinueWatching(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		utils.RespondWithError(w, http.StatusUnauthorized, "Authentication required")
		return
	}

	limit := 10
	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil {
			limit = parsed
		}
	}

	histories, err := h.watchHistoryService.GetContinueWatching(user.ID, limit)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, "Failed to retrieve continue watching list")
		return
	}

	utils.RespondWithSuccess(w, http.StatusOK, "Continue watching list retrieved successfully", histories)
}

// GetRecentlyWatched godoc
// @Summary Get recently watched content
// @Description Get the user's recently watched content
// @Tags watch-history
// @Produce json
// @Security BearerAuth
// @Param limit query int false "Maximum number of items"
// @Success 200 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Router /watch-history/recent [get]
func (h *WatchHistoryHandler) GetRecentlyWatched(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		utils.RespondWithError(w, http.StatusUnauthorized, "Authentication required")
		return
	}

	limit := 10
	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil {
			limit = parsed
		}
	}

	histories, err := h.watchHistoryService.GetRecentlyWatched(user.ID, limit)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, "Failed to retrieve recently watched")
		return
	}

	utils.RespondWithSuccess(w, http.StatusOK, "Recently watched retrieved successfully", histories)
}

// GetCompletedContent godoc
// @Summary Get completed content
// @Description Get content that the user has fully watched
// @Tags watch-history
// @Produce json
// @Security BearerAuth
// @Param limit query int false "Maximum number of items"
// @Success 200 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Router /watch-history/completed [get]
func (h *WatchHistoryHandler) GetCompletedContent(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		utils.RespondWithError(w, http.StatusUnauthorized, "Authentication required")
		return
	}

	limit := 20
	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil {
			limit = parsed
		}
	}

	histories, err := h.watchHistoryService.GetCompletedContent(user.ID, limit)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, "Failed to retrieve completed content")
		return
	}

	utils.RespondWithSuccess(w, http.StatusOK, "Completed content retrieved successfully", histories)
}

// DeleteWatchHistory godoc
// @Summary Delete watch history entry
// @Description Remove a specific watch history entry
// @Tags watch-history
// @Produce json
// @Security BearerAuth
// @Param id path string true "Watch history ID"
// @Success 200 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Failure 404 {object} utils.Response
// @Router /watch-history/{id} [delete]
func (h *WatchHistoryHandler) DeleteWatchHistory(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		utils.RespondWithError(w, http.StatusUnauthorized, "Authentication required")
		return
	}

	historyIDStr := chi.URLParam(r, "id")
	historyID, err := uuid.Parse(historyIDStr)
	if err != nil {
		utils.RespondWithError(w, http.StatusBadRequest, "Invalid history ID")
		return
	}

	if err := h.watchHistoryService.DeleteWatchHistory(user.ID, historyID); err != nil {
		if err == services.ErrWatchHistoryNotFound {
			utils.RespondWithError(w, http.StatusNotFound, "Watch history entry not found")
			return
		}
		utils.RespondWithError(w, http.StatusInternalServerError, "Failed to delete watch history")
		return
	}

	utils.RespondWithSuccess(w, http.StatusOK, "Watch history entry deleted successfully", nil)
}

// GetRecommendations godoc
// @Summary Get content recommendations
// @Description Get personalized content recommendations based on watch history
// @Tags watch-history
// @Produce json
// @Security BearerAuth
// @Param limit query int false "Maximum number of recommendations"
// @Success 200 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Router /watch-history/recommendations [get]
func (h *WatchHistoryHandler) GetRecommendations(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		utils.RespondWithError(w, http.StatusUnauthorized, "Authentication required")
		return
	}

	limit := 10
	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil {
			limit = parsed
		}
	}

	// Generate new recommendations
	h.watchHistoryService.GenerateRecommendations(user.ID)

	recommendations, err := h.watchHistoryService.GetRecommendations(user.ID, limit)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, "Failed to retrieve recommendations")
		return
	}

	utils.RespondWithSuccess(w, http.StatusOK, "Recommendations retrieved successfully", recommendations)
}

// GetContentProgress godoc
// @Summary Get progress for specific content
// @Description Get the watch progress for a specific content item
// @Tags watch-history
// @Produce json
// @Security BearerAuth
// @Param contentId path string true "Content ID"
// @Param episodeId query string false "Episode ID (for series)"
// @Success 200 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Failure 404 {object} utils.Response
// @Router /watch-history/content/{contentId} [get]
func (h *WatchHistoryHandler) GetContentProgress(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		utils.RespondWithError(w, http.StatusUnauthorized, "Authentication required")
		return
	}

	contentIDStr := chi.URLParam(r, "contentId")
	contentID, err := uuid.Parse(contentIDStr)
	if err != nil {
		utils.RespondWithError(w, http.StatusBadRequest, "Invalid content ID")
		return
	}

	var episodeID *uuid.UUID
	if episodeIDStr := r.URL.Query().Get("episodeId"); episodeIDStr != "" {
		if parsed, err := uuid.Parse(episodeIDStr); err == nil {
			episodeID = &parsed
		}
	}

	history, err := h.watchHistoryService.GetContentProgress(user.ID, contentID, episodeID)
	if err != nil {
		if err == services.ErrWatchHistoryNotFound {
			utils.RespondWithSuccess(w, http.StatusOK, "No progress found", nil)
			return
		}
		utils.RespondWithError(w, http.StatusInternalServerError, "Failed to retrieve progress")
		return
	}

	utils.RespondWithSuccess(w, http.StatusOK, "Progress retrieved successfully", history)
}
