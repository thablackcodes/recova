package apikeyhttp

import (
	"github.com/gin-gonic/gin"

	"recova/internal/adapters/http/middleware"
	"recova/internal/application/apikey"
)

type Deps struct{ Service apikey.APIKeyService }

func RegisterRoutes(rg *gin.RouterGroup, deps Deps) {
	h := NewHandler(deps.Service)
	g := rg.Group("/merchants/me/api-keys")
	g.Use(middleware.AuthMiddleware)
	{
		g.POST("", h.Create)
		g.GET("", h.List)
		g.DELETE("/:id", h.Revoke)
	}
}
