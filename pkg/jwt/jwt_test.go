package jwt

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestJWTManager_GenerateTokenPair(t *testing.T) {
	manager := NewJWTManager("test-secret-key", 24, 7)
	userID := uuid.New()
	email := "test@example.com"
	isAdmin := false

	tokenPair, err := manager.GenerateTokenPair(userID, email, isAdmin)
	if err != nil {
		t.Errorf("GenerateTokenPair() error = %v", err)
		return
	}

	if tokenPair == nil {
		t.Error("GenerateTokenPair() returned nil")
		return
	}

	if tokenPair.AccessToken == "" {
		t.Error("GenerateTokenPair() access token is empty")
	}

	if tokenPair.RefreshToken == "" {
		t.Error("GenerateTokenPair() refresh token is empty")
	}

	if tokenPair.ExpiresAt == 0 {
		t.Error("GenerateTokenPair() expires_at is zero")
	}

	// Verify expiration is in the future
	if tokenPair.ExpiresAt < time.Now().Unix() {
		t.Error("GenerateTokenPair() expires_at is in the past")
	}
}

func TestJWTManager_ValidateToken(t *testing.T) {
	manager := NewJWTManager("test-secret-key", 24, 7)
	userID := uuid.New()
	email := "test@example.com"
	isAdmin := true

	tokenPair, _ := manager.GenerateTokenPair(userID, email, isAdmin)

	t.Run("valid access token", func(t *testing.T) {
		claims, err := manager.ValidateToken(tokenPair.AccessToken)
		if err != nil {
			t.Errorf("ValidateToken() error = %v", err)
			return
		}

		if claims == nil {
			t.Error("ValidateToken() returned nil claims")
			return
		}

		if claims.UserID != userID {
			t.Errorf("ValidateToken() user_id = %v, want %v", claims.UserID, userID)
		}

		if claims.Email != email {
			t.Errorf("ValidateToken() email = %v, want %v", claims.Email, email)
		}

		if claims.IsAdmin != isAdmin {
			t.Errorf("ValidateToken() is_admin = %v, want %v", claims.IsAdmin, isAdmin)
		}
	})

	t.Run("valid refresh token", func(t *testing.T) {
		claims, err := manager.ValidateToken(tokenPair.RefreshToken)
		if err != nil {
			t.Errorf("ValidateToken() error = %v", err)
			return
		}

		if claims.UserID != userID {
			t.Errorf("ValidateToken() user_id = %v, want %v", claims.UserID, userID)
		}
	})

	t.Run("invalid token", func(t *testing.T) {
		_, err := manager.ValidateToken("invalid-token")
		if err != ErrInvalidToken {
			t.Errorf("ValidateToken() error = %v, want %v", err, ErrInvalidToken)
		}
	})

	t.Run("tampered token", func(t *testing.T) {
		tamperedToken := tokenPair.AccessToken + "tampered"
		_, err := manager.ValidateToken(tamperedToken)
		if err != ErrInvalidToken {
			t.Errorf("ValidateToken() error = %v, want %v", err, ErrInvalidToken)
		}
	})

	t.Run("wrong secret", func(t *testing.T) {
		wrongManager := NewJWTManager("wrong-secret", 24, 7)
		_, err := wrongManager.ValidateToken(tokenPair.AccessToken)
		if err != ErrInvalidToken {
			t.Errorf("ValidateToken() error = %v, want %v", err, ErrInvalidToken)
		}
	})
}

func TestJWTManager_ExpiredToken(t *testing.T) {
	// Create manager with 0 hour expiry (immediate expiration)
	manager := NewJWTManager("test-secret-key", 0, 0)
	userID := uuid.New()

	tokenPair, _ := manager.GenerateTokenPair(userID, "test@example.com", false)

	// Token should be expired immediately
	time.Sleep(time.Millisecond * 10)

	_, err := manager.ValidateToken(tokenPair.AccessToken)
	if err != ErrExpiredToken {
		t.Errorf("ValidateToken() error = %v, want %v", err, ErrExpiredToken)
	}
}

func TestJWTManager_DifferentUsers(t *testing.T) {
	manager := NewJWTManager("test-secret-key", 24, 7)

	user1ID := uuid.New()
	user2ID := uuid.New()

	token1, _ := manager.GenerateTokenPair(user1ID, "user1@example.com", false)
	token2, _ := manager.GenerateTokenPair(user2ID, "user2@example.com", true)

	claims1, _ := manager.ValidateToken(token1.AccessToken)
	claims2, _ := manager.ValidateToken(token2.AccessToken)

	if claims1.UserID == claims2.UserID {
		t.Error("Different users should have different user IDs in tokens")
	}

	if claims1.Email == claims2.Email {
		t.Error("Different users should have different emails in tokens")
	}

	if claims1.IsAdmin == claims2.IsAdmin {
		t.Error("Different users should have different admin status in tokens")
	}
}

func TestJWTManager_TokenContainsIssuer(t *testing.T) {
	manager := NewJWTManager("test-secret-key", 24, 7)
	userID := uuid.New()

	tokenPair, _ := manager.GenerateTokenPair(userID, "test@example.com", false)

	claims, _ := manager.ValidateToken(tokenPair.AccessToken)

	if claims.Issuer != "streaming-platform" {
		t.Errorf("Token issuer = %v, want 'streaming-platform'", claims.Issuer)
	}

	if claims.Subject != userID.String() {
		t.Errorf("Token subject = %v, want %v", claims.Subject, userID.String())
	}
}
