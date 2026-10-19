package authhttp

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"recova/internal/api/responses"
	"recova/internal/application/auth"
	"recova/internal/application/auth/dtos"
	"recova/internal/shared/authctx"
)

type Handler struct{ service auth.AuthService }

func NewHandler(service auth.AuthService) *Handler { return &Handler{service: service} }
func (h *Handler) bind(ctx *gin.Context, v any) bool {
	if err := ctx.ShouldBindJSON(v); err != nil {
		responses.Error(ctx, http.StatusBadRequest, responses.ValidationErrorToJSON(err))
		return false
	}
	if validator, ok := v.(interface{ Validate() error }); ok {
		if err := validator.Validate(); err != nil {
			responses.Error(ctx, http.StatusBadRequest, err.Error())
			return false
		}
	}
	return true
}
func (h *Handler) SignUp(ctx *gin.Context) {
	var r dtos.SignUpRequest
	if !h.bind(ctx, &r) {
		return
	}
	v, e := h.service.SignUp(ctx, r)
	if e != nil {
		responses.Error(ctx, 400, e)
		return
	}
	ctx.JSON(201, v)
}
func (h *Handler) Verify(ctx *gin.Context) {
	var r dtos.VerifyAccountRequest
	if !h.bind(ctx, &r) {
		return
	}
	v, e := h.service.VerifyAccount(ctx, r, ctx.ClientIP(), requestHeaders(ctx))
	if e != nil {
		responses.Error(ctx, 400, e)
		return
	}
	ctx.JSON(200, v)
}
func (h *Handler) Login(ctx *gin.Context) {
	var r dtos.LoginRequest
	if !h.bind(ctx, &r) {
		return
	}
	v, e := h.service.Login(ctx, r, ctx.ClientIP(), requestHeaders(ctx))
	if e != nil {
		responses.Error(ctx, 401, e)
		return
	}
	ctx.JSON(200, v)
}

func requestHeaders(ctx *gin.Context) map[string]any {
	out := make(map[string]any, len(ctx.Request.Header))
	for key, values := range ctx.Request.Header {
		out[key] = values
	}
	return out
}
func (h *Handler) Resend(ctx *gin.Context) {
	var r dtos.ResendOTPRequest
	if !h.bind(ctx, &r) {
		return
	}
	v, e := h.service.ResendOTP(ctx, r)
	if e != nil {
		responses.Error(ctx, 400, e)
		return
	}
	ctx.JSON(200, v)
}
func (h *Handler) Forgot(ctx *gin.Context) {
	var r dtos.ForgotPasswordRequest
	if !h.bind(ctx, &r) {
		return
	}
	v, e := h.service.ForgotPassword(ctx, r)
	if e != nil {
		responses.Error(ctx, 400, e)
		return
	}
	ctx.JSON(200, v)
}
func (h *Handler) VerifyForgot(ctx *gin.Context) {
	var r dtos.VerifyPasswordForgotOTPRequest
	if !h.bind(ctx, &r) {
		return
	}
	v, e := h.service.VerifyPasswordForgotOTP(ctx, r)
	if e != nil {
		responses.Error(ctx, 400, e)
		return
	}
	ctx.JSON(200, v)
}
func (h *Handler) Reset(ctx *gin.Context) {
	var r dtos.ResetPasswordRequest
	if !h.bind(ctx, &r) {
		return
	}
	v, e := h.service.ResetPassword(ctx, r)
	if e != nil {
		responses.Error(ctx, 400, e)
		return
	}
	ctx.JSON(200, v)
}
func (h *Handler) Change(ctx *gin.Context) {
	var r dtos.PasswordChangeRequest
	if !h.bind(ctx, &r) {
		return
	}
	v, e := h.service.ChangePassword(ctx, authctx.MerchantID(ctx), r)
	if e != nil {
		responses.Error(ctx, 400, e)
		return
	}
	ctx.JSON(200, v)
}
func (h *Handler) Refresh(ctx *gin.Context) {
	var r dtos.RefreshTokenRequest
	if !h.bind(ctx, &r) {
		return
	}
	v, e := h.service.RefreshToken(ctx, r)
	if e != nil {
		responses.Error(ctx, 401, e)
		return
	}
	ctx.JSON(200, v)
}
func (h *Handler) Logout(ctx *gin.Context) {
	token := strings.TrimPrefix(ctx.GetHeader("Authorization"), "Bearer ")
	if refresh := ctx.GetHeader("X-Refresh-Token"); refresh != "" {
		token = refresh
	}
	if e := h.service.Logout(ctx, token); e != nil {
		responses.Error(ctx, 401, e)
		return
	}
	ctx.JSON(200, dtos.MessageResponse{Message: "Logged out successfully."})
}
