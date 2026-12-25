package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"hercules/backend/internal/shared/response"
)

// RequestID assigna un identificador únic X-Request-Id a cada petició per a traçabilitat de logs i errors.
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		rid := strings.TrimSpace(c.GetHeader("X-Request-Id"))
		if rid == "" || len(rid) > 128 || strings.ContainsAny(rid, "\r\n") {
			var b [12]byte
			if _, err := rand.Read(b[:]); err == nil {
				rid = hex.EncodeToString(b[:])
			} else {
				rid = time.Now().Format("20060102150405.000000")
			}
		}
		c.Set("request_id", rid)
		c.Writer.Header().Set("X-Request-Id", rid)
		c.Next()
	}
}

// SecurityHeaders afegeix capçaleres HTTP de seguretat bàsiques a totes les respostes.
func SecurityHeaders(isProduction bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Header("Permissions-Policy", "geolocation=(), microphone=(), camera=()")
		c.Header("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		if isProduction {
			c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		c.Next()
	}
}

type rateEntry struct {
	count   int
	resetAt time.Time
}

const maxRateLimitEntries = 50000

// RateLimit aplica una finestra fixa per IP (en memòria, acotada) per protegir endpoints sensibles o públics.
func RateLimit(maxRequests int, window time.Duration) gin.HandlerFunc {
	var (
		mu      sync.Mutex
		entries = make(map[string]*rateEntry)
		lastGC  = time.Now()
	)

	return func(c *gin.Context) {
		now := time.Now()
		ip := c.ClientIP()

		mu.Lock()
		if now.Sub(lastGC) > window || len(entries) >= maxRateLimitEntries {
			for k, v := range entries {
				if now.After(v.resetAt) {
					delete(entries, k)
				}
			}
			if len(entries) >= maxRateLimitEntries {
				entries = make(map[string]*rateEntry)
			}
			lastGC = now
		}

		e, ok := entries[ip]
		if !ok || now.After(e.resetAt) {
			entries[ip] = &rateEntry{count: 1, resetAt: now.Add(window)}
			mu.Unlock()
			c.Next()
			return
		}

		if e.count >= maxRequests {
			mu.Unlock()
			response.Error(c, http.StatusTooManyRequests, "RATE_LIMITED", "Too many requests, please try again later")
			c.Abort()
			return
		}
		e.count++
		mu.Unlock()
		c.Next()
	}
}
