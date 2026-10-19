package settlementopshttp

import (
	"github.com/gin-gonic/gin"

	"recova/internal/adapters/http/middleware"
	opsapp "recova/internal/application/settlementops"
)

type Deps struct{ Service opsapp.SettlementOpsService }

func RegisterRoutes(rg *gin.RouterGroup, deps Deps) {
	h := New(deps.Service)
	g := rg.Group("/merchants/me")
	g.Use(middleware.AuthMiddleware)
	{
		g.GET("/provider-health", h.Health)
		g.POST("/reconciliation-runs", h.Reconcile)
		g.POST("/reconciliation-runs/csv", h.ReconcileCSV)
		g.GET("/webhook-deliveries", h.Deliveries)
		g.POST("/webhook-deliveries/:id/replay", h.ReplayDelivery)
		g.GET("/settlement-report", h.Report)
		g.GET("/audit-events", h.Audit)
	}
}
