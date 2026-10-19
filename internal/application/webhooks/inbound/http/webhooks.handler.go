package webhookshttp

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"recova/internal/api/responses"
	"recova/internal/application/ports"
	"recova/internal/application/webhooks"
	"recova/internal/domain/merchant"
	"recova/internal/domain/settlementops"
	"recova/internal/domain/webhook"
	"recova/internal/shared/authctx"
	"recova/pkg/pagination"
)

type WebhookHandler struct {
	ingest      *webhooks.IngestWebhook
	maxBody     int64
	metrics     ports.WebhookMetrics
	merchants   merchant.Repository
	ops         settlementops.Repository
	eventReader *webhooks.EventReader
	deliveries  webhook.Repository
}

func (h *WebhookHandler) ListMerchantEvents(ctx *gin.Context) {
	if h.eventReader == nil {
		responses.Error(ctx, http.StatusServiceUnavailable, "provider event feed is unavailable")
		return
	}
	page, limit, offset := pagination.GetPagination(ctx)
	items, err := h.eventReader.List(ctx, authctx.MerchantID(ctx), strings.ToLower(ctx.Query("provider")), limit+1, offset)
	if err != nil {
		responses.Error(ctx, http.StatusInternalServerError, "could not list provider events")
		return
	}
	pagination.Respond(ctx, items, page, limit)
}

type WebhookDependencies struct {
	Merchants   merchant.Repository
	Ops         settlementops.Repository
	EventReader *webhooks.EventReader
	Deliveries  webhook.Repository
}

func NewWebhookHandler(ingest *webhooks.IngestWebhook, maxBody int64, m ports.WebhookMetrics, dependencies ...WebhookDependencies) *WebhookHandler {
	if maxBody <= 0 {
		maxBody = 1 << 20
	}
	h := &WebhookHandler{ingest: ingest, maxBody: maxBody, metrics: m}
	if len(dependencies) > 0 {
		h.merchants = dependencies[0].Merchants
		h.ops = dependencies[0].Ops
		h.eventReader = dependencies[0].EventReader
		h.deliveries = dependencies[0].Deliveries
	}
	return h
}

func (h *WebhookHandler) Paystack(ctx *gin.Context) {
	h.handle(ctx, "paystack", "x-paystack-signature")
}

func (h *WebhookHandler) Flutterwave(ctx *gin.Context) {
	h.handle(ctx, "flutterwave", "verif-hash")
}

func (h *WebhookHandler) Korapay(ctx *gin.Context) {
	h.handle(ctx, "korapay", "x-korapay-signature")
}

func (h *WebhookHandler) Nomba(ctx *gin.Context) { h.handle(ctx, "nomba", "x-nomba-signature") }

func (h *WebhookHandler) SafeHaven(ctx *gin.Context) {
	h.handle(ctx, "safehaven", "x-safehaven-signature")
}

func (h *WebhookHandler) Monnify(ctx *gin.Context) { h.handle(ctx, "monnify", "monnify-signature") }

func (h *WebhookHandler) handle(ctx *gin.Context, provider, signatureHeader string) {
	merchantID := ctx.Param("merchantID")
	if merchantID == "" {
		responses.Error(ctx, http.StatusBadRequest, "missing merchant id")
		return
	}
	body, err := io.ReadAll(io.LimitReader(ctx.Request.Body, h.maxBody))
	if err != nil {
		responses.Error(ctx, http.StatusBadRequest, "could not read body")
		return
	}
	result, err := h.ingest.Execute(ctx, webhooks.IngestWebhookInput{
		MerchantID: merchantID,
		Provider:   provider,
		RawBody:    body,
		Signature:  ctx.GetHeader(signatureHeader),
	})
	h.recordDelivery(ctx, merchantID, provider, body, ctx.GetHeader(signatureHeader), result, err)
	if err != nil {
		if errors.Is(err, merchant.ErrNotFound) || errors.Is(err, merchant.ErrGatewayNotFound) {
			responses.Error(ctx, http.StatusNotFound, "merchant or gateway not found")
			return
		}
		responses.Error(ctx, http.StatusInternalServerError, "could not record webhook")
		return
	}
	if !result.Accepted {
		switch {
		case result.Reason == "unknown provider":
			responses.Error(ctx, http.StatusNotFound, "unknown provider")
		case strings.Contains(result.Reason, "signature"):
			h.observe(provider, "unverified")
			ctx.JSON(http.StatusAccepted, gin.H{"status": "accepted", "verified": false, "event_id": result.EventID, "reason": "signature not verified"})
		case result.Duplicate:
			h.observe(provider, "duplicate")
			ctx.JSON(http.StatusOK, gin.H{"status": "duplicate"})
		default:
			h.observe(provider, "rejected")
			responses.Error(ctx, http.StatusBadRequest, result.Reason)
		}
		return
	}
	if result.Duplicate {
		h.observe(provider, "duplicate")
	} else {
		h.observe(provider, "accepted")
	}
	if provider != "safehaven" {
		if err := h.relay(ctx, provider, merchantID, result.EventID, body, ctx.GetHeader(signatureHeader)); err != nil {
			log.Printf("webhook relay enqueue failed: merchant_id=%s provider=%s event_id=%s error=%v", merchantID, provider, result.EventID, err)
			responses.Error(ctx, http.StatusInternalServerError, "could not queue company webhook delivery")
			return
		}
	}
	ctx.JSON(http.StatusOK, gin.H{"status": "accepted", "verified": true, "duplicate": result.Duplicate, "event_id": result.EventID})
}

