package auth

import (
	"strings"

	"github.com/labstack/echo/v4"

	"github.com/socialai/api/internal/response"
)

const (
	// UserIDKey is the context key for the authenticated user ID.
	UserIDKey = "user_id"
	// UsernameKey is the context key for the authenticated username.
	UsernameKey = "username"
	// ClaimsKey is the context key for the full JWT claims.
	ClaimsKey = "claims"

	cookieAccess  = "access_token"
	cookieRefresh = "refresh_token"
)

// GetUserID extracts the user ID from the Echo context.
func GetUserID(c echo.Context) string {
	if v := c.Get(UserIDKey); v != nil {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

// GetUsername extracts the username from the Echo context.
func GetUsername(c echo.Context) string {
	if v := c.Get(UsernameKey); v != nil {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

// GetCookieAccess reads the access token from cookie.
func GetCookieAccess(c echo.Context) string {
	if cookie, err := c.Cookie(cookieAccess); err == nil {
		return cookie.Value
	}
	return ""
}

// GetCookieRefresh reads the refresh token from cookie.
func GetCookieRefresh(c echo.Context) string {
	if cookie, err := c.Cookie(cookieRefresh); err == nil {
		return cookie.Value
	}
	return ""
}

// AuthMiddleware validates the access token from Cookie and sets user context.
func AuthMiddleware(svc *Service) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			var tokenValue string

			// Try Cookie first
			tokenValue = GetCookieAccess(c)

			// Fallback: Authorization header for programmatic clients
			if tokenValue == "" {
				auth := c.Request().Header.Get("Authorization")
				if strings.HasPrefix(auth, "Bearer ") {
					tokenValue = strings.TrimPrefix(auth, "Bearer ")
				}
			}

			if tokenValue == "" {
				return next(c) // anonymous
			}

			claims, err := svc.ValidateAccessToken(c.Request().Context(), tokenValue)
			if err != nil {
				return next(c) // invalid token, continue as anonymous
			}

			c.Set(UserIDKey, claims.Subject)
			c.Set(UsernameKey, claims.Username)
			c.Set(ClaimsKey, claims)

			return next(c)
		}
	}
}

// RequireAuth is a middleware that returns 401 if the user is not authenticated.
func RequireAuth() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if GetUserID(c) == "" {
				return response.Send(c, response.Unauthorized("authentication required"))
			}
			return next(c)
		}
	}
}
