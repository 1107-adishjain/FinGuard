package middlewares

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

type visitor struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

type ipRateLimiter struct {
	mu       sync.Mutex
	visitors map[string]*visitor
	rate     rate.Limit
	burst    int
}

func NewRateLimitMiddleware(requestRate rate.Limit, burst int) gin.HandlerFunc {
	limiter := &ipRateLimiter{
		visitors: make(map[string]*visitor),
		rate:     requestRate,
		burst:    burst,
	}
	go limiter.cleanupVisitors()
	return limiter.middleware
}

func (l *ipRateLimiter) middleware(c *gin.Context) {
	ip := c.ClientIP()
	if ip == "" {
		ip = "unknown"
	}

	if !l.getVisitor(ip).Allow() {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
			"error":   "rate limit exceeded",
			"details": "too many requests from this IP",
		})
		return
	}

	c.Next()
}

func (l *ipRateLimiter) getVisitor(ip string) *rate.Limiter {
	l.mu.Lock()
	defer l.mu.Unlock()

	if v, ok := l.visitors[ip]; ok {
		v.lastSeen = time.Now()
		return v.limiter
	}

	newLimiter := rate.NewLimiter(l.rate, l.burst)
	l.visitors[ip] = &visitor{limiter: newLimiter, lastSeen: time.Now()}
	return newLimiter
}

func (l *ipRateLimiter) cleanupVisitors() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		l.mu.Lock()
		for ip, v := range l.visitors {
			if time.Since(v.lastSeen) > 3*time.Minute {
				delete(l.visitors, ip)
			}
		}
		l.mu.Unlock()
	}
}
