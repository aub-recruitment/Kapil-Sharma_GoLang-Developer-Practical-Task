package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/streaming-platform/internal/middleware"
	"github.com/streaming-platform/internal/models"
	"github.com/streaming-platform/internal/services"
	"github.com/streaming-platform/internal/utils"
	"github.com/streaming-platform/pkg/validator"
)

type SubscriptionHandler struct {
	subscriptionService *services.SubscriptionService
}

func NewSubscriptionHandler(subscriptionService *services.SubscriptionService) *SubscriptionHandler {
	return &SubscriptionHandler{
		subscriptionService: subscriptionService,
	}
}

// GetAllPlans godoc
// @Summary Get all subscription plans
// @Description Get all available subscription plans (unauthenticated access allowed)
// @Tags plans
// @Produce json
// @Success 200 {object} utils.Response
// @Router /plans [get]
func (h *SubscriptionHandler) GetAllPlans(w http.ResponseWriter, r *http.Request) {
	plans, err := h.subscriptionService.GetAllPlans(true)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, "Failed to retrieve plans")
		return
	}

	utils.RespondWithSuccess(w, http.StatusOK, "Plans retrieved successfully", plans)
}

// GetPlanByID godoc
// @Summary Get plan by ID
// @Description Get a specific subscription plan by ID
// @Tags plans
// @Produce json
// @Param id path string true "Plan ID"
// @Success 200 {object} utils.Response
// @Failure 404 {object} utils.Response
// @Router /plans/{id} [get]
func (h *SubscriptionHandler) GetPlanByID(w http.ResponseWriter, r *http.Request) {
	planIDStr := chi.URLParam(r, "id")
	planID, err := uuid.Parse(planIDStr)
	if err != nil {
		utils.RespondWithError(w, http.StatusBadRequest, "Invalid plan ID")
		return
	}

	plan, err := h.subscriptionService.GetPlanByID(planID)
	if err != nil {
		if err == services.ErrPlanNotFound {
			utils.RespondWithError(w, http.StatusNotFound, "Plan not found")
			return
		}
		utils.RespondWithError(w, http.StatusInternalServerError, "Failed to retrieve plan")
		return
	}

	utils.RespondWithSuccess(w, http.StatusOK, "Plan retrieved successfully", plan)
}

// CreatePlan godoc
// @Summary Create a new subscription plan (Admin only)
// @Description Create a new subscription plan
// @Tags plans
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreatePlanRequest true "Plan details"
// @Success 201 {object} utils.Response
// @Failure 400 {object} utils.Response
// @Failure 403 {object} utils.Response
// @Router /admin/plans [post]
func (h *SubscriptionHandler) CreatePlan(w http.ResponseWriter, r *http.Request) {
	var req CreatePlanRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := validator.Get().Struct(req); err != nil {
		utils.RespondWithValidationError(w, validator.FormatValidationErrors(err))
		return
	}

	plan := &models.SubscriptionPlan{
		Name:              req.Name,
		Description:       req.Description,
		Price:             req.Price,
		ValidityDays:      req.ValidityDays,
		AccessLevel:       req.AccessLevel,
		MaxDevicesAllowed: req.MaxDevicesAllowed,
		Resolution:        req.Resolution,
		IsActive:          true,
	}

	if err := h.subscriptionService.CreatePlan(plan); err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, "Failed to create plan")
		return
	}

	utils.RespondWithSuccess(w, http.StatusCreated, "Plan created successfully", plan)
}

// UpdatePlan godoc
// @Summary Update a subscription plan (Admin only)
// @Description Update an existing subscription plan
// @Tags plans
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Plan ID"
// @Param request body UpdatePlanRequest true "Plan updates"
// @Success 200 {object} utils.Response
// @Failure 400 {object} utils.Response
// @Failure 403 {object} utils.Response
// @Failure 404 {object} utils.Response
// @Router /admin/plans/{id} [put]
func (h *SubscriptionHandler) UpdatePlan(w http.ResponseWriter, r *http.Request) {
	planIDStr := chi.URLParam(r, "id")
	planID, err := uuid.Parse(planIDStr)
	if err != nil {
		utils.RespondWithError(w, http.StatusBadRequest, "Invalid plan ID")
		return
	}

	var req UpdatePlanRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := validator.Get().Struct(req); err != nil {
		utils.RespondWithValidationError(w, validator.FormatValidationErrors(err))
		return
	}

	updates := make(map[string]interface{})
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.Description != "" {
		updates["description"] = req.Description
	}
	if req.Price > 0 {
		updates["price"] = req.Price
	}
	if req.ValidityDays > 0 {
		updates["validity_days"] = req.ValidityDays
	}
	if req.AccessLevel != "" {
		updates["access_level"] = req.AccessLevel
	}
	if req.MaxDevicesAllowed > 0 {
		updates["max_devices_allowed"] = req.MaxDevicesAllowed
	}
	if req.Resolution != "" {
		updates["resolution"] = req.Resolution
	}
	if req.IsActive != nil {
		updates["is_active"] = *req.IsActive
	}

	plan, err := h.subscriptionService.UpdatePlan(planID, updates)
	if err != nil {
		if err == services.ErrPlanNotFound {
			utils.RespondWithError(w, http.StatusNotFound, "Plan not found")
			return
		}
		utils.RespondWithError(w, http.StatusInternalServerError, "Failed to update plan")
		return
	}

	utils.RespondWithSuccess(w, http.StatusOK, "Plan updated successfully", plan)
}

