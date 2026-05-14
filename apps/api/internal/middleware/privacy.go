package middleware

import (
	"net/http"
	"path/filepath"
	"strings"

	"github.com/labstack/echo/v4"

	"github.com/socialai/api/internal/auth"
	"github.com/socialai/api/internal/image"
)

// PrivacyMiddleware protects uploaded files by checking is_public status.
// It only allows access to private images if the requester owns the image.
func PrivacyMiddleware(imgHandler *image.Handler) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			userID := auth.GetUserID(c)
			filename := filepath.Base(c.Request().URL.Path)

			if filename == "" || strings.HasPrefix(filename, ".") {
				return c.JSON(http.StatusForbidden, map[string]string{
					"message": "access denied",
				})
			}

			ownerID, isPublic, err := imgHandler.CheckOwnership(c.Request().Context(), filename)
			if err != nil {
				return c.JSON(http.StatusInternalServerError, map[string]string{
					"message": "internal server error",
				})
			}

			if !isPublic && userID != ownerID {
				return c.JSON(http.StatusForbidden, map[string]string{
					"message": "access denied",
				})
			}

			return next(c)
		}
	}
}
