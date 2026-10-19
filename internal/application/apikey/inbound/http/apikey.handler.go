package apikeyhttp

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"recova/internal/api/responses"
	"recova/internal/application/apikey"
	"recova/internal/application/apikey/dtos"
	"recova/internal/shared/authctx"
	"recova/pkg/pagination"
)

type Handler struct{ service apikey.APIKeyService }

func NewHandler(s apikey.APIKeyService) *Handler { return &Handler{service: s} }

func (h *Handler) Create(ctx *gin.Context) {
	var req dtos.CreateRequest
	_ = ctx.ShouldBindJSON(&req)
	out, err := h.service.Create(ctx, authctx.MerchantID(ctx), req)
	if err != nil {
		responses.Error(ctx, http.StatusBadRequest, err.Error())
		return
	}
	ctx.JSON(http.StatusCreated, out)
}

func (h *Handler) List(ctx *gin.Context) {
	page, limit, offset := pagination.GetPagination(ctx)
	keys, err := h.service.List(ctx, authctx.MerchantID(ctx))
	if err != nil {
		responses.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	if offset >= len(keys) {
		keys = nil
	} else {
		keys = keys[offset:]
	}
	pagination.Respond(ctx, keys, page, limit)
}

func (h *Handler) Revoke(ctx *gin.Context) {
	key, err := h.service.Revoke(ctx, authctx.MerchantID(ctx), ctx.Param("id"))
	if err != nil {
		responses.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	if key == nil {
		responses.Error(ctx, http.StatusNotFound, "api key not found")
		return
	}
	ctx.JSON(http.StatusOK, key)
}