// DeletePlan godoc
// @Summary Delete a subscription plan (Admin only)
// @Description Delete a subscription plan
// @Tags plans
// @Produce json
// @Security BearerAuth
// @Param id path string true "Plan ID"
// @Success 200 {object} utils.Response
// @Failure 403 {object} utils.Response
// @Failure 404 {object} utils.Response
// @Router /admin/plans/{id} [delete]
func (h *SubscriptionHandler) DeletePlan(w http.ResponseWriter, r *http.Request) {
	planIDStr := chi.URLParam(r, "id")
	planID, err := uuid.Parse(planIDStr)
	if err != nil {
		utils.RespondWithError(w, http.StatusBadRequest, "Invalid plan ID")
		return
	}

	if err := h.subscriptionService.DeletePlan(planID); err != nil {
		if err == services.ErrPlanNotFound {
			utils.RespondWithError(w, http.StatusNotFound, "Plan not found")
			return
		}
		utils.RespondWithError(w, http.StatusInternalServerError, "Failed to delete plan")
		return
	}

	utils.RespondWithSuccess(w, http.StatusOK, "Plan deleted successfully", nil)
}

// Subscribe godoc
// @Summary Subscribe to a plan
// @Description Subscribe the authenticated user to a subscription plan
// @Tags subscriptions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body SubscribeRequest true "Subscription request"
// @Success 201 {object} utils.Response
// @Failure 400 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Router /subscriptions [post]
func (h *SubscriptionHandler) Subscribe(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		utils.RespondWithError(w, http.StatusUnauthorized, "User not found")
		return
	}

	var req SubscribeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := validator.Get().Struct(req); err != nil {
		utils.RespondWithValidationError(w, validator.FormatValidationErrors(err))
		return
	}

	subscription, err := h.subscriptionService.Subscribe(user.ID, req.PlanID, req.PaymentID, req.AutoRenew)
	if err != nil {
		if err == services.ErrPlanNotFound {
			utils.RespondWithError(w, http.StatusNotFound, "Plan not found")
			return
		}
		if err == services.ErrPlanInactive {
			utils.RespondWithError(w, http.StatusBadRequest, "Plan is not active")
			return
		}
		utils.RespondWithError(w, http.StatusInternalServerError, "Failed to subscribe")
		return
	}

	utils.RespondWithSuccess(w, http.StatusCreated, "Subscribed successfully", subscription)
}

// GetMySubscriptions godoc
// @Summary Get user's subscription history
// @Description Get all subscriptions for the authenticated user
// @Tags subscriptions
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Router /subscriptions [get]
func (h *SubscriptionHandler) GetMySubscriptions(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		utils.RespondWithError(w, http.StatusUnauthorized, "User not found")
		return
	}

	subscriptions, err := h.subscriptionService.GetUserSubscriptions(user.ID)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, "Failed to retrieve subscriptions")
		return
	}

	utils.RespondWithSuccess(w, http.StatusOK, "Subscriptions retrieved successfully", subscriptions)
}

// GetActiveSubscription godoc
// @Summary Get user's active subscription
// @Description Get the currently active subscription for the authenticated user
// @Tags subscriptions
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Failure 404 {object} utils.Response
// @Router /subscriptions/active [get]
func (h *SubscriptionHandler) GetActiveSubscription(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		utils.RespondWithError(w, http.StatusUnauthorized, "User not found")
		return
	}

	subscription, err := h.subscriptionService.GetActiveSubscription(user.ID)
	if err != nil {
		if err == services.ErrNoActiveSubscription {
			utils.RespondWithError(w, http.StatusNotFound, "No active subscription found")
			return
		}
		utils.RespondWithError(w, http.StatusInternalServerError, "Failed to retrieve subscription")
		return
	}

	utils.RespondWithSuccess(w, http.StatusOK, "Active subscription retrieved successfully", subscription)
}

