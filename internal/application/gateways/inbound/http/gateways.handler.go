package gatewayshttp

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"recova/internal/api/responses"
	"recova/internal/application/gateways"
	"recova/internal/application/gateways/dtos"
	"recova/internal/shared/authctx"
)

type Handler struct{ service *gateways.Service }

func NewHandler(service *gateways.Service) *Handler { return &Handler{service: service} }

func (h *Handler) List(ctx *gin.Context) {
	items, err := h.service.List(ctx, authctx.MerchantID(ctx))
	if err != nil {
		responses.Error(ctx, http.StatusInternalServerError, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *Handler) Connect(ctx *gin.Context) {
	var req dtos.ConnectGatewayRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		responses.Error(ctx, http.StatusBadRequest, responses.ValidationErrorToJSON(err))
		return
	}
	item, err := h.service.Connect(ctx, authctx.MerchantID(ctx), req)
	if err != nil {
		responses.Error(ctx, http.StatusBadRequest, err)
		return
	}
	ctx.JSON(http.StatusOK, item)
}

func (h *Handler) Remove(ctx *gin.Context) {
	if err := h.service.Remove(ctx, authctx.MerchantID(ctx), ctx.Param("provider")); err != nil {
		responses.Error(ctx, http.StatusBadRequest, err)
		return
	}
	ctx.Status(http.StatusNoContent)
}

func (h *Handler) Rotate(ctx *gin.Context) {
	item, err := h.service.Rotate(ctx, authctx.MerchantID(ctx), ctx.Param("provider"))
	if err != nil {
		responses.Error(ctx, http.StatusBadRequest, err)
		return
	}
	ctx.JSON(http.StatusOK, item)
}
