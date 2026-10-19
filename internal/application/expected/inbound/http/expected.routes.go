package expectedhttp

import (
	"github.com/gin-gonic/gin"

	"recova/internal/adapters/http/middleware"
	"recova/internal/application/expected"
)

type Deps struct{ Service expected.ExpectedService }

func RegisterRoutes(rg *gin.RouterGroup, deps Deps) {
	h := NewHandler(deps.Service)
	g := rg.Group("/merchants/me/expected-payments")
	g.Use(middleware.AuthMiddleware)
	{
		g.POST("", h.Register)
		g.GET("", h.List)
	}
}
