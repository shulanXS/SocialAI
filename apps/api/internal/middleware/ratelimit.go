package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/redis/go-redis/v9"
)

// RateLimiterConfig defines rate limit parameters.
type RateLimiterConfig struct {
	// Max requests per window
	Max int
	// Window duration
	Window time.Duration
	// Key prefix
	Prefix string
	// Identifier extractor: extracts identifier (IP or userID) from request
	Identifier func(c echo.Context) string
}

// DefaultIPLimiter is a rate limiter by IP address.
func DefaultIPLimiter(client *redis.Client, max int, window time.Duration) echo.MiddlewareFunc {
	return RateLimiter(client, RateLimiterConfig{
		Max:     max,
		Window:  window,
		Prefix:  "ratelimit:ip:",
		Identifier: func(c echo.Context) string {
			return c.RealIP()
		},
	})
}

// RateLimiter returns a Redis-based sliding window rate limiter middleware.
func RateLimiter(client *redis.Client, cfg RateLimiterConfig) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			identifier := cfg.Identifier(c)
			key := cfg.Prefix + identifier
			ctx := c.Request().Context()

			allowed, remaining, resetAt, err := checkRateLimit(ctx, client, key, cfg.Max, cfg.Window)
			if err != nil {
				// Fail open: allow request if Redis is unavailable
				return next(c)
			}

			c.Response().Header().Set("X-RateLimit-Limit", strconv.Itoa(cfg.Max))
			c.Response().Header().Set("X-RateLimit-Remaining", strconv.Itoa(remaining))
			c.Response().Header().Set("X-RateLimit-Reset", strconv.FormatInt(resetAt, 10))

			if !allowed {
				c.Response().Header().Set("Retry-After", strconv.FormatInt(int64(time.Until(time.Unix(resetAt, 0)).Seconds()), 10))
				return c.JSON(http.StatusTooManyRequests, map[string]string{
					"message": "rate limit exceeded",
				})
			}

			return next(c)
		}
	}
}

// checkRateLimit uses Redis MULTI/EXEC for atomic sliding window.
func checkRateLimit(ctx context.Context, client *redis.Client, key string, max int, window time.Duration) (allowed bool, remaining int, resetAt int64, err error) {
	now := time.Now()
	windowStart := now.Add(-window).UnixMilli()
	resetAt = now.Add(window).Unix()

	pipe := client.Pipeline()

	// Remove old entries outside the window
	pipe.ZRemRangeByScore(ctx, key, "0", strconv.FormatInt(windowStart, 10))

	// Count current entries
	countCmd := pipe.ZCard(ctx, key)

	// Add current request
	pipe.ZAdd(ctx, key, redis.Z{Score: float64(now.UnixMilli()), Member: now.UnixMilli()})

	// Set expiry on the key
	pipe.Expire(ctx, key, window)

	if _, err := pipe.Exec(ctx); err != nil {
		return true, max, resetAt, fmt.Errorf("rate limit pipeline: %w", err)
	}

	count := int(countCmd.Val())
	remaining = max - count - 1
	if remaining < 0 {
		remaining = 0
	}
	allowed = count < max

	return allowed, remaining, resetAt, nil
}

// IPRateLimiterByPath returns a path-specific rate limiter.
func IPRateLimiterByPath(client *redis.Client, rules map[string]int) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			path := c.Path()
			max, ok := rules[path]
			if !ok {
				max = 100 // default
			}

			limiter := DefaultIPLimiter(client, max, time.Minute)
			return limiter(next)(c)
		}
	}
}

// StripPrefix is a middleware that strips a prefix from the request path.
// This is useful when serving the API from a subpath.
func StripPrefix(prefix string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			path := c.Request().URL.Path
			if strings.HasPrefix(path, prefix) {
				c.Request().URL.Path = strings.TrimPrefix(path, prefix)
			}
			return next(c)
		}
	}
}
