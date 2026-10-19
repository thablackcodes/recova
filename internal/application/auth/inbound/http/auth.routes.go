package authhttp

import (
	"github.com/gin-gonic/gin"

	"recova/internal/adapters/http/middleware"
	"recova/internal/application/auth"
)

type Deps struct {
	Service auth.AuthService
}

func RegisterPublicRoutes(rg *gin.RouterGroup, deps Deps) {
	h := NewHandler(deps.Service)
	authRoutes := rg.Group("/auth")
	{
		authRoutes.POST("/signup", h.SignUp)
		authRoutes.POST("/verify", h.Verify)
		authRoutes.POST("/login", h.Login)
		authRoutes.POST("/resend-otp", h.Resend)
		authRoutes.POST("/forgot-password", h.Forgot)
		authRoutes.POST("/verify-forgot-otp", h.VerifyForgot)
		authRoutes.POST("/reset-password", h.Reset)
		authRoutes.POST("/refresh", h.Refresh)
	}
}

func RegisterMerchantRoutes(rg *gin.RouterGroup, deps Deps) {
	h := NewHandler(deps.Service)
	g := rg.Group("/auth")
	g.Use(middleware.AuthMiddleware)
	{
		g.POST("/change-password", h.Change)
		g.POST("/logout", h.Logout)
	}
}
