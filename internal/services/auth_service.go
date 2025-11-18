/*
Package services implements the business logic layer for the streaming platform.

This package contains service structs that orchestrate business operations between
the HTTP handlers and the data models. Services encapsulate core business rules
and ensure data consistency across operations.

Key services:
  - AuthService: User registration, login, profile management, password changes
  - SubscriptionService: Plan management, user subscriptions, device sessions
  - ContentService: Content CRUD, genres, seasons, episodes, access control
  - WatchHistoryService: Progress tracking, recommendations, watch statistics
*/
package services

import (
	"errors"

	"github.com/google/uuid"
	"github.com/streaming-platform/internal/database"
	"github.com/streaming-platform/internal/models"
	"github.com/streaming-platform/pkg/jwt"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// Authentication errors
var (
	ErrUserExists         = errors.New("user with this email already exists")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrUserNotFound       = errors.New("user not found")
)

// AuthService handles user authentication and profile management.
// It provides methods for user registration, login, token refresh,
// profile updates, and password changes.
type AuthService struct {
	jwtManager *jwt.JWTManager
}

// NewAuthService creates a new AuthService instance with the provided JWT manager.
func NewAuthService(jwtManager *jwt.JWTManager) *AuthService {
	return &AuthService{
		jwtManager: jwtManager,
	}
}

// Register creates a new user account with the provided credentials.
// It hashes the password using bcrypt, creates the user in the database,
// and returns a JWT token pair for immediate authentication.
// Returns ErrUserExists if a user with the email already exists.
func (s *AuthService) Register(email, password, firstName, lastName string) (*models.User, *jwt.TokenPair, error) {
	// Check if user already exists
	var existingUser models.User
	if err := database.GetDB().Where("email = ?", email).First(&existingUser).Error; err == nil {
		return nil, nil, ErrUserExists
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil, err
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, nil, err
	}

	// Create user
	user := &models.User{
		Email:     email,
		Password:  string(hashedPassword),
		FirstName: firstName,
		LastName:  lastName,
		IsAdmin:   false,
		IsActive:  true,
	}

	if err := database.GetDB().Create(user).Error; err != nil {
		return nil, nil, err
	}

	// Generate tokens
	tokens, err := s.jwtManager.GenerateTokenPair(user.ID, user.Email, user.IsAdmin)
	if err != nil {
		return nil, nil, err
	}

	return user, tokens, nil
}

// Login authenticates a user with email and password.
// Verifies the password hash and returns a new JWT token pair on success.
// Returns ErrInvalidCredentials if the email doesn't exist or password is wrong.
func (s *AuthService) Login(email, password string) (*models.User, *jwt.TokenPair, error) {
	var user models.User
	if err := database.GetDB().Where("email = ?", email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, ErrInvalidCredentials
		}
		return nil, nil, err
	}

	// Check if user is active
	if !user.IsActive {
		return nil, nil, ErrInvalidCredentials
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, nil, ErrInvalidCredentials
	}

	// Generate tokens
	tokens, err := s.jwtManager.GenerateTokenPair(user.ID, user.Email, user.IsAdmin)
	if err != nil {
		return nil, nil, err
	}

	return &user, tokens, nil
}

// RefreshToken validates a refresh token and issues a new token pair.
// This enables token rotation for enhanced security.
func (s *AuthService) RefreshToken(refreshToken string) (*jwt.TokenPair, error) {
	claims, err := s.jwtManager.ValidateToken(refreshToken)
	if err != nil {
		return nil, err
	}

	// Verify user still exists and is active
	var user models.User
	if err := database.GetDB().First(&user, "id = ?", claims.UserID).Error; err != nil {
		return nil, ErrUserNotFound
	}

	if !user.IsActive {
		return nil, ErrUserNotFound
	}

	// Generate new token pair
	return s.jwtManager.GenerateTokenPair(user.ID, user.Email, user.IsAdmin)
}

// UpdateProfile modifies user profile fields.
// Accepts a map of field names to new values for flexible partial updates.
func (s *AuthService) UpdateProfile(userID uuid.UUID, updates map[string]interface{}) (*models.User, error) {
	var user models.User
	if err := database.GetDB().First(&user, "id = ?", userID).Error; err != nil {
		return nil, ErrUserNotFound
	}

	if err := database.GetDB().Model(&user).Updates(updates).Error; err != nil {
		return nil, err
	}

	// Reload user
	if err := database.GetDB().First(&user, "id = ?", userID).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

// ChangePassword updates the user's password after verifying the current password.
// The new password is hashed before storage for security.
func (s *AuthService) ChangePassword(userID uuid.UUID, currentPassword, newPassword string) error {
	var user models.User
	if err := database.GetDB().First(&user, "id = ?", userID).Error; err != nil {
		return ErrUserNotFound
	}

	// Verify current password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(currentPassword)); err != nil {
		return ErrInvalidCredentials
	}

	// Hash new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	// Update password
	return database.GetDB().Model(&user).Update("password", string(hashedPassword)).Error
}

// GetUserByID retrieves a user by their unique identifier.
// Returns ErrUserNotFound if the user doesn't exist.
func (s *AuthService) GetUserByID(userID uuid.UUID) (*models.User, error) {
	var user models.User
	if err := database.GetDB().First(&user, "id = ?", userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return &user, nil
}
