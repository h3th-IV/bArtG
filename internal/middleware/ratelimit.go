package middleware

import (
	"time"

	"github.com/bArtG/internal/utils"
	"github.com/gin-gonic/gin"
	"github.com/ulule/limiter/v3"
	mgin "github.com/ulule/limiter/v3/drivers/middleware/gin"
	"github.com/ulule/limiter/v3/drivers/store/memory"
)

// RateLimit protects the API from abuse. We use in-memory store for simplicity; Redis is better at scale.
func RateLimit(requestsPerMinute int) gin.HandlerFunc {
	rate := limiter.Rate{
		Period: 1 * time.Minute,
		Limit:  int64(requestsPerMinute),
	}
	store := memory.NewStore()
	instance := limiter.New(store, rate)
	return mgin.NewMiddleware(instance, mgin.WithLimitReachedHandler(func(c *gin.Context) {
		utils.Error(c, 429, "Rate limit exceeded. Please try again later.")
	}))
}
