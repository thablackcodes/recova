package middleware

import (
	"context"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"recova/internal/api/responses"
	"recova/internal/domain/merchant"
	"recova/internal/shared/authctx"
	"recova/internal/shared/authjwt"
)

type APIKeyResolver interface {
	ResolveMerchantID(ctx context.Context, token string) (string, error)
}

type authDeps struct {
	merchants merchant.Repository
	jwt       authjwt.Manager
	keys      APIKeyResolver
}

var (
	authMu      sync.RWMutex
	authDepsSet *authDeps
)

func ConfigureAuth(merchants merchant.Repository, jwt authjwt.Manager, keys APIKeyResolver) {
	authMu.Lock()
	defer authMu.Unlock()
	authDepsSet = &authDeps{merchants: merchants, jwt: jwt, keys: keys}
}

func AuthMiddleware(ctx *gin.Context) {
	authMu.RLock()
	deps := authDepsSet
	authMu.RUnlock()
	if deps == nil {
		responses.Error(ctx, 500, "auth middleware is not configured")
		ctx.Abort()
		return
	}
	authenticate(ctx, deps)
}

func AuthGin(merchants merchant.Repository, jwt authjwt.Manager, keys APIKeyResolver) gin.HandlerFunc {
	deps := &authDeps{merchants: merchants, jwt: jwt, keys: keys}
	return func(ctx *gin.Context) { authenticate(ctx, deps) }
}

func authenticate(ctx *gin.Context, deps *authDeps) {
	{
		const prefix = "Bearer "
		header := ctx.GetHeader("Authorization")
		if len(header) < len(prefix) || header[:len(prefix)] != prefix {
			responses.Error(ctx, 401, "missing or invalid credentials")
			ctx.Abort()
			return
		}
		token := header[len(prefix):]
		var m *merchant.Merchant
		var err error
		if deps.jwt.AccessSecret != "" {
			claims, parseErr := deps.jwt.ParseAccess(token)
			if parseErr == nil {
				m, err = deps.merchants.GetByID(ctx, claims.MerchantID)
			} else {
				err = parseErr
			}
		} else {
			m, err = deps.merchants.GetByAuthToken(ctx, token)
		}
		if err != nil && deps.keys != nil {
			if merchantID, keyErr := deps.keys.ResolveMerchantID(ctx, token); keyErr == nil && merchantID != "" {
				m, err = deps.merchants.GetByID(ctx, merchantID)
			}
		}
		if err != nil {
			responses.Error(ctx, 401, "missing or invalid credentials")
			ctx.Abort()
			return
		}
		authctx.SetAuthUser(ctx, m)
		ctx.Next()
	}
}

type ginRateLimiter struct {
	mu     sync.Mutex
	perSec int
	window time.Time
	counts map[string]int
}

func RateLimitGin(perSec int) gin.HandlerFunc {
	rl := &ginRateLimiter{perSec: perSec, counts: make(map[string]int)}
	return func(ctx *gin.Context) {
		if perSec <= 0 {
			ctx.Next()
			return
		}
		key := ctx.Param("merchantID")
		if key == "" {
			key = ctx.ClientIP()
		}
		if !rl.allow(key, time.Now()) {
			ctx.Header("Retry-After", "1")
			responses.Error(ctx, 429, "too many requests")
			ctx.Abort()
			return
		}
		ctx.Next()
	}
}

func (rl *ginRateLimiter) allow(key string, now time.Time) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	if now.Sub(rl.window) >= time.Second {
		rl.window = now
		rl.counts = make(map[string]int)
	}
	rl.counts[key]++
	return rl.counts[key] <= rl.perSec
}
