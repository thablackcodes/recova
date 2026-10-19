package authctx

import (
	"github.com/gin-gonic/gin"

	"recova/internal/domain/merchant"
)

func SetAuthUser(ctx *gin.Context, user *merchant.Merchant) {
	ctx.Set("currentUser", user)
}

func ReqAuthUser(ctx *gin.Context) *merchant.Merchant {
	return ctx.MustGet("currentUser").(*merchant.Merchant)
}

func MerchantID(ctx *gin.Context) string {
	user := ReqAuthUser(ctx)
	if user == nil {
		return ""
	}
	return user.ID
}
