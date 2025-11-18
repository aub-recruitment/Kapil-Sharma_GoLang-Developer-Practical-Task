package services

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/streaming-platform/internal/database"
	"github.com/streaming-platform/internal/models"
)

func TestSubscriptionService_CreatePlan(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	service := NewSubscriptionService()

	plan := &models.SubscriptionPlan{
		Name:              "Basic Plan",
		Description:       "Basic streaming plan",
		Price:             9.99,
		ValidityDays:      30,
		AccessLevel:       models.AccessLevelBasic,
		MaxDevicesAllowed: 2,
		Resolution:        models.Resolution720p,
		IsActive:          true,
	}

	err := service.CreatePlan(plan)
	if err != nil {
		t.Errorf("CreatePlan() error = %v", err)
		return
	}

	if plan.ID == uuid.Nil {
		t.Error("CreatePlan() did not set plan ID")
	}

	// Verify plan was saved
	savedPlan, err := service.GetPlanByID(plan.ID)
	if err != nil {
		t.Errorf("GetPlanByID() error = %v", err)
		return
	}

	if savedPlan.Name != plan.Name {
		t.Errorf("CreatePlan() name = %v, want %v", savedPlan.Name, plan.Name)
	}

	if savedPlan.Price != plan.Price {
		t.Errorf("CreatePlan() price = %v, want %v", savedPlan.Price, plan.Price)
	}
}

func TestSubscriptionService_GetAllPlans(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	service := NewSubscriptionService()

	// Create test plans
	activePlan := &models.SubscriptionPlan{
		Name:              "Active Plan",
		Description:       "Active plan",
		Price:             9.99,
		ValidityDays:      30,
		AccessLevel:       models.AccessLevelBasic,
		MaxDevicesAllowed: 2,
		Resolution:        models.Resolution720p,
		IsActive:          true,
	}
	service.CreatePlan(activePlan)

	inactivePlan := &models.SubscriptionPlan{
		Name:              "Inactive Plan",
		Description:       "Inactive plan",
		Price:             19.99,
		ValidityDays:      30,
		AccessLevel:       models.AccessLevelPremium,
		MaxDevicesAllowed: 4,
		Resolution:        models.Resolution1080p,
		IsActive:          true, // Will be set to false after creation
	}
	service.CreatePlan(inactivePlan)
	// Explicitly set to inactive (GORM ignores false in create)
	database.GetDB().Model(inactivePlan).Update("is_active", false)

	t.Run("get all plans", func(t *testing.T) {
		plans, err := service.GetAllPlans(false)
		if err != nil {
			t.Errorf("GetAllPlans() error = %v", err)
			return
		}
		if len(plans) != 2 {
			t.Errorf("GetAllPlans() count = %v, want 2", len(plans))
		}
	})

	t.Run("get active plans only", func(t *testing.T) {
		plans, err := service.GetAllPlans(true)
		if err != nil {
			t.Errorf("GetAllPlans(true) error = %v", err)
			return
		}
		if len(plans) != 1 {
			t.Errorf("GetAllPlans(true) count = %v, want 1", len(plans))
		}
		if plans[0].Name != "Active Plan" {
			t.Errorf("GetAllPlans(true) returned wrong plan")
		}
	})
}

