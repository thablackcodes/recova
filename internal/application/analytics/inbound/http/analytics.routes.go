package analyticshttp

import (
	"github.com/gin-gonic/gin"

	"recova/internal/adapters/http/middleware"
	"recova/internal/application/analytics"
)

type Deps struct{ Service analytics.AnalyticsService }

func RegisterRoutes(rg *gin.RouterGroup, deps Deps) {
	h := NewHandler(deps.Service)
	g := rg.Group("/merchants/me/insights")
	g.Use(middleware.AuthMiddleware)
	{
		g.GET("", h.Overview)
	}
}
