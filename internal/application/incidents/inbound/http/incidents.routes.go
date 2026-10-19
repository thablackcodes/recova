package incidentshttp

import (
	"github.com/gin-gonic/gin"

	"recova/internal/adapters/http/middleware"
	"recova/internal/application/incidents"
)

type Deps struct{ Service incidents.IncidentService }

func RegisterRoutes(rg *gin.RouterGroup, deps Deps) {
	h := NewHandler(deps.Service)
	g := rg.Group("/merchants/me/incidents")
	g.Use(middleware.AuthMiddleware)
	{
		g.GET("", h.List)
		g.GET("/summary", h.Summary)
		g.GET("/:id", h.Get)
		g.POST("/:id/ack", h.Acknowledge)
		g.POST("/:id/resolve", h.Resolve)
	}

	alerts := rg.Group("/merchants/me/alert-rules")
	alerts.Use(middleware.AuthMiddleware)
	{
		alerts.GET("", h.Config)
		alerts.PUT("", h.SaveConfig)
	}
}