func TestSubscriptionService_Subscribe(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	service := NewSubscriptionService()

	// Create a user
	user := &models.User{
		Email:     "subscriber@example.com",
		Password:  "hashed",
		FirstName: "Test",
		LastName:  "User",
		IsActive:  true,
	}
	database.GetDB().Create(user)

	// Create a plan
	plan := &models.SubscriptionPlan{
		Name:              "Premium Plan",
		Description:       "Premium streaming",
		Price:             19.99,
		ValidityDays:      30,
		AccessLevel:       models.AccessLevelPremium,
		MaxDevicesAllowed: 4,
		Resolution:        models.Resolution4K,
		IsActive:          true,
	}
	service.CreatePlan(plan)

	t.Run("successful subscription", func(t *testing.T) {
		subscription, err := service.Subscribe(user.ID, plan.ID, "payment-123", true)
		if err != nil {
			t.Errorf("Subscribe() error = %v", err)
			return
		}

		if subscription == nil {
			t.Error("Subscribe() returned nil subscription")
			return
		}

		if subscription.UserID != user.ID {
			t.Errorf("Subscribe() user_id = %v, want %v", subscription.UserID, user.ID)
		}

		if subscription.PlanID != plan.ID {
			t.Errorf("Subscribe() plan_id = %v, want %v", subscription.PlanID, plan.ID)
		}

		if subscription.Status != models.StatusActive {
			t.Errorf("Subscribe() status = %v, want %v", subscription.Status, models.StatusActive)
		}

		if !subscription.IsActive {
			t.Error("Subscribe() is_active should be true")
		}

		if subscription.AmountPaid != plan.Price {
			t.Errorf("Subscribe() amount_paid = %v, want %v", subscription.AmountPaid, plan.Price)
		}

		// Verify end date
		expectedEnd := subscription.StartDate.AddDate(0, 0, plan.ValidityDays)
		if subscription.EndDate.Day() != expectedEnd.Day() {
			t.Errorf("Subscribe() end_date not calculated correctly")
		}
	})

	t.Run("inactive plan", func(t *testing.T) {
		inactivePlan := &models.SubscriptionPlan{
			Name:              "Inactive Plan",
			Description:       "Inactive",
			Price:             9.99,
			ValidityDays:      30,
			AccessLevel:       models.AccessLevelBasic,
			MaxDevicesAllowed: 2,
			Resolution:        models.Resolution720p,
			IsActive:          true,
		}
		service.CreatePlan(inactivePlan)
		// Explicitly set to inactive
		database.GetDB().Model(inactivePlan).Update("is_active", false)

		_, err := service.Subscribe(user.ID, inactivePlan.ID, "payment-456", false)
		if err != ErrPlanInactive {
			t.Errorf("Subscribe() error = %v, want %v", err, ErrPlanInactive)
		}
	})

	t.Run("non-existent plan", func(t *testing.T) {
		_, err := service.Subscribe(user.ID, uuid.New(), "payment-789", false)
		if err != ErrPlanNotFound {
			t.Errorf("Subscribe() error = %v, want %v", err, ErrPlanNotFound)
		}
	})
}

func TestSubscriptionService_CancelSubscription(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	service := NewSubscriptionService()

	// Create user and plan
	user := &models.User{
		Email:     "cancel@example.com",
		Password:  "hashed",
		FirstName: "Test",
		LastName:  "User",
		IsActive:  true,
	}
	database.GetDB().Create(user)

	plan := &models.SubscriptionPlan{
		Name:              "Cancel Test Plan",
		Description:       "Plan for cancellation test",
		Price:             9.99,
		ValidityDays:      30,
		AccessLevel:       models.AccessLevelBasic,
		MaxDevicesAllowed: 2,
		Resolution:        models.Resolution720p,
		IsActive:          true,
	}
	service.CreatePlan(plan)

	subscription, _ := service.Subscribe(user.ID, plan.ID, "payment-cancel", false)

	t.Run("successful cancellation", func(t *testing.T) {
		err := service.CancelSubscription(user.ID, subscription.ID)
		if err != nil {
			t.Errorf("CancelSubscription() error = %v", err)
			return
		}

		// Verify cancellation
		var cancelled models.UserSubscription
		database.GetDB().First(&cancelled, "id = ?", subscription.ID)

		if cancelled.Status != models.StatusCancelled {
			t.Errorf("CancelSubscription() status = %v, want %v", cancelled.Status, models.StatusCancelled)
		}

		if cancelled.AutoRenew {
			t.Error("CancelSubscription() auto_renew should be false")
		}

		if cancelled.CancelledAt == nil {
			t.Error("CancelSubscription() cancelled_at should be set")
		}
	})

	t.Run("non-existent subscription", func(t *testing.T) {
		err := service.CancelSubscription(user.ID, uuid.New())
		if err != ErrSubscriptionNotFound {
			t.Errorf("CancelSubscription() error = %v, want %v", err, ErrSubscriptionNotFound)
		}
	})
}