func (h *WebhookHandler) relay(ctx *gin.Context, provider, merchantID, eventID string, body []byte, signature string) error {
	if h.merchants == nil {
		return nil
	}
	gateway, err := h.merchants.GetGateway(ctx, merchantID, provider)
	if err != nil {
		return err
	}
	if gateway.DownstreamWebhookURL == "" {
		return nil
	}
	if h.ops == nil {
		return fmt.Errorf("webhook relay repository is unavailable")
	}
	return h.ops.EnqueueRelay(ctx, &settlementops.RelayJob{MerchantID: merchantID, EventID: eventID, URL: gateway.DownstreamWebhookURL, Provider: provider, Signature: signature, Payload: body})
}

func (h *WebhookHandler) observe(provider, result string) {
	if h.metrics == nil {
		return
	}
	h.metrics.ObserveWebhook(provider, result)
	if result == "invalid_signature" {
		h.metrics.ObserveWebhookSignatureFailure(provider)
	}
}

func (h *WebhookHandler) ListInboundDeliveries(ctx *gin.Context) {
	if h.deliveries == nil {
		responses.Error(ctx, http.StatusServiceUnavailable, "delivery log is unavailable")
		return
	}
	page, limit, offset := pagination.GetPagination(ctx)
	items, err := h.deliveries.ListDeliveries(ctx, authctx.MerchantID(ctx), strings.ToLower(ctx.Query("provider")), limit+1, offset)
	if err != nil {
		responses.Error(ctx, http.StatusInternalServerError, "could not list webhook deliveries")
		return
	}
	pagination.Respond(ctx, items, page, limit)
}

func (h *WebhookHandler) recordDelivery(ctx *gin.Context, merchantID, provider string, body []byte, signature string, result webhooks.IngestWebhookResult, execErr error) {
	if h.deliveries == nil {
		return
	}
	outcome := "accepted"
	switch {
	case execErr != nil:
		outcome = "error"
	case result.Reason == "unknown provider":
		outcome = "unknown_provider"
	case result.Reason == "unknown merchant" || result.Reason == "merchant has no connection for provider":
		outcome = "unknown_merchant"
	case result.Duplicate:
		outcome = "duplicate"
	case !result.Accepted && strings.Contains(result.Reason, "signature"):
		outcome = "unverified"
	case !result.Accepted:
		outcome = "rejected"
	}
	sum := sha256.Sum256(body)
	d := &webhook.Delivery{
		MerchantID:       merchantID,
		Provider:         provider,
		ReceivedAt:       time.Now().UTC(),
		SourceIP:         ctx.ClientIP(),
		UserAgent:        ctx.GetHeader("User-Agent"),
		BodySHA256:       hex.EncodeToString(sum[:]),
		BodySize:         len(body),
		SignaturePresent: strings.TrimSpace(signature) != "",
		SignatureValid:   result.SignatureValid,
		EventType:        result.EventType,
		ProviderEventID:  result.ProviderEventID,
		Outcome:          outcome,
		Duplicate:        result.Duplicate,
	}
	if err := h.deliveries.RecordDelivery(ctx, d); err != nil {
		log.Printf("webhook delivery log failed: merchant_id=%s provider=%s error=%v", merchantID, provider, err)
	}
}
