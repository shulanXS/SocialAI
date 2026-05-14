package auth

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v4"

	"github.com/socialai/api/internal/response"
)

// Handler handles HTTP requests for authentication.
type Handler struct {
	svc *Service
}

// NewHandler creates a new auth handler.
func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

const (
	cookiePath   = "/"
	cookieSecure = false // set to true in production with HTTPS
)

func (h *Handler) Register(c echo.Context) error {
	var req RegisterRequest
	if err := c.Bind(&req); err != nil {
		return response.Send(c, response.BadRequest("invalid request body"))
	}

	req.Email = strings.TrimSpace(req.Email)
	req.Username = strings.TrimSpace(req.Username)
	req.Password = strings.TrimSpace(req.Password)

	if req.Email == "" || req.Username == "" || req.Password == "" {
		return response.Send(c, response.BadRequest("email, username and password are required"))
	}
	if len(req.Password) < 8 {
		return response.Send(c, response.BadRequest("password must be at least 8 characters"))
	}

	tokens, err := h.svc.Register(c.Request().Context(), req)
	if err != nil {
		return h.mapError(c, err)
	}

	h.setCookies(c, tokens.AccessToken, tokens.RefreshToken, tokens.ExpiresIn)
	return response.Send(c, response.OK(tokens))
}

func (h *Handler) Login(c echo.Context) error {
	var req LoginRequest
	if err := c.Bind(&req); err != nil {
		return response.Send(c, response.BadRequest("invalid request body"))
	}

	req.Email = strings.TrimSpace(req.Email)
	if req.Email == "" || req.Password == "" {
		return response.Send(c, response.BadRequest("email and password are required"))
	}

	tokens, err := h.svc.Login(c.Request().Context(), req.Email, req.Password)
	if err != nil {
		return h.mapError(c, err)
	}

	h.setCookies(c, tokens.AccessToken, tokens.RefreshToken, tokens.ExpiresIn)
	return response.Send(c, response.OK(tokens))
}

func (h *Handler) Refresh(c echo.Context) error {
	refreshToken := GetCookieRefresh(c)
	if refreshToken == "" {
		return response.Send(c, response.Unauthorized("refresh token required"))
	}

	tokens, err := h.svc.RefreshToken(c.Request().Context(), refreshToken)
	if err != nil {
		return h.mapError(c, err)
	}

	h.setCookies(c, tokens.AccessToken, tokens.RefreshToken, tokens.ExpiresIn)
	return response.Send(c, response.OK(tokens))
}

func (h *Handler) Logout(c echo.Context) error {
	userID := GetUserID(c)
	if userID == "" {
		return response.Send(c, response.Unauthorized("authentication required"))
	}

	refreshToken := GetCookieRefresh(c)
	if refreshToken != "" {
		_ = h.svc.Logout(c.Request().Context(), userID, refreshToken)
	}

	h.clearCookies(c)
	return response.Send(c, response.OK(map[string]string{"message": "logged out"}))
}

func (h *Handler) LogoutAll(c echo.Context) error {
	userID := GetUserID(c)
	if userID == "" {
		return response.Send(c, response.Unauthorized("authentication required"))
	}

	if err := h.svc.LogoutAll(c.Request().Context(), userID); err != nil {
		return response.Send(c, response.InternalError("logout failed"))
	}

	h.clearCookies(c)
	return response.Send(c, response.OK(map[string]string{"message": "logged out from all devices"}))
}

// ─── Cookie Helpers ───────────────────────────────────────────────────────────

func (h *Handler) setCookies(c echo.Context, accessToken, refreshToken string, maxAge int) {
	c.SetCookie(&http.Cookie{
		Name:     cookieAccess,
		Value:    accessToken,
		Path:     cookiePath,
		HttpOnly: true,
		Secure:   cookieSecure,
		SameSite: http.SameSiteStrictMode,
		MaxAge:  maxAge,
	})
	c.SetCookie(&http.Cookie{
		Name:     cookieRefresh,
		Value:    refreshToken,
		Path:     cookiePath,
		HttpOnly: true,
		Secure:   cookieSecure,
		SameSite: http.SameSiteStrictMode,
		MaxAge:  maxAge,
	})
}

func (h *Handler) clearCookies(c echo.Context) {
	c.SetCookie(&http.Cookie{
		Name:     cookieAccess,
		Value:    "",
		Path:     cookiePath,
		HttpOnly: true,
		Secure:   cookieSecure,
		SameSite: http.SameSiteStrictMode,
		MaxAge:  -1,
		Expires:  time.Unix(0, 0),
	})
	c.SetCookie(&http.Cookie{
		Name:     cookieRefresh,
		Value:    "",
		Path:     cookiePath,
		HttpOnly: true,
		Secure:   cookieSecure,
		SameSite: http.SameSiteStrictMode,
		MaxAge:  -1,
		Expires:  time.Unix(0, 0),
	})
}

// ─── Error Mapping ───────────────────────────────────────────────────────────

func (h *Handler) mapError(c echo.Context, err error) error {
	switch {
	case errors.Is(err, ErrUserNotFound),
		errors.Is(err, ErrInvalidCredentials):
		return response.Send(c, response.Unauthorized("invalid email or password"))
	case errors.Is(err, ErrEmailTaken):
		return response.Send(c, response.Conflict("email already registered"))
	case errors.Is(err, ErrUsernameTaken):
		return response.Send(c, response.Conflict("username already taken"))
	case errors.Is(err, ErrTokenExpired):
		return response.Send(c, response.Unauthorized("token expired"))
	case errors.Is(err, ErrTokenRevoked):
		return response.Send(c, response.Unauthorized("token revoked"))
	case errors.Is(err, ErrTokenInvalid):
		return response.Send(c, response.Unauthorized("invalid token"))
	default:
		return response.Send(c, response.InternalError("internal server error"))
	}
}
