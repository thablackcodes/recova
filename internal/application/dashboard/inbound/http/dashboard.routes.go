package dashboardhttp

import (
	"github.com/gin-gonic/gin"

	"recova/internal/adapters/http/middleware"
	dashboard "recova/internal/application/dashboard"
	recoveryapp "recova/internal/application/recovery"
)

type Deps struct {
	Dashboard *dashboard.GetMerchantDashboard
	Control   *recoveryapp.RecoveryControl
}

func RegisterRoutes(rg *gin.RouterGroup, deps Deps) {
	h := NewMerchantHandler(deps.Dashboard, deps.Control)
	g := rg.Group("/merchants/me")
	g.Use(middleware.AuthMiddleware)
	{
		g.GET("/summary", h.Summary)
		g.GET("/transactions", h.ListTransactions)
	}

	transactions := rg.Group("/transactions")
	transactions.Use(middleware.AuthMiddleware)
	{
		transactions.GET("/:id", h.GetTransaction)
	}
}
