package exportshttp

import (
	"github.com/gin-gonic/gin"

	"recova/internal/adapters/http/middleware"
	"recova/internal/application/exports"
)

type Deps struct{ Service exports.ExportService }

func RegisterRoutes(rg *gin.RouterGroup, deps Deps) {
	h := NewHandler(deps.Service)
	g := rg.Group("/merchants/me/exports")
	g.Use(middleware.AuthMiddleware)
	{
		g.GET("/ledger.csv", h.LedgerCSV)
		g.GET("/inbound-deliveries.csv", h.DeliveriesCSV)
		g.GET("/incidents.csv", h.IncidentsCSV)
	}
}
