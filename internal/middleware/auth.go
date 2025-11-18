/*
Package middleware provides HTTP middleware for authentication and authorization.

This package implements:
  - AuthMiddleware: Requires valid JWT token for protected routes
  - OptionalAuthMiddleware: Adds user context if token present, but doesn't require it
  - AdminMiddleware: Restricts access to admin users only

User information is stored in request context and can be retrieved using
GetUserFromContext.
*/
package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/streaming-platform/internal/database"
	"github.com/streaming-platform/internal/models"
	"github.com/streaming-platform/internal/utils"
	"github.com/streaming-platform/pkg/jwt"
)

type contextKey string

const (
	UserContextKey   contextKey = "user"
	ClaimsContextKey contextKey = "claims"
)

// AuthMiddleware validates JWT tokens and adds user information to the request context.
// Returns 401 Unauthorized if the token is missing, invalid, or expired.
// Protected routes should use this middleware.
func AuthMiddleware(jwtManager *jwt.JWTManager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				utils.RespondWithError(w, http.StatusUnauthorized, "Authorization header required")
				return
			}

			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				utils.RespondWithError(w, http.StatusUnauthorized, "Invalid authorization header format")
				return
			}

			claims, err := jwtManager.ValidateToken(parts[1])
			if err != nil {
				if err == jwt.ErrExpiredToken {
					utils.RespondWithError(w, http.StatusUnauthorized, "Token has expired")
					return
				}
				utils.RespondWithError(w, http.StatusUnauthorized, "Invalid token")
				return
			}

			// Fetch user from database
			var user models.User
			if err := database.GetDB().First(&user, "id = ?", claims.UserID).Error; err != nil {
				utils.RespondWithError(w, http.StatusUnauthorized, "User not found")
				return
			}

			if !user.IsActive {
				utils.RespondWithError(w, http.StatusUnauthorized, "User account is deactivated")
				return
			}

			// Add user and claims to context
			ctx := context.WithValue(r.Context(), UserContextKey, &user)
			ctx = context.WithValue(ctx, ClaimsContextKey, claims)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// OptionalAuthMiddleware attempts to authenticate the user but allows
// requests to proceed even without valid authentication.
// Useful for routes that provide different responses for authenticated vs anonymous users.
func OptionalAuthMiddleware(jwtManager *jwt.JWTManager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				next.ServeHTTP(w, r)
				return
			}

			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				next.ServeHTTP(w, r)
				return
			}

			claims, err := jwtManager.ValidateToken(parts[1])
			if err != nil {
				next.ServeHTTP(w, r)
				return
			}

			// Fetch user from database
			var user models.User
			if err := database.GetDB().First(&user, "id = ?", claims.UserID).Error; err != nil {
				next.ServeHTTP(w, r)
				return
			}

			if user.IsActive {
				ctx := context.WithValue(r.Context(), UserContextKey, &user)
				ctx = context.WithValue(ctx, ClaimsContextKey, claims)
				r = r.WithContext(ctx)
			}

			next.ServeHTTP(w, r)
		})
	}
}

// AdminMiddleware restricts access to admin users only.
// Must be used after AuthMiddleware to ensure user context is available.
// Returns 403 Forbidden if the user is not an admin.
func AdminMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user := GetUserFromContext(r.Context())
		if user == nil {
			utils.RespondWithError(w, http.StatusUnauthorized, "Authentication required")
			return
		}

		if !user.IsAdmin {
			utils.RespondWithError(w, http.StatusForbidden, "Admin access required")
			return
		}

		next.ServeHTTP(w, r)
	})
}

func GetUserFromContext(ctx context.Context) *models.User {
	user, ok := ctx.Value(UserContextKey).(*models.User)
	if !ok {
		return nil
	}
	return user
}

func GetClaimsFromContext(ctx context.Context) *jwt.Claims {
	claims, ok := ctx.Value(ClaimsContextKey).(*jwt.Claims)
	if !ok {
		return nil
	}
	return claims
}
