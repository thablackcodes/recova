package profilehttp

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"recova/internal/api/responses"
	"recova/internal/application/profile"
	"recova/internal/application/profile/dtos"
	"recova/internal/shared/authctx"
)

type Handler struct{ service *profile.Service }

func NewHandler(service *profile.Service) *Handler { return &Handler{service: service} }

func (h *Handler) Get(ctx *gin.Context) {
	v, err := h.service.Get(ctx, authctx.MerchantID(ctx))
	if err != nil {
		responses.Error(ctx, http.StatusInternalServerError, err)
		return
	}
	ctx.JSON(http.StatusOK, v)
}

func (h *Handler) Update(ctx *gin.Context) {
	var req dtos.UpdateProfileRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		responses.Error(ctx, http.StatusBadRequest, responses.ValidationErrorToJSON(err))
		return
	}
	v, err := h.service.Update(ctx, authctx.MerchantID(ctx), req)
	if err != nil {
		responses.Error(ctx, http.StatusBadRequest, err)
		return
	}
	ctx.JSON(http.StatusOK, v)
}
