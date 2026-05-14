package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	tokenFamilyPrefix = "token_family:"
	revokedPrefix    = "revoked:"
)

// Cache handles Redis operations for token management.
type Cache struct {
	Client *redis.Client
}

// NewCache creates a new auth cache.
func NewCache(client *redis.Client) *Cache {
	return &Cache{Client: client}
}

// AddRefreshTokenToFamily adds a refresh token fingerprint to the user's token family set.
func (c *Cache) AddRefreshTokenToFamily(ctx context.Context, userID, refreshToken string, ttl time.Duration) error {
	fp := fingerprint(refreshToken)
	key := tokenFamilyPrefix + userID

	pipe := c.Client.Pipeline()
	pipe.SAdd(ctx, key, fp)
	pipe.Expire(ctx, key, ttl)
	if _, err := pipe.Exec(ctx); err != nil {
		return fmt.Errorf("add refresh token to family: %w", err)
	}
	return nil
}

// IsRefreshTokenValid checks if a refresh token fingerprint exists in the user's family.
func (c *Cache) IsRefreshTokenValid(ctx context.Context, userID, refreshToken string) (bool, error) {
	fp := fingerprint(refreshToken)
	key := tokenFamilyPrefix + userID
	ok, err := c.Client.SIsMember(ctx, key, fp).Result()
	if err != nil {
		return false, fmt.Errorf("check refresh token validity: %w", err)
	}
	return ok, nil
}

// RevokeRefreshToken removes a specific refresh token from the user's family.
func (c *Cache) RevokeRefreshToken(ctx context.Context, userID, refreshToken string) error {
	fp := fingerprint(refreshToken)
	key := tokenFamilyPrefix + userID
	if err := c.Client.SRem(ctx, key, fp).Err(); err != nil {
		return fmt.Errorf("revoke refresh token: %w", err)
	}
	return nil
}

// RevokeAllUserTokens removes all refresh tokens for a user (logout from all devices).
func (c *Cache) RevokeAllUserTokens(ctx context.Context, userID string) error {
	key := tokenFamilyPrefix + userID
	if err := c.Client.Del(ctx, key).Err(); err != nil {
		return fmt.Errorf("revoke all user tokens: %w", err)
	}
	return nil
}

// RevokeAccessToken adds an access token JTI to the revocation list until its expiry.
func (c *Cache) RevokeAccessToken(ctx context.Context, jti string, ttl time.Duration) error {
	key := revokedPrefix + jti
	if err := c.Client.Set(ctx, key, "1", ttl).Err(); err != nil {
		return fmt.Errorf("revoke access token: %w", err)
	}
	return nil
}

// IsAccessTokenRevoked checks if an access token JTI is in the revocation list.
func (c *Cache) IsAccessTokenRevoked(ctx context.Context, jti string) (bool, error) {
	key := revokedPrefix + jti
	exists, err := c.Client.Exists(ctx, key).Result()
	if err != nil {
		return false, fmt.Errorf("check access token revocation: %w", err)
	}
	return exists > 0, nil
}

// fingerprint returns a SHA256 hash of a token for safe Redis storage.
func fingerprint(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}
