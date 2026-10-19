package analyticshttp

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"recova/internal/api/responses"
	"recova/internal/application/analytics"
	"recova/internal/application/analytics/dtos"
	"recova/internal/shared/authctx"
)

type Handler struct{ service analytics.AnalyticsService }

func NewHandler(s analytics.AnalyticsService) *Handler { return &Handler{service: s} }

func (h *Handler) Overview(ctx *gin.Context) {
	minutes, _ := strconv.Atoi(ctx.DefaultQuery("minutes", "10080"))
	days, _ := strconv.Atoi(ctx.DefaultQuery("days", "14"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	out, err := h.service.Overview(ctx, authctx.MerchantID(ctx), dtos.Params{
		Minutes: minutes, Days: days, Limit: limit,
	})
	if err != nil {
		responses.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"data": out})
}
