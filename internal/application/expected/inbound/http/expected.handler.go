package expectedhttp

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"recova/internal/api/responses"
	"recova/internal/application/expected"
	"recova/internal/application/expected/dtos"
	"recova/internal/shared/authctx"
	"recova/pkg/pagination"
)

type Handler struct{ service expected.ExpectedService }

func NewHandler(s expected.ExpectedService) *Handler { return &Handler{service: s} }

func (h *Handler) Register(ctx *gin.Context) {
	var req dtos.RegisterRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		responses.Error(ctx, http.StatusBadRequest, responses.ValidationErrorToJSON(err))
		return
	}
	out, err := h.service.Register(ctx, authctx.MerchantID(ctx), req)
	if err != nil {
		responses.Error(ctx, http.StatusBadRequest, err.Error())
		return
	}
	ctx.JSON(http.StatusAccepted, gin.H{"data": out})
}

func (h *Handler) List(ctx *gin.Context) {
	page, limit, offset := pagination.GetPagination(ctx)
	out, err := h.service.List(ctx, authctx.MerchantID(ctx), ctx.Query("status"), limit+1, offset)
	if err != nil {
		responses.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	pagination.Respond(ctx, out, page, limit)
}
