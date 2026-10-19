package incidentshttp

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"

	"recova/internal/api/responses"
	"recova/internal/application/incidents"
	"recova/internal/application/incidents/dtos"
	"recova/internal/shared/authctx"
	"recova/pkg/pagination"
)

type Handler struct{ service incidents.IncidentService }

func NewHandler(s incidents.IncidentService) *Handler { return &Handler{service: s} }

func (h *Handler) List(ctx *gin.Context) {
	currentUser := authctx.ReqAuthUser(ctx)
	page, limit, offset := pagination.GetPagination(ctx)
	items, err := h.service.List(ctx, currentUser.ID, dtos.ListFilter{
		Status: ctx.Query("status"), Kind: ctx.Query("kind"), Severity: ctx.Query("severity"),
		Limit: limit + 1, Offset: offset,
	})
	if err != nil {
		responses.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	pagination.Respond(ctx, items, page, limit)
}

func (h *Handler) Summary(ctx *gin.Context) {
	currentUser := authctx.ReqAuthUser(ctx)
	counts, err := h.service.Counts(ctx, currentUser.ID)
	if err != nil {
		responses.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"data": counts})
}

func (h *Handler) Get(ctx *gin.Context) {
	currentUser := authctx.ReqAuthUser(ctx)
	item, err := h.service.Get(ctx, currentUser.ID, ctx.Param("id"))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			responses.Error(ctx, http.StatusNotFound, "incident not found")
			return
		}
		responses.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	ctx.JSON(http.StatusOK, item)
}

func (h *Handler) Acknowledge(ctx *gin.Context) {
	currentUser := authctx.ReqAuthUser(ctx)
	item, err := h.service.Acknowledge(ctx, currentUser.ID, ctx.Param("id"), currentUser.ID)
	if err != nil {
		responses.Error(ctx, http.StatusBadRequest, err.Error())
		return
	}
	ctx.JSON(http.StatusOK, item)
}

func (h *Handler) Resolve(ctx *gin.Context) {
	currentUser := authctx.ReqAuthUser(ctx)
	var req dtos.ResolveRequest
	_ = ctx.ShouldBindJSON(&req)
	item, err := h.service.Resolve(ctx, currentUser.ID, ctx.Param("id"), currentUser.ID, req.Note)
	if err != nil {
		responses.Error(ctx, http.StatusBadRequest, err.Error())
		return
	}
	ctx.JSON(http.StatusOK, item)
}

func (h *Handler) Config(ctx *gin.Context) {
	currentUser := authctx.ReqAuthUser(ctx)
	cfg, err := h.service.Config(ctx, currentUser.ID)
	if err != nil {
		responses.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}
	ctx.JSON(http.StatusOK, cfg)
}

func (h *Handler) SaveConfig(ctx *gin.Context) {
	currentUser := authctx.ReqAuthUser(ctx)
	var req dtos.SaveAlertRulesRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		responses.Error(ctx, http.StatusBadRequest, responses.ValidationErrorToJSON(err))
		return
	}
	cfg, err := h.service.SaveConfig(ctx, currentUser.ID, req)
	if err != nil {
		responses.Error(ctx, http.StatusBadRequest, err.Error())
		return
	}
	ctx.JSON(http.StatusOK, cfg)
}
