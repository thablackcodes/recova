package settlementhttp

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"recova/internal/api/responses"
	"recova/internal/application/settlements"
	"recova/internal/shared/authctx"
	"recova/pkg/pagination"
)

type Handler struct{ service *settlements.Service }

func NewHandler(s *settlements.Service) *Handler { return &Handler{service: s} }
func (h *Handler) List(ctx *gin.Context) {
	page, limit, offset := pagination.GetPagination(ctx)
	items, err := h.service.List(ctx, authctx.MerchantID(ctx), limit+1, offset)
	if err != nil {
		responses.Error(ctx, http.StatusInternalServerError, err)
		return
	}
	pagination.Respond(ctx, items, page, limit)
}

func (h *Handler) ListLedger(ctx *gin.Context) {
	page, limit, offset := pagination.GetPagination(ctx)
	items, err := h.service.ListLedger(ctx, authctx.MerchantID(ctx), limit+1, offset)
	if err != nil {
		responses.Error(ctx, http.StatusInternalServerError, err)
		return
	}
	pagination.Respond(ctx, items, page, limit)
}

func (h *Handler) Get(ctx *gin.Context) {
	item, err := h.service.Get(ctx, authctx.MerchantID(ctx), ctx.Param("id"))
	if err != nil {
		responses.Error(ctx, http.StatusNotFound, err)
		return
	}
	ctx.JSON(http.StatusOK, item)
}
