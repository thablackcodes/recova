package settlementhttp

import (
	"github.com/gin-gonic/gin"

	"recova/internal/adapters/http/middleware"
	"recova/internal/application/settlements"
)

type Deps struct{ Service *settlements.Service }

func RegisterRoutes(rg *gin.RouterGroup, deps Deps) {
	h := NewHandler(deps.Service)
	g := rg.Group("/merchants/me")
	g.Use(middleware.AuthMiddleware)
	{
		g.GET("/settlements", h.List)
		g.GET("/ledger", h.ListLedger)
	}

	settlements := rg.Group("/settlements")
	settlements.Use(middleware.AuthMiddleware)
	{
		settlements.GET("/:id", h.Get)
	}
}
