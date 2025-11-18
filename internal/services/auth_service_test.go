package services

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/streaming-platform/internal/database"
	"github.com/streaming-platform/internal/models"
	"github.com/streaming-platform/pkg/jwt"
	"golang.org/x/crypto/bcrypt"
)

func setupTestDB(t *testing.T) func() {
	err := database.Connect(":memory:")
	if err != nil {
		t.Fatalf("Failed to connect to test database: %v", err)
	}

	err = database.Migrate()
	if err != nil {
		t.Fatalf("Failed to migrate test database: %v", err)
	}

	return func() {
		database.Close()
	}
}

func TestAuthService_Register(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	jwtManager := jwt.NewJWTManager("test-secret", 24, 7)
	authService := NewAuthService(jwtManager)

	tests := []struct {
		name      string
		email     string
		password  string
		firstName string
		lastName  string
		wantErr   error
	}{
		{
			name:      "successful registration",
			email:     "test@example.com",
			password:  "Password123",
			firstName: "John",
			lastName:  "Doe",
			wantErr:   nil,
		},
		{
			name:      "duplicate email",
			email:     "test@example.com",
			password:  "Password456",
			firstName: "Jane",
			lastName:  "Doe",
			wantErr:   ErrUserExists,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user, tokens, err := authService.Register(tt.email, tt.password, tt.firstName, tt.lastName)

			if tt.wantErr != nil {
				if err != tt.wantErr {
					t.Errorf("Register() error = %v, wantErr %v", err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Errorf("Register() unexpected error = %v", err)
				return
			}

			if user == nil {
				t.Error("Register() returned nil user")
				return
			}

			if user.Email != tt.email {
				t.Errorf("Register() email = %v, want %v", user.Email, tt.email)
			}

			if user.FirstName != tt.firstName {
				t.Errorf("Register() firstName = %v, want %v", user.FirstName, tt.firstName)
			}

			if tokens == nil {
				t.Error("Register() returned nil tokens")
				return
			}

			if tokens.AccessToken == "" {
				t.Error("Register() returned empty access token")
			}

			if tokens.RefreshToken == "" {
				t.Error("Register() returned empty refresh token")
			}

			// Verify password is hashed
			err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(tt.password))
			if err != nil {
				t.Error("Register() password is not properly hashed")
			}
		})
	}
}

func TestAuthService_Login(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	jwtManager := jwt.NewJWTManager("test-secret", 24, 7)
	authService := NewAuthService(jwtManager)

	// Create a test user
	_, _, err := authService.Register("login@example.com", "Password123", "Test", "User")
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}

	tests := []struct {
		name     string
		email    string
		password string
		wantErr  error
	}{
		{
			name:     "successful login",
			email:    "login@example.com",
			password: "Password123",
			wantErr:  nil,
		},
		{
			name:     "wrong password",
			email:    "login@example.com",
			password: "WrongPassword123",
			wantErr:  ErrInvalidCredentials,
		},
		{
			name:     "non-existent user",
			email:    "nonexistent@example.com",
			password: "Password123",
			wantErr:  ErrInvalidCredentials,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			user, tokens, err := authService.Login(tt.email, tt.password)

			if tt.wantErr != nil {
				if err != tt.wantErr {
					t.Errorf("Login() error = %v, wantErr %v", err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Errorf("Login() unexpected error = %v", err)
				return
			}

			if user == nil {
				t.Error("Login() returned nil user")
				return
			}

			if user.Email != tt.email {
				t.Errorf("Login() email = %v, want %v", user.Email, tt.email)
			}

			if tokens == nil {
				t.Error("Login() returned nil tokens")
				return
			}

			if tokens.AccessToken == "" {
				t.Error("Login() returned empty access token")
			}
		})
	}
}

func TestAuthService_RefreshToken(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	jwtManager := jwt.NewJWTManager("test-secret", 24, 7)
	authService := NewAuthService(jwtManager)

	// Create a test user and get tokens
	_, tokens, err := authService.Register("refresh@example.com", "Password123", "Test", "User")
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}

	tests := []struct {
		name         string
		refreshToken string
		wantErr      bool
	}{
		{
			name:         "valid refresh token",
			refreshToken: tokens.RefreshToken,
			wantErr:      false,
		},
		{
			name:         "invalid refresh token",
			refreshToken: "invalid-token",
			wantErr:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			newTokens, err := authService.RefreshToken(tt.refreshToken)

			if tt.wantErr {
				if err == nil {
					t.Error("RefreshToken() expected error but got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("RefreshToken() unexpected error = %v", err)
				return
			}

			if newTokens == nil {
				t.Error("RefreshToken() returned nil tokens")
				return
			}

			if newTokens.AccessToken == "" {
				t.Error("RefreshToken() returned empty access token")
			}

			if newTokens.RefreshToken == "" {
				t.Error("RefreshToken() returned empty refresh token")
			}
		})
	}
}

