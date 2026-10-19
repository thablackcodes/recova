package bootstrap

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"recova/internal/adapters/http/middleware"
	"recova/internal/adapters/metrics"
	analyticsapp "recova/internal/application/analytics"
	analyticshttp "recova/internal/application/analytics/inbound/http"
	apikeyapp "recova/internal/application/apikey"
	apikeyhttp "recova/internal/application/apikey/inbound/http"
	authapp "recova/internal/application/auth"
	authhttp "recova/internal/application/auth/inbound/http"
	dashboardapp "recova/internal/application/dashboard"
	dashboardhttp "recova/internal/application/dashboard/inbound/http"
	disputesapp "recova/internal/application/disputes"
	disputeshttp "recova/internal/application/disputes/inbound/http"
	expectedapp "recova/internal/application/expected"
	expectedhttp "recova/internal/application/expected/inbound/http"
	exportsapp "recova/internal/application/exports"
	exportshttp "recova/internal/application/exports/inbound/http"
	gatewaysapp "recova/internal/application/gateways"
	gatewayshttp "recova/internal/application/gateways/inbound/http"
	incidentsapp "recova/internal/application/incidents"
	incidentshttp "recova/internal/application/incidents/inbound/http"
	profileapp "recova/internal/application/profile"
	profilehttp "recova/internal/application/profile/inbound/http"
	recoveryapp "recova/internal/application/recovery"
	settlementopsapp "recova/internal/application/settlementops"
	settlementopshttp "recova/internal/application/settlementops/inbound/http"
	settlementsapp "recova/internal/application/settlements"
	settlementhttp "recova/internal/application/settlements/inbound/http"
	webhooksapp "recova/internal/application/webhooks"
	webhookshttp "recova/internal/application/webhooks/inbound/http"
	"recova/internal/domain/merchant"
	"recova/internal/domain/settlementops"
	"recova/internal/domain/webhook"
	"recova/internal/shared/authjwt"
)

type RouteDependencies struct {
	Merchants         merchant.Repository
	JWT               authjwt.Manager
	RateLimitPerSec   int
	MaxBodyBytes      int64
	HealthPing        func(context.Context) error
	Metrics           *metrics.Metrics
	Auth              authapp.AuthService
	Dashboard         *dashboardapp.GetMerchantDashboard
	RecoveryControl   *recoveryapp.RecoveryControl
	Gateways          *gatewaysapp.Service
	Profile           *profileapp.Service
	SettlementOps     settlementopsapp.SettlementOpsService
	Settlements       *settlementsapp.Service
	Incidents         incidentsapp.IncidentService
	Expected          expectedapp.ExpectedService
	Analytics         analyticsapp.AnalyticsService
	APIKeys           apikeyapp.APIKeyService
	Disputes          disputesapp.DisputeService
	Exports           exportsapp.ExportService
	Webhooks          *webhooksapp.IngestWebhook
	WebhookEvents     *webhooksapp.EventReader
	WebhookDeliveries webhook.Repository
	SettlementRepo    settlementops.Repository
}

func RegisterRoutes(r *gin.Engine, deps RouteDependencies) {
	r.Use(gin.Recovery())
	r.GET("/healthz", func(ctx *gin.Context) { ctx.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	r.GET("/readyz", func(ctx *gin.Context) {
		if deps.HealthPing != nil {
			if err := deps.HealthPing(ctx); err != nil {
				ctx.JSON(http.StatusServiceUnavailable, gin.H{"status": "unavailable", "detail": err.Error()})
				return
			}
		}
		ctx.JSON(http.StatusOK, gin.H{"status": "ready"})
	})
	if deps.Metrics != nil {
		r.GET("/metrics", gin.WrapH(deps.Metrics.Handler()))
	}

	v1 := r.Group("/v1")
	authhttp.RegisterPublicRoutes(v1, authhttp.Deps{Service: deps.Auth})
	webhookRoutes := v1.Group("/webhooks")
	webhookshttp.RegisterRoutes(webhookRoutes, webhookshttp.Deps{
		Service: deps.Webhooks, MaxBodyBytes: deps.MaxBodyBytes,
		Metrics: deps.Metrics, Merchants: deps.Merchants, Ops: deps.SettlementRepo,
		Deliveries: deps.WebhookDeliveries,
		RateLimit:  middleware.RateLimitGin(deps.RateLimitPerSec),
	})

	merchantRoutes := v1.Group("")
	middleware.ConfigureAuth(deps.Merchants, deps.JWT, deps.APIKeys)
	webhookshttp.RegisterMerchantRoutes(merchantRoutes, webhookshttp.MerchantDeps{
		Reader: deps.WebhookEvents, Deliveries: deps.WebhookDeliveries,
	})
	authhttp.RegisterMerchantRoutes(merchantRoutes, authhttp.Deps{Service: deps.Auth})
	dashboardhttp.RegisterRoutes(merchantRoutes, dashboardhttp.Deps{Dashboard: deps.Dashboard, Control: deps.RecoveryControl})
	gatewayshttp.RegisterRoutes(merchantRoutes, gatewayshttp.Deps{Service: deps.Gateways})
	profilehttp.RegisterRoutes(merchantRoutes, profilehttp.Deps{Service: deps.Profile})
	settlementopshttp.RegisterRoutes(merchantRoutes, settlementopshttp.Deps{Service: deps.SettlementOps})
	settlementhttp.RegisterRoutes(merchantRoutes, settlementhttp.Deps{Service: deps.Settlements})
	incidentshttp.RegisterRoutes(merchantRoutes, incidentshttp.Deps{Service: deps.Incidents})
	expectedhttp.RegisterRoutes(merchantRoutes, expectedhttp.Deps{Service: deps.Expected})
	analyticshttp.RegisterRoutes(merchantRoutes, analyticshttp.Deps{Service: deps.Analytics})
	apikeyhttp.RegisterRoutes(merchantRoutes, apikeyhttp.Deps{Service: deps.APIKeys})
	disputeshttp.RegisterRoutes(merchantRoutes, disputeshttp.Deps{Service: deps.Disputes})
	exportshttp.RegisterRoutes(merchantRoutes, exportshttp.Deps{Service: deps.Exports})
}
