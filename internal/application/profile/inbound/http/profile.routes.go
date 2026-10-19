package profilehttp

import (
	"github.com/gin-gonic/gin"

	"recova/internal/adapters/http/middleware"
	"recova/internal/application/profile"
)

type Deps struct{ Service *profile.Service }

func RegisterRoutes(rg *gin.RouterGroup, deps Deps) {
	h := NewHandler(deps.Service)
	g := rg.Group("/merchants/me/profile")
	g.Use(middleware.AuthMiddleware)
	{
		g.GET("", h.Get)
		g.PATCH("", h.Update)
	}
}
