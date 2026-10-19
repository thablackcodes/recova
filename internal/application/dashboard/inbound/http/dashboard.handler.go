package dashboardhttp

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"recova/internal/api/responses"
	"recova/internal/application/dashboard"
	dto "recova/internal/application/dashboard/dtos"
	recoveryapp "recova/internal/application/recovery"
	"recova/internal/domain/transaction"
	"recova/internal/shared/authctx"
	"recova/pkg/pagination"
)

type MerchantHandler struct {
	dashboard *dashboard.GetMerchantDashboard
	control   *recoveryapp.RecoveryControl
}

func NewMerchantHandler(d *dashboard.GetMerchantDashboard, c *recoveryapp.RecoveryControl) *MerchantHandler {
	return &MerchantHandler{dashboard: d, control: c}
}

func (h *MerchantHandler) Summary(ctx *gin.Context) {
	merchantID := authctx.MerchantID(ctx)
	summary, err := h.dashboard.Summary(ctx, merchantID)
	if err != nil {
		responses.Error(ctx, http.StatusInternalServerError, "could not load summary")
		return
	}
	ctx.JSON(http.StatusOK, dto.FromSummary(summary))
}

func (h *MerchantHandler) ListTransactions(ctx *gin.Context) {
	merchantID := authctx.MerchantID(ctx)
	page, limit, offset := pagination.GetPagination(ctx)
	txs, err := h.dashboard.ListTransactions(ctx, merchantID, limit+1, offset)
	if err != nil {
		responses.Error(ctx, http.StatusInternalServerError, "could not list transactions")
		return
	}
	out := make([]dto.TransactionResponse, 0, len(txs))
	for _, tx := range txs {
		out = append(out, dto.FromTransaction(tx))
	}
	out, hasMore := pagination.Paginate(out, limit)
	ctx.JSON(http.StatusOK, dto.ListResponse{Data: out, Limit: limit, Offset: offset, Page: page, HasMore: hasMore})
}

func (h *MerchantHandler) ListRecoveryJobs(ctx *gin.Context) {
	merchantID := authctx.MerchantID(ctx)
	page, limit, offset := pagination.GetPagination(ctx)
	jobs, err := h.dashboard.ListRecoveryJobs(ctx, merchantID, limit+1, offset)
	if err != nil {
		responses.Error(ctx, http.StatusInternalServerError, "could not list recovery jobs")
		return
	}
	out := make([]dto.RecoveryJobResponse, 0, len(jobs))
	for _, job := range jobs {
		out = append(out, dto.FromRecoveryJob(job))
	}
	out, hasMore := pagination.Paginate(out, limit)
	ctx.JSON(http.StatusOK, dto.ListResponse{Data: out, Limit: limit, Offset: offset, Page: page, HasMore: hasMore})
}

func (h *MerchantHandler) GetTransaction(ctx *gin.Context) {
	merchantID := authctx.MerchantID(ctx)
	detail, err := h.dashboard.GetTransaction(ctx, merchantID, ctx.Param("id"))
	if err != nil {
		if errors.Is(err, transaction.ErrNotFound) {
			responses.Error(ctx, http.StatusNotFound, "transaction not found")
			return
		}
		responses.Error(ctx, http.StatusInternalServerError, "could not load transaction")
		return
	}
	attempts := make([]dto.AttemptResponse, 0, len(detail.Attempts))
	for _, attempt := range detail.Attempts {
		attempts = append(attempts, dto.FromAttempt(attempt))
	}
	ctx.JSON(http.StatusOK, dto.TransactionDetailResponse{
		Transaction: dto.FromTransaction(detail.Transaction),
		Attempts:    attempts,
	})
}

func (h *MerchantHandler) Recover(ctx *gin.Context) {
	merchantID := authctx.MerchantID(ctx)
	jobs, err := h.control.ManualRecover(ctx, merchantID, ctx.Param("id"))
	if err != nil {
		switch {
		case errors.Is(err, transaction.ErrNotFound):
			responses.Error(ctx, http.StatusNotFound, "transaction not found")
		case errors.Is(err, recoveryapp.ErrNotRecoverable):
			responses.Error(ctx, http.StatusConflict, "transaction is not in a recoverable state")
		default:
			responses.Error(ctx, http.StatusInternalServerError, "could not schedule recovery")
		}
		return
	}
	out := make([]dto.RecoveryJobResponse, 0, len(jobs))
	for _, job := range jobs {
		out = append(out, dto.FromRecoveryJob(job))
	}
	ctx.JSON(http.StatusAccepted, dto.ListResponse{Data: out})
}

func (h *MerchantHandler) CancelJob(ctx *gin.Context) {
	merchantID := authctx.MerchantID(ctx)
	if err := h.control.Cancel(ctx, merchantID, ctx.Param("id")); err != nil {
		if errors.Is(err, transaction.ErrNotFound) {
			responses.Error(ctx, http.StatusNotFound, "recovery job not found")
			return
		}
		responses.Error(ctx, http.StatusConflict, "recovery job could not be cancelled")
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"status": "cancelled"})
}
