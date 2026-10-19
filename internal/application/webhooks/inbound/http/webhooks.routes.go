package webhookshttp

import (
	"github.com/gin-gonic/gin"

	"recova/internal/adapters/http/middleware"

	"recova/internal/application/ports"
	"recova/internal/application/webhooks"
	"recova/internal/domain/merchant"
	"recova/internal/domain/settlementops"
	"recova/internal/domain/webhook"
)

type Deps struct {
	Service      *webhooks.IngestWebhook
	MaxBodyBytes int64
	Metrics      ports.WebhookMetrics
	Merchants    merchant.Repository
	Ops          settlementops.Repository
	EventReader  *webhooks.EventReader
	Deliveries   webhook.Repository
	RateLimit    gin.HandlerFunc
}

func RegisterRoutes(rg *gin.RouterGroup, deps Deps) {
	if deps.RateLimit != nil {
		rg.Use(deps.RateLimit)
	}
	h := NewWebhookHandler(deps.Service, deps.MaxBodyBytes, deps.Metrics, WebhookDependencies{Merchants: deps.Merchants, Ops: deps.Ops, EventReader: deps.EventReader, Deliveries: deps.Deliveries})
	rg.POST("/paystack/:merchantID", h.Paystack)
	rg.POST("/flutterwave/:merchantID", h.Flutterwave)
	rg.POST("/korapay/:merchantID", h.Korapay)
	rg.POST("/nomba/:merchantID", h.Nomba)
	rg.POST("/safehaven/:merchantID", h.SafeHaven)
	rg.POST("/monnify/:merchantID", h.Monnify)
}

type MerchantDeps struct {
	Reader     *webhooks.EventReader
	Deliveries webhook.Repository
}

func RegisterMerchantRoutes(rg *gin.RouterGroup, deps MerchantDeps) {
	h := NewWebhookHandler(nil, 0, nil, WebhookDependencies{EventReader: deps.Reader, Deliveries: deps.Deliveries})
	g := rg.Group("/merchants/me")
	g.Use(middleware.AuthMiddleware)
	{
		g.GET("/provider-events", h.ListMerchantEvents)
		g.GET("/inbound-deliveries", h.ListInboundDeliveries)
	}
}
