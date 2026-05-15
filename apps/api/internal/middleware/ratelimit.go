package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/redis/go-redis/v9"
)

type RateLimiterConfig struct {
	Max         int
	Window      time.Duration
	Prefix      string
	Identifier func(c echo.Context) string
}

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

func RateLimiter(client *redis.Client, cfg RateLimiterConfig) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			identifier := cfg.Identifier(c)
			key := cfg.Prefix + identifier
			ctx := c.Request().Context()

			allowed, remaining, resetAt, err := checkRateLimit(ctx, client, key, cfg.Max, cfg.Window)
			if err != nil {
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

func checkRateLimit(ctx context.Context, client *redis.Client, key string, max int, window time.Duration) (allowed bool, remaining int, resetAt int64, err error) {
	now := time.Now()
	windowStart := now.Add(-window).UnixMilli()
	resetAt = now.Add(window).Unix()

	pipe := client.Pipeline()

	pipe.ZRemRangeByScore(ctx, key, "0", strconv.FormatInt(windowStart, 10))
	countCmd := pipe.ZCard(ctx, key)
	pipe.ZAdd(ctx, key, redis.Z{Score: float64(now.UnixMilli()), Member: now.UnixMilli()})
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

func IPRateLimiterByPath(client *redis.Client, rules map[string]int) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			path := c.Path()
			max, ok := rules[path]
			if !ok {
				max = 100
			}

			limiter := DefaultIPLimiter(client, max, time.Minute)
			return limiter(next)(c)
		}
	}
}
