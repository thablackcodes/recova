package disputeshttp

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"recova/internal/api/responses"
	"recova/internal/application/disputes"
	"recova/internal/application/disputes/dtos"
	"recova/internal/domain/dispute"
	"recova/internal/shared/authctx"
	"recova/pkg/pagination"
)

type Handler struct{ service disputes.DisputeService }

func NewHandler(s disputes.DisputeService) *Handler { return &Handler{service: s} }

func (h *Handler) Create(ctx *gin.Context) {
	var req dtos.RegisterRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		responses.Error(ctx, http.StatusBadRequest, responses.ValidationErrorToJSON(err))
		return
	}
	d, err := h.service.Register(ctx, authctx.MerchantID(ctx), req)
	if err != nil {
		responses.Error(ctx, http.StatusBadRequest, err.Error())
		return
	}
	ctx.JSON(http.StatusCreated, d)
}

func (h *Handler) List(ctx *gin.Context) {
	page, limit, offset := pagination.GetPagination(ctx)
	items, err := h.service.List(ctx, authctx.MerchantID(ctx), limit+1, offset)
	if err != nil {
		responses.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	pagination.Respond(ctx, items, page, limit)
}

func (h *Handler) Summary(ctx *gin.Context) {
	v, err := h.service.Summary(ctx, authctx.MerchantID(ctx))
	if err != nil {
		responses.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"data": v})
}

func (h *Handler) Get(ctx *gin.Context) {
	d, err := h.service.Get(ctx, authctx.MerchantID(ctx), ctx.Param("id"))
	if err != nil {
		if errors.Is(err, dispute.ErrDisputeNotFound) {
			responses.Error(ctx, http.StatusNotFound, "dispute not found")
			return
		}
		responses.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	ctx.JSON(http.StatusOK, d)
}

func (h *Handler) SetStatus(ctx *gin.Context) {
	var req dtos.SetStatusRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		responses.Error(ctx, http.StatusBadRequest, responses.ValidationErrorToJSON(err))
		return
	}
	d, err := h.service.SetStatus(ctx, authctx.MerchantID(ctx), ctx.Param("id"), req)
	if err != nil {
		responses.Error(ctx, http.StatusBadRequest, err.Error())
		return
	}
	ctx.JSON(http.StatusOK, d)
}

func (h *Handler) Resolve(ctx *gin.Context) {
	var req dtos.ResolveRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		responses.Error(ctx, http.StatusBadRequest, responses.ValidationErrorToJSON(err))
		return
	}
	d, err := h.service.Resolve(ctx, authctx.MerchantID(ctx), ctx.Param("id"), req)
	if err != nil {
		responses.Error(ctx, http.StatusBadRequest, err.Error())
		return
	}
	ctx.JSON(http.StatusOK, d)
}

func (h *Handler) AddEvidence(ctx *gin.Context) {
	var req dtos.AddEvidenceRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		responses.Error(ctx, http.StatusBadRequest, responses.ValidationErrorToJSON(err))
		return
	}
	e, err := h.service.AddEvidence(ctx, authctx.MerchantID(ctx), ctx.Param("id"), req)
	if err != nil {
		responses.Error(ctx, http.StatusBadRequest, err.Error())
		return
	}
	ctx.JSON(http.StatusCreated, e)
}

func (h *Handler) Evidence(ctx *gin.Context) {
	items, err := h.service.Evidence(ctx, authctx.MerchantID(ctx), ctx.Param("id"))
	if err != nil {
		responses.Error(ctx, http.StatusNotFound, err.Error())
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"data": items})
}