func TestSubscriptionService_GetActiveSubscription(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	service := NewSubscriptionService()

	user := &models.User{
		Email:     "active@example.com",
		Password:  "hashed",
		FirstName: "Test",
		LastName:  "User",
		IsActive:  true,
	}
	database.GetDB().Create(user)

	plan := &models.SubscriptionPlan{
		Name:              "Active Test Plan",
		Description:       "Plan for active test",
		Price:             14.99,
		ValidityDays:      30,
		AccessLevel:       models.AccessLevelBasic,
		MaxDevicesAllowed: 2,
		Resolution:        models.Resolution720p,
		IsActive:          true,
	}
	service.CreatePlan(plan)

	t.Run("no active subscription", func(t *testing.T) {
		_, err := service.GetActiveSubscription(user.ID)
		if err != ErrNoActiveSubscription {
			t.Errorf("GetActiveSubscription() error = %v, want %v", err, ErrNoActiveSubscription)
		}
	})

	t.Run("has active subscription", func(t *testing.T) {
		service.Subscribe(user.ID, plan.ID, "payment-active", false)

		subscription, err := service.GetActiveSubscription(user.ID)
		if err != nil {
			t.Errorf("GetActiveSubscription() error = %v", err)
			return
		}

		if subscription == nil {
			t.Error("GetActiveSubscription() returned nil")
			return
		}

		if subscription.UserID != user.ID {
			t.Errorf("GetActiveSubscription() user_id = %v, want %v", subscription.UserID, user.ID)
		}
	})
}

func TestUserSubscription_Methods(t *testing.T) {
	now := time.Now()

	t.Run("IsExpired - not expired", func(t *testing.T) {
		subscription := &models.UserSubscription{
			EndDate: now.AddDate(0, 0, 30),
		}
		if subscription.IsExpired() {
			t.Error("IsExpired() should be false")
		}
	})

	t.Run("IsExpired - expired", func(t *testing.T) {
		subscription := &models.UserSubscription{
			EndDate: now.AddDate(0, 0, -1),
		}
		if !subscription.IsExpired() {
			t.Error("IsExpired() should be true")
		}
	})

	t.Run("DaysRemaining", func(t *testing.T) {
		subscription := &models.UserSubscription{
			EndDate: now.AddDate(0, 0, 10),
		}
		days := subscription.DaysRemaining()
		if days < 9 || days > 10 {
			t.Errorf("DaysRemaining() = %v, want ~10", days)
		}
	})

	t.Run("DaysRemaining - expired", func(t *testing.T) {
		subscription := &models.UserSubscription{
			EndDate: now.AddDate(0, 0, -1),
		}
		if subscription.DaysRemaining() != 0 {
			t.Errorf("DaysRemaining() = %v, want 0", subscription.DaysRemaining())
		}
	})
}

func TestSubscriptionService_RegisterSession(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	service := NewSubscriptionService()

	// Setup
	user := &models.User{
		Email:     "session@example.com",
		Password:  "hashed",
		FirstName: "Test",
		LastName:  "User",
		IsActive:  true,
	}
	database.GetDB().Create(user)

	plan := &models.SubscriptionPlan{
		Name:              "Session Test Plan",
		Description:       "Plan for session test",
		Price:             9.99,
		ValidityDays:      30,
		AccessLevel:       models.AccessLevelBasic,
		MaxDevicesAllowed: 2,
		Resolution:        models.Resolution720p,
		IsActive:          true,
	}
	service.CreatePlan(plan)

	subscription, _ := service.Subscribe(user.ID, plan.ID, "payment-session", false)

	t.Run("register first session", func(t *testing.T) {
		session, err := service.RegisterSession(subscription.ID, "device-1", "iPhone", "mobile", "192.168.1.1")
		if err != nil {
			t.Errorf("RegisterSession() error = %v", err)
			return
		}

		if session == nil {
			t.Error("RegisterSession() returned nil")
			return
		}

		if session.DeviceID != "device-1" {
			t.Errorf("RegisterSession() device_id = %v, want device-1", session.DeviceID)
		}
	})

	t.Run("register second session", func(t *testing.T) {
		session, err := service.RegisterSession(subscription.ID, "device-2", "MacBook", "desktop", "192.168.1.2")
		if err != nil {
			t.Errorf("RegisterSession() error = %v", err)
			return
		}

		if session == nil {
			t.Error("RegisterSession() returned nil")
		}
	})

	t.Run("exceed max devices", func(t *testing.T) {
		_, err := service.RegisterSession(subscription.ID, "device-3", "iPad", "tablet", "192.168.1.3")
		if err != ErrMaxDevicesReached {
			t.Errorf("RegisterSession() error = %v, want %v", err, ErrMaxDevicesReached)
		}
	})

	t.Run("update existing session", func(t *testing.T) {
		session, err := service.RegisterSession(subscription.ID, "device-1", "iPhone Pro", "mobile", "192.168.1.100")
		if err != nil {
			t.Errorf("RegisterSession() error = %v", err)
			return
		}

		if session.DeviceName != "iPhone Pro" {
			t.Errorf("RegisterSession() did not update device name")
		}
	})
}
