package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/socialai/api/internal"
	"github.com/socialai/api/internal/config"
)

type Service struct {
	Cfg   *config.Config
	Repo  *Repo
	Cache *Cache
}

func NewService(cfg *config.Config, repo *Repo, cache *Cache) *Service {
	return &Service{Cfg: cfg, Repo: repo, Cache: cache}
}

func (s *Service) Register(ctx context.Context, req RegisterRequest) (*TokenResponse, error) {
	existing, err := s.Repo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		return nil, fmt.Errorf("check email: %w", err)
	}
	if existing != nil {
		return nil, ErrEmailTaken
	}

	existing, err = s.Repo.GetUserByUsername(ctx, req.Username)
	if err != nil {
		return nil, fmt.Errorf("check username: %w", err)
	}
	if existing != nil {
		return nil, ErrUsernameTaken
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	user, err := s.Repo.CreateUser(ctx, req.Username, req.Email, string(hashed))
	if err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}

	return s.generateTokens(ctx, internal.UID(user.ID), user.Username, user.Email, user.CreatedAt.Time)
}

func (s *Service) Login(ctx context.Context, email, password string) (*TokenResponse, error) {
	user, err := s.Repo.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	if user == nil {
		return nil, ErrUserNotFound
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	return s.generateTokens(ctx, internal.UID(user.ID), user.Username, user.Email, user.CreatedAt.Time)
}

func (s *Service) RefreshToken(ctx context.Context, refreshToken string) (*TokenResponse, error) {
	claims, err := s.validateRefreshToken(refreshToken)
	if err != nil {
		return nil, err
	}

	valid, err := s.Cache.IsRefreshTokenValid(ctx, claims.UserID, refreshToken)
	if err != nil {
		return nil, fmt.Errorf("check refresh token validity: %w", err)
	}
	if !valid {
		return nil, ErrTokenRevoked
	}

	user, err := s.Repo.GetUserByID(ctx, claims.UserID)
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	if user == nil {
		return nil, ErrUserNotFound
	}

	// Revoke old refresh token
	if err := s.Cache.RevokeRefreshToken(ctx, claims.UserID, refreshToken); err != nil {
		return nil, fmt.Errorf("revoke old token: %w", err)
	}

	// Generate new access token
	accessToken, err := s.generateAccessToken(claims.UserID, claims.Username)
	if err != nil {
		return nil, fmt.Errorf("generate access token: %w", err)
	}

	// Generate and store new refresh token
	newRefreshToken, err := s.generateRefreshToken(claims.UserID, claims.Username)
	if err != nil {
		return nil, fmt.Errorf("generate refresh token: %w", err)
	}
	if err := s.Cache.AddRefreshTokenToFamily(ctx, claims.UserID, newRefreshToken, s.Cfg.RefreshTokenTTL); err != nil {
		return nil, fmt.Errorf("store new refresh token: %w", err)
	}

	return &TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
		ExpiresIn:   int(s.Cfg.AccessTokenTTL.Seconds()),
		User: UserInfo{
			ID:        internal.UID(user.ID),
			Username:  user.Username,
			Email:     user.Email,
			CreatedAt: user.CreatedAt.Time,
		},
	}, nil
}

func (s *Service) Logout(ctx context.Context, userID, refreshToken string) error {
	if err := s.Cache.RevokeRefreshToken(ctx, userID, refreshToken); err != nil {
		return fmt.Errorf("revoke refresh token: %w", err)
	}
	return nil
}

func (s *Service) LogoutAll(ctx context.Context, userID string) error {
	if err := s.Cache.RevokeAllUserTokens(ctx, userID); err != nil {
		return fmt.Errorf("revoke all tokens: %w", err)
	}
	return nil
}

func (s *Service) RevokeAccessToken(ctx context.Context, jti string, ttl time.Duration) error {
	return s.Cache.RevokeAccessToken(ctx, jti, ttl)
}

func (s *Service) ValidateAccessToken(ctx context.Context, tokenString string) (*accessClaimsPublic, error) {
	claims, err := s.parseAccessToken(tokenString)
	if err != nil {
		return nil, err
	}

	revoked, err := s.Cache.IsAccessTokenRevoked(ctx, claims.ID)
	if err != nil {
		return nil, fmt.Errorf("check token revocation: %w", err)
	}
	if revoked {
		return nil, ErrTokenRevoked
	}

	return claims, nil
}

// ─── Token Generation ─────────────────────────────────────────────────────────

type accessClaimsPublic struct {
	ID       string `json:"jti"`
	Subject  string `json:"sub"`
	UserID   string `json:"uid"`
	Username string `json:"uname"`
	jwt.RegisteredClaims
}

type refreshClaims struct {
	UserID   string `json:"uid"`
	Username string `json:"uname"`
	jwt.RegisteredClaims
}

func (s *Service) generateTokens(ctx context.Context, userID, username, email string, createdAt time.Time) (*TokenResponse, error) {
	accessToken, err := s.generateAccessToken(userID, username)
	if err != nil {
		return nil, fmt.Errorf("generate access token: %w", err)
	}

	refreshToken, err := s.generateRefreshToken(userID, username)
	if err != nil {
		return nil, fmt.Errorf("generate refresh token: %w", err)
	}

	if err := s.Cache.AddRefreshTokenToFamily(ctx, userID, refreshToken, s.Cfg.RefreshTokenTTL); err != nil {
		return nil, fmt.Errorf("store refresh token: %w", err)
	}

	return &TokenResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:   int(s.Cfg.AccessTokenTTL.Seconds()),
		User: UserInfo{
			ID:        userID,
			Username:  username,
			Email:     email,
			CreatedAt: createdAt,
		},
	}, nil
}

func (s *Service) generateAccessToken(userID, username string) (string, error) {
	now := time.Now()
	id := uuid.NewString()
	claims := accessClaimsPublic{
		ID:       id,
		Subject:  userID,
		UserID:   userID,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        id,
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.Cfg.AccessTokenTTL)),
			NotBefore: jwt.NewNumericDate(now),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.Cfg.JWTSecret))
}

func (s *Service) generateRefreshToken(userID, username string) (string, error) {
	now := time.Now()
	id := uuid.NewString()
	claims := refreshClaims{
		UserID:   userID,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ID:        id,
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.Cfg.RefreshTokenTTL)),
			NotBefore: jwt.NewNumericDate(now),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(s.Cfg.JWTSecret))
	if err != nil {
		return "", fmt.Errorf("sign refresh token: %w", err)
	}
	return signed, nil
}

func (s *Service) parseAccessToken(tokenString string) (*accessClaimsPublic, error) {
	token, err := jwt.ParseWithClaims(tokenString, &accessClaimsPublic{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.Cfg.JWTSecret), nil
	})
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrTokenExpired
		}
		return nil, ErrTokenInvalid
	}

	claims, ok := token.Claims.(*accessClaimsPublic)
	if !ok || !token.Valid {
		return nil, ErrTokenInvalid
	}
	return claims, nil
}

func (s *Service) validateRefreshToken(tokenString string) (*refreshClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &refreshClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.Cfg.JWTSecret), nil
	})
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrTokenExpired
		}
		return nil, ErrTokenInvalid
	}

	claims, ok := token.Claims.(*refreshClaims)
	if !ok || !token.Valid {
		return nil, ErrTokenInvalid
	}
	return claims, nil
}