// CancelSubscription godoc
// @Summary Cancel a subscription
// @Description Cancel a subscription for the authenticated user
// @Tags subscriptions
// @Produce json
// @Security BearerAuth
// @Param id path string true "Subscription ID"
// @Success 200 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Failure 404 {object} utils.Response
// @Router /subscriptions/{id}/cancel [post]
func (h *SubscriptionHandler) CancelSubscription(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		utils.RespondWithError(w, http.StatusUnauthorized, "User not found")
		return
	}

	subscriptionIDStr := chi.URLParam(r, "id")
	subscriptionID, err := uuid.Parse(subscriptionIDStr)
	if err != nil {
		utils.RespondWithError(w, http.StatusBadRequest, "Invalid subscription ID")
		return
	}

	if err := h.subscriptionService.CancelSubscription(user.ID, subscriptionID); err != nil {
		if err == services.ErrSubscriptionNotFound {
			utils.RespondWithError(w, http.StatusNotFound, "Subscription not found")
			return
		}
		utils.RespondWithError(w, http.StatusInternalServerError, "Failed to cancel subscription")
		return
	}

	utils.RespondWithSuccess(w, http.StatusOK, "Subscription cancelled successfully", nil)
}

// RegisterSession godoc
// @Summary Register a streaming session
// @Description Register a new device session for the user's subscription
// @Tags sessions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body RegisterSessionRequest true "Session details"
// @Success 201 {object} utils.Response
// @Failure 400 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Failure 409 {object} utils.Response
// @Router /sessions [post]
func (h *SubscriptionHandler) RegisterSession(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		utils.RespondWithError(w, http.StatusUnauthorized, "User not found")
		return
	}

	subscription, err := h.subscriptionService.GetActiveSubscription(user.ID)
	if err != nil {
		if err == services.ErrNoActiveSubscription {
			utils.RespondWithError(w, http.StatusUnauthorized, "No active subscription")
			return
		}
		utils.RespondWithError(w, http.StatusInternalServerError, "Failed to get subscription")
		return
	}

	var req RegisterSessionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if err := validator.Get().Struct(req); err != nil {
		utils.RespondWithValidationError(w, validator.FormatValidationErrors(err))
		return
	}

	// Get IP address
	ipAddress := r.Header.Get("X-Forwarded-For")
	if ipAddress == "" {
		ipAddress = r.RemoteAddr
	}

	session, err := h.subscriptionService.RegisterSession(subscription.ID, req.DeviceID, req.DeviceName, req.DeviceType, ipAddress)
	if err != nil {
		if err == services.ErrMaxDevicesReached {
			utils.RespondWithError(w, http.StatusConflict, "Maximum device limit reached")
			return
		}
		utils.RespondWithError(w, http.StatusInternalServerError, "Failed to register session")
		return
	}

	utils.RespondWithSuccess(w, http.StatusCreated, "Session registered successfully", session)
}

// GetActiveSessions godoc
// @Summary Get active streaming sessions
// @Description Get all active streaming sessions for the user's subscription
// @Tags sessions
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Router /sessions [get]
func (h *SubscriptionHandler) GetActiveSessions(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		utils.RespondWithError(w, http.StatusUnauthorized, "User not found")
		return
	}

	subscription, err := h.subscriptionService.GetActiveSubscription(user.ID)
	if err != nil {
		if err == services.ErrNoActiveSubscription {
			utils.RespondWithSuccess(w, http.StatusOK, "No active subscription", []models.ActiveSession{})
			return
		}
		utils.RespondWithError(w, http.StatusInternalServerError, "Failed to get subscription")
		return
	}

	sessions, err := h.subscriptionService.GetActiveSessions(subscription.ID)
	if err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, "Failed to get sessions")
		return
	}

	utils.RespondWithSuccess(w, http.StatusOK, "Sessions retrieved successfully", sessions)
}

// RemoveSession godoc
// @Summary Remove a streaming session
// @Description Remove a device session from the user's subscription
// @Tags sessions
// @Produce json
// @Security BearerAuth
// @Param deviceId path string true "Device ID"
// @Success 200 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Router /sessions/{deviceId} [delete]
func (h *SubscriptionHandler) RemoveSession(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUserFromContext(r.Context())
	if user == nil {
		utils.RespondWithError(w, http.StatusUnauthorized, "User not found")
		return
	}

	subscription, err := h.subscriptionService.GetActiveSubscription(user.ID)
	if err != nil {
		utils.RespondWithError(w, http.StatusUnauthorized, "No active subscription")
		return
	}

	deviceID := chi.URLParam(r, "deviceId")
	if deviceID == "" {
		utils.RespondWithError(w, http.StatusBadRequest, "Device ID required")
		return
	}

	if err := h.subscriptionService.RemoveSession(subscription.ID, deviceID); err != nil {
		utils.RespondWithError(w, http.StatusInternalServerError, "Failed to remove session")
		return
	}

	utils.RespondWithSuccess(w, http.StatusOK, "Session removed successfully", nil)
}