func TestAuthService_UpdateProfile(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	jwtManager := jwt.NewJWTManager("test-secret", 24, 7)
	authService := NewAuthService(jwtManager)

	// Create a test user
	user, _, err := authService.Register("update@example.com", "Password123", "Original", "Name")
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}

	tests := []struct {
		name    string
		userID  uuid.UUID
		updates map[string]interface{}
		wantErr error
	}{
		{
			name:   "update first name",
			userID: user.ID,
			updates: map[string]interface{}{
				"first_name": "Updated",
			},
			wantErr: nil,
		},
		{
			name:   "update multiple fields",
			userID: user.ID,
			updates: map[string]interface{}{
				"bio":          "New bio",
				"phone_number": "+1234567890",
			},
			wantErr: nil,
		},
		{
			name:   "non-existent user",
			userID: uuid.New(),
			updates: map[string]interface{}{
				"first_name": "Test",
			},
			wantErr: ErrUserNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			updatedUser, err := authService.UpdateProfile(tt.userID, tt.updates)

			if tt.wantErr != nil {
				if err != tt.wantErr {
					t.Errorf("UpdateProfile() error = %v, wantErr %v", err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Errorf("UpdateProfile() unexpected error = %v", err)
				return
			}

			if updatedUser == nil {
				t.Error("UpdateProfile() returned nil user")
				return
			}

			// Verify updates were applied
			for key, value := range tt.updates {
				switch key {
				case "first_name":
					if updatedUser.FirstName != value {
						t.Errorf("UpdateProfile() first_name = %v, want %v", updatedUser.FirstName, value)
					}
				case "bio":
					if updatedUser.Bio != value {
						t.Errorf("UpdateProfile() bio = %v, want %v", updatedUser.Bio, value)
					}
				case "phone_number":
					if updatedUser.PhoneNumber != value {
						t.Errorf("UpdateProfile() phone_number = %v, want %v", updatedUser.PhoneNumber, value)
					}
				}
			}
		})
	}
}

func TestAuthService_ChangePassword(t *testing.T) {
	cleanup := setupTestDB(t)
	defer cleanup()

	jwtManager := jwt.NewJWTManager("test-secret", 24, 7)
	authService := NewAuthService(jwtManager)

	// Create a test user
	user, _, err := authService.Register("password@example.com", "OldPassword123", "Test", "User")
	if err != nil {
		t.Fatalf("Failed to create test user: %v", err)
	}

	tests := []struct {
		name            string
		userID          uuid.UUID
		currentPassword string
		newPassword     string
		wantErr         error
	}{
		{
			name:            "successful password change",
			userID:          user.ID,
			currentPassword: "OldPassword123",
			newPassword:     "NewPassword456",
			wantErr:         nil,
		},
		{
			name:            "wrong current password",
			userID:          user.ID,
			currentPassword: "WrongPassword",
			newPassword:     "NewPassword789",
			wantErr:         ErrInvalidCredentials,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := authService.ChangePassword(tt.userID, tt.currentPassword, tt.newPassword)

			if tt.wantErr != nil {
				if err != tt.wantErr {
					t.Errorf("ChangePassword() error = %v, wantErr %v", err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Errorf("ChangePassword() unexpected error = %v", err)
				return
			}

			// Verify new password works
			_, _, err = authService.Login("password@example.com", tt.newPassword)
			if err != nil {
				t.Error("ChangePassword() new password doesn't work for login")
			}
		})
	}
}

func TestUserModel(t *testing.T) {
	user := &models.User{
		ID:        uuid.New(),
		Email:     "test@example.com",
		FirstName: "John",
		LastName:  "Doe",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	t.Run("FullName", func(t *testing.T) {
		expected := "John Doe"
		if user.FullName() != expected {
			t.Errorf("FullName() = %v, want %v", user.FullName(), expected)
		}
	})

	t.Run("ToResponse", func(t *testing.T) {
		response := user.ToResponse()
		if response.Email != user.Email {
			t.Errorf("ToResponse().Email = %v, want %v", response.Email, user.Email)
		}
		if response.FirstName != user.FirstName {
			t.Errorf("ToResponse().FirstName = %v, want %v", response.FirstName, user.FirstName)
		}
	})
}
