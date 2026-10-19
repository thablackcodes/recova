package disputeshttp

import (
	"github.com/gin-gonic/gin"

	"recova/internal/adapters/http/middleware"
	"recova/internal/application/disputes"
)

type Deps struct{ Service disputes.DisputeService }

func RegisterRoutes(rg *gin.RouterGroup, deps Deps) {
	h := NewHandler(deps.Service)
	g := rg.Group("/merchants/me/disputes")
	g.Use(middleware.AuthMiddleware)
	{
		g.POST("", h.Create)
		g.GET("", h.List)
		g.GET("/summary", h.Summary)
		g.GET("/:id", h.Get)
		g.POST("/:id/status", h.SetStatus)
		g.POST("/:id/resolve", h.Resolve)
		g.POST("/:id/evidence", h.AddEvidence)
		g.GET("/:id/evidence", h.Evidence)
	}
}
