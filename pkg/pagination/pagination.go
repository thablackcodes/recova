package pagination

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetPagination(ctx *gin.Context) (page, limit, offset int) {
	pageStr := ctx.DefaultQuery("page", "1")
	limitStr := ctx.DefaultQuery("limit", "50")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page <= 0 {
		page = 1
	}

	limit, err = strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 20
	}

	offset = (page - 1) * limit
	return page, limit, offset
}

func Paginate[T any](items []T, limit int) ([]T, bool) {
	hasMore := false
	if len(items) > limit {
		hasMore = true
		items = items[:limit]
	}
	return items, hasMore
}

func RespondWithPagination[T any](ctx *gin.Context, items []T, page, limit int, message, key string) {
	paginatedItems, hasMore := Paginate(items, limit)
	ctx.JSON(http.StatusOK, gin.H{
		"status":  true,
		"message": message,
		"data": gin.H{
			key:        paginatedItems,
			"page":     page,
			"limit":    limit,
			"has_more": hasMore,
		},
	})
}

func Respond[T any](ctx *gin.Context, items []T, page, limit int) {
	paginatedItems, hasMore := Paginate(items, limit)
	ctx.JSON(http.StatusOK, gin.H{
		"data":     paginatedItems,
		"page":     page,
		"limit":    limit,
		"has_more": hasMore,
	})
}
