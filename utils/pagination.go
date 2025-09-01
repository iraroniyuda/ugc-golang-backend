package utils

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetPageLimit(c *gin.Context, defPage, defLimit int) (int, int) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", strconv.Itoa(defPage)))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", strconv.Itoa(defLimit)))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 200 {
		limit = defLimit
	}
	return page, limit
}
