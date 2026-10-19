package settlementopshttp

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"recova/internal/api/responses"
	opsapp "recova/internal/application/settlementops"
	"recova/internal/application/settlementops/dtos"
	"recova/internal/shared/authctx"
	"recova/pkg/pagination"
)

type Handler struct{ service opsapp.SettlementOpsService }

func New(s opsapp.SettlementOpsService) *Handler { return &Handler{service: s} }

func (h *Handler) Health(ctx *gin.Context) {
	v, err := h.service.Health(ctx, authctx.MerchantID(ctx))
	if err != nil {
		responses.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"data": v})
}
func (h *Handler) Reconcile(ctx *gin.Context) {
	var req dtos.ReconcileRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		responses.Error(ctx, http.StatusBadRequest, responses.ValidationErrorToJSON(err))
		return
	}
	id := authctx.MerchantID(ctx)
	v, err := h.service.Reconcile(ctx, id, id, req.Provider, req.Rows)
	if err != nil {
		responses.Error(ctx, http.StatusBadRequest, err.Error())
		return
	}
	ctx.JSON(http.StatusCreated, v)
}
func (h *Handler) Deliveries(ctx *gin.Context) {
	page, limit, offset := pagination.GetPagination(ctx)
	v, err := h.service.Deliveries(ctx, authctx.MerchantID(ctx), limit+1, offset)
	if err != nil {
		responses.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	pagination.Respond(ctx, v, page, limit)
}

func (h *Handler) ReplayDelivery(ctx *gin.Context) {
	job, err := h.service.ReplayDelivery(ctx, authctx.MerchantID(ctx), ctx.Param("id"))
	if err != nil {
		responses.Error(ctx, http.StatusBadRequest, err.Error())
		return
	}
	ctx.JSON(http.StatusAccepted, gin.H{"data": job})
}
func (h *Handler) Report(ctx *gin.Context) {
	v, err := h.service.Report(ctx, authctx.MerchantID(ctx))
	if err != nil {
		responses.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"data": v})
}
func (h *Handler) Audit(ctx *gin.Context) {
	_, limit, _ := pagination.GetPagination(ctx)
	v, err := h.service.Audit(ctx, authctx.MerchantID(ctx), ctx.Query("settlement_id"), limit)
	if err != nil {
		responses.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"data": v})
}
func (h *Handler) GetPolicy(ctx *gin.Context) {
	v, err := h.service.Policy(ctx, authctx.MerchantID(ctx), ctx.DefaultQuery("currency", "NGN"))
	if err != nil {
		responses.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	ctx.JSON(http.StatusOK, v)
}
func (h *Handler) SetPolicy(ctx *gin.Context) {
	var req dtos.SetPolicyRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		responses.Error(ctx, http.StatusBadRequest, responses.ValidationErrorToJSON(err))
		return
	}
	p := req.PayoutPolicy
	if p.Currency == "" {
		p.Currency = ctx.DefaultQuery("currency", "NGN")
	}
	id := authctx.MerchantID(ctx)
	if err := h.service.SetPolicy(ctx, id, id, p); err != nil {
		responses.Error(ctx, http.StatusBadRequest, err.Error())
		return
	}
	ctx.JSON(http.StatusOK, p)
}
func (h *Handler) Routes(ctx *gin.Context) {
	currency := ctx.Query("currency")
	amount, _ := strconv.ParseInt(ctx.DefaultQuery("amount_minor", "0"), 10, 64)
	v, err := h.service.RoutesFor(ctx, authctx.MerchantID(ctx), currency, amount)
	if err != nil {
		responses.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"data": v})
}
func (h *Handler) SaveRoute(ctx *gin.Context) {
	var req dtos.SaveRouteRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		responses.Error(ctx, http.StatusBadRequest, responses.ValidationErrorToJSON(err))
		return
	}
	v := req.RouteCandidate
	id := authctx.MerchantID(ctx)
	if err := h.service.SaveRoute(ctx, id, id, v); err != nil {
		responses.Error(ctx, http.StatusBadRequest, err.Error())
		return
	}
	ctx.JSON(http.StatusOK, v)
}
func (h *Handler) Beneficiaries(ctx *gin.Context) {
	v, err := h.service.Beneficiaries(ctx, authctx.MerchantID(ctx))
	if err != nil {
		responses.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"data": v})
}
func (h *Handler) DeleteBeneficiary(ctx *gin.Context) {
	if err := h.service.DeleteBeneficiary(ctx, authctx.MerchantID(ctx), ctx.Param("id")); err != nil {
		responses.Error(ctx, http.StatusNotFound, err.Error())
		return
	}
	ctx.Status(http.StatusNoContent)
}
