package auth

import (
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/labstack/echo/v4"

	"github.com/socialai/api/internal/response"
)

var passwordRegex = regexp.MustCompile(`^[a-zA-Z0-9\p{P}]+$`)

func emailRegex() *regexp.Regexp {
	return regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
}

// Handler handles HTTP requests for authentication.
type Handler struct {
	svc         *Service
	cookieSecure bool
}

// NewHandler creates a new auth handler.
func NewHandler(svc *Service, baseURL string) *Handler {
	secure := strings.HasPrefix(baseURL, "https://")
	return &Handler{svc: svc, cookieSecure: secure}
}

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
	if l := len(req.Username); l < 3 || l > 50 {
		return response.Send(c, response.BadRequest("username must be between 3 and 50 characters"))
	}
	if !emailRegex().MatchString(req.Email) {
		return response.Send(c, response.BadRequest("invalid email format"))
	}
	if len(req.Password) < 8 {
		return response.Send(c, response.BadRequest("password must be at least 8 characters"))
	}
	if !passwordRegex.MatchString(req.Password) {
		return response.Send(c, response.BadRequest("password contains invalid characters"))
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
		if err := h.svc.Logout(c.Request().Context(), userID, refreshToken); err != nil {
			return response.Send(c, response.InternalError("failed to revoke session"))
		}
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

func cookieBase(path string, secure bool) *http.Cookie {
	return &http.Cookie{Path: path, HttpOnly: true, Secure: secure, SameSite: http.SameSiteStrictMode}
}

func (h *Handler) setCookies(c echo.Context, accessToken, refreshToken string, maxAge int) {
	ac := cookieBase("/", h.cookieSecure)
	ac.Name, ac.Value, ac.MaxAge = CookieAccess, accessToken, maxAge
	rc := cookieBase("/", h.cookieSecure)
	rc.Name, rc.Value, rc.MaxAge = CookieRefresh, refreshToken, maxAge
	c.SetCookie(ac)
	c.SetCookie(rc)
}

func (h *Handler) clearCookies(c echo.Context) {
	ac := cookieBase("/", h.cookieSecure)
	ac.Name, ac.MaxAge, ac.Expires = CookieAccess, -1, time.Unix(0, 0)
	rc := cookieBase("/", h.cookieSecure)
	rc.Name, rc.MaxAge, rc.Expires = CookieRefresh, -1, time.Unix(0, 0)
	c.SetCookie(ac)
	c.SetCookie(rc)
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
