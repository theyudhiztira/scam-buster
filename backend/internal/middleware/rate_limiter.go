package middleware

import (
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type tokenBucket struct {
	tokens         float64
	lastRefillTime time.Time
	mu             sync.Mutex
}

type RateLimiter struct {
	buckets       map[string]*tokenBucket
	mu            sync.RWMutex
	maxTokens     float64
	refillRate    float64
	cleanupTicker *time.Ticker
	done          chan bool
}

type RateLimiterConfig struct {
	RequestsPerMinute int
	CleanupInterval   time.Duration
}

func NewRateLimiter(config RateLimiterConfig) *RateLimiter {
	if config.RequestsPerMinute <= 0 {
		config.RequestsPerMinute = 10
	}
	if config.CleanupInterval <= 0 {
		config.CleanupInterval = 5 * time.Minute
	}

	rl := &RateLimiter{
		buckets:       make(map[string]*tokenBucket),
		maxTokens:     float64(config.RequestsPerMinute),
		refillRate:    float64(config.RequestsPerMinute) / 60.0,
		cleanupTicker: time.NewTicker(config.CleanupInterval),
		done:          make(chan bool),
	}

	go rl.cleanupRoutine()

	return rl
}

func (rl *RateLimiter) getBucket(ip string) *tokenBucket {
	rl.mu.RLock()
	bucket, exists := rl.buckets[ip]
	rl.mu.RUnlock()

	if exists {
		return bucket
	}

	rl.mu.Lock()
	defer rl.mu.Unlock()

	bucket, exists = rl.buckets[ip]
	if exists {
		return bucket
	}

	bucket = &tokenBucket{
		tokens:         rl.maxTokens,
		lastRefillTime: time.Now(),
	}
	rl.buckets[ip] = bucket

	return bucket
}

func (rl *RateLimiter) allowRequest(ip string) bool {
	bucket := rl.getBucket(ip)

	bucket.mu.Lock()
	defer bucket.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(bucket.lastRefillTime).Seconds()

	bucket.tokens += elapsed * rl.refillRate
	if bucket.tokens > rl.maxTokens {
		bucket.tokens = rl.maxTokens
	}

	bucket.lastRefillTime = now

	if bucket.tokens >= 1.0 {
		bucket.tokens -= 1.0
		return true
	}

	return false
}

func (rl *RateLimiter) cleanupRoutine() {
	for {
		select {
		case <-rl.cleanupTicker.C:
			rl.cleanup()
		case <-rl.done:
			return
		}
	}
}

func (rl *RateLimiter) cleanup() {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	for ip, bucket := range rl.buckets {
		bucket.mu.Lock()
		elapsed := now.Sub(bucket.lastRefillTime)
		bucket.mu.Unlock()

		if elapsed > 10*time.Minute {
			delete(rl.buckets, ip)
		}
	}
}

func (rl *RateLimiter) Stop() {
	rl.cleanupTicker.Stop()
	close(rl.done)
}

func (rl *RateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := getClientIP(c)

		if !rl.allowRequest(ip) {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error":   "Rate limit exceeded",
				"message": "Too many requests. Please try again later.",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

func getClientIP(c *gin.Context) string {
	if xff := c.GetHeader("X-Forwarded-For"); xff != "" {
		ips := parseXForwardedFor(xff)
		if len(ips) > 0 {
			return ips[0]
		}
	}

	if xri := c.GetHeader("X-Real-IP"); xri != "" {
		if ip := net.ParseIP(xri); ip != nil {
			return xri
		}
	}

	ip, _, err := net.SplitHostPort(c.Request.RemoteAddr)
	if err != nil {
		return c.Request.RemoteAddr
	}

	return ip
}

func parseXForwardedFor(header string) []string {
	var ips []string
	for i := 0; i < len(header); {
		start := i
		for i < len(header) && header[i] != ',' {
			i++
		}

		ip := header[start:i]
		for len(ip) > 0 && (ip[0] == ' ' || ip[0] == '\t') {
			ip = ip[1:]
		}
		for len(ip) > 0 && (ip[len(ip)-1] == ' ' || ip[len(ip)-1] == '\t') {
			ip = ip[:len(ip)-1]
		}

		if parsedIP := net.ParseIP(ip); parsedIP != nil {
			ips = append(ips, ip)
		}

		if i < len(header) {
			i++
		}
	}

	return ips
}
