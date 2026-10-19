package gatewayshttp

import (
	"github.com/gin-gonic/gin"

	"recova/internal/adapters/http/middleware"
	"recova/internal/application/gateways"
)

type Deps struct{ Service *gateways.Service }

func RegisterRoutes(rg *gin.RouterGroup, deps Deps) {
	h := NewHandler(deps.Service)
	g := rg.Group("/merchants/me/gateways")
	g.Use(middleware.AuthMiddleware)
	{
		g.GET("", h.List)
		g.POST("", h.Connect)
		g.PATCH("/:provider", h.Connect)
		g.POST("/:provider/rotate", h.Rotate)
		g.DELETE("/:provider", h.Remove)
	}
}
