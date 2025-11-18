package services

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/streaming-platform/internal/database"
	"github.com/streaming-platform/internal/models"
	"gorm.io/gorm"
)

// Subscription service errors
var (
	ErrPlanNotFound         = errors.New("subscription plan not found")
	ErrPlanInactive         = errors.New("subscription plan is not active")
	ErrSubscriptionNotFound = errors.New("subscription not found")
	ErrNoActiveSubscription = errors.New("no active subscription found")
	ErrMaxDevicesReached    = errors.New("maximum device limit reached")
)

// SubscriptionService manages subscription plans, user subscriptions,
// and active streaming sessions with device management.
type SubscriptionService struct{}

// NewSubscriptionService creates a new SubscriptionService instance.
func NewSubscriptionService() *SubscriptionService {
	return &SubscriptionService{}
}

// CreatePlan adds a new subscription plan to the system.
// The plan defines pricing, validity, access level, and device limits.
func (s *SubscriptionService) CreatePlan(plan *models.SubscriptionPlan) error {
	return database.GetDB().Create(plan).Error
}

func (s *SubscriptionService) UpdatePlan(planID uuid.UUID, updates map[string]interface{}) (*models.SubscriptionPlan, error) {
	var plan models.SubscriptionPlan
	if err := database.GetDB().First(&plan, "id = ?", planID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPlanNotFound
		}
		return nil, err
	}

	if err := database.GetDB().Model(&plan).Updates(updates).Error; err != nil {
		return nil, err
	}

	if err := database.GetDB().First(&plan, "id = ?", planID).Error; err != nil {
		return nil, err
	}

	return &plan, nil
}

func (s *SubscriptionService) DeletePlan(planID uuid.UUID) error {
	result := database.GetDB().Delete(&models.SubscriptionPlan{}, "id = ?", planID)
	if result.RowsAffected == 0 {
		return ErrPlanNotFound
	}
	return result.Error
}

func (s *SubscriptionService) GetPlanByID(planID uuid.UUID) (*models.SubscriptionPlan, error) {
	var plan models.SubscriptionPlan
	if err := database.GetDB().First(&plan, "id = ?", planID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPlanNotFound
		}
		return nil, err
	}
	return &plan, nil
}

func (s *SubscriptionService) GetAllPlans(activeOnly bool) ([]models.SubscriptionPlan, error) {
	var plans []models.SubscriptionPlan
	query := database.GetDB()
	if activeOnly {
		query = query.Where("is_active = ?", true)
	}
	if err := query.Order("price ASC").Find(&plans).Error; err != nil {
		return nil, err
	}
	return plans, nil
}

// Subscribe creates a new subscription for a user to a specific plan.
// It deactivates any existing subscriptions and calculates the end date
// based on the plan's validity period. Returns ErrPlanInactive if the
// plan is not active.
func (s *SubscriptionService) Subscribe(userID, planID uuid.UUID, paymentID string, autoRenew bool) (*models.UserSubscription, error) {
	// Get the plan
	plan, err := s.GetPlanByID(planID)
	if err != nil {
		return nil, err
	}

	if !plan.IsActive {
		return nil, ErrPlanInactive
	}

	// Deactivate any existing active subscriptions
	database.GetDB().Model(&models.UserSubscription{}).
		Where("user_id = ? AND is_active = ?", userID, true).
		Updates(map[string]interface{}{
			"is_active": false,
			"status":    models.StatusExpired,
		})

	// Create new subscription
	now := time.Now()
	subscription := &models.UserSubscription{
		UserID:     userID,
		PlanID:     planID,
		Status:     models.StatusActive,
		StartDate:  now,
		EndDate:    now.AddDate(0, 0, plan.ValidityDays),
		IsActive:   true,
		AutoRenew:  autoRenew,
		PaymentID:  paymentID,
		AmountPaid: plan.Price,
	}

	if err := database.GetDB().Create(subscription).Error; err != nil {
		return nil, err
	}

	// Load the plan relationship
	if err := database.GetDB().Preload("Plan").First(subscription, "id = ?", subscription.ID).Error; err != nil {
		return nil, err
	}

	return subscription, nil
}

func (s *SubscriptionService) CancelSubscription(userID, subscriptionID uuid.UUID) error {
	var subscription models.UserSubscription
	if err := database.GetDB().Where("id = ? AND user_id = ?", subscriptionID, userID).First(&subscription).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrSubscriptionNotFound
		}
		return err
	}

	now := time.Now()
	updates := map[string]interface{}{
		"status":       models.StatusCancelled,
		"auto_renew":   false,
		"cancelled_at": now,
	}

	return database.GetDB().Model(&subscription).Updates(updates).Error
}

func (s *SubscriptionService) GetUserSubscriptions(userID uuid.UUID) ([]models.UserSubscription, error) {
	var subscriptions []models.UserSubscription
	if err := database.GetDB().Preload("Plan").
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&subscriptions).Error; err != nil {
		return nil, err
	}
	return subscriptions, nil
}

func (s *SubscriptionService) GetActiveSubscription(userID uuid.UUID) (*models.UserSubscription, error) {
	var subscription models.UserSubscription
	if err := database.GetDB().Preload("Plan").
		Where("user_id = ? AND is_active = ? AND end_date > ?", userID, true, time.Now()).
		First(&subscription).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNoActiveSubscription
		}
		return nil, err
	}
	return &subscription, nil
}

func (s *SubscriptionService) CheckAndUpdateExpiredSubscriptions() error {
	return database.GetDB().Model(&models.UserSubscription{}).
		Where("is_active = ? AND end_date < ?", true, time.Now()).
		Updates(map[string]interface{}{
			"is_active": false,
			"status":    models.StatusExpired,
		}).Error
}

// RegisterSession tracks a new streaming session for device management.
// It enforces the maximum device limit per subscription plan.
// Returns ErrMaxDevicesReached if the limit is exceeded.
func (s *SubscriptionService) RegisterSession(subscriptionID uuid.UUID, deviceID, deviceName, deviceType, ipAddress string) (*models.ActiveSession, error) {
	// Get subscription and check device limit
	var subscription models.UserSubscription
	if err := database.GetDB().Preload("Plan").Preload("ActiveSessions").First(&subscription, "id = ?", subscriptionID).Error; err != nil {
		return nil, ErrSubscriptionNotFound
	}

	// Check if device is already registered
	for _, session := range subscription.ActiveSessions {
		if session.DeviceID == deviceID {
			// Update existing session
			session.DeviceName = deviceName
			session.DeviceType = deviceType
			session.IPAddress = ipAddress
			session.LastActive = time.Now()
			if err := database.GetDB().Save(&session).Error; err != nil {
				return nil, err
			}
			return &session, nil
		}
	}

	// Check device limit
	if len(subscription.ActiveSessions) >= subscription.Plan.MaxDevicesAllowed {
		return nil, ErrMaxDevicesReached
	}

	// Create new session
	session := &models.ActiveSession{
		SubscriptionID: subscriptionID,
		DeviceID:       deviceID,
		DeviceName:     deviceName,
		DeviceType:     deviceType,
		IPAddress:      ipAddress,
		LastActive:     time.Now(),
	}

	if err := database.GetDB().Create(session).Error; err != nil {
		return nil, err
	}

	return session, nil
}

func (s *SubscriptionService) RemoveSession(subscriptionID uuid.UUID, deviceID string) error {
	return database.GetDB().Where("subscription_id = ? AND device_id = ?", subscriptionID, deviceID).
		Delete(&models.ActiveSession{}).Error
}

func (s *SubscriptionService) GetActiveSessions(subscriptionID uuid.UUID) ([]models.ActiveSession, error) {
	var sessions []models.ActiveSession
	if err := database.GetDB().Where("subscription_id = ?", subscriptionID).
		Order("last_active DESC").
		Find(&sessions).Error; err != nil {
		return nil, err
	}
	return sessions, nil
}

func (s *SubscriptionService) GetSubscriptionsExpiringSoon(daysAhead int) ([]models.UserSubscription, error) {
	deadline := time.Now().AddDate(0, 0, daysAhead)
	var subscriptions []models.UserSubscription
	if err := database.GetDB().Preload("User").Preload("Plan").
		Where("is_active = ? AND end_date <= ? AND end_date > ?", true, deadline, time.Now()).
		Find(&subscriptions).Error; err != nil {
		return nil, err
	}
	return subscriptions, nil
}
