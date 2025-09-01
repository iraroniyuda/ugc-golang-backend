package utils

import "github.com/gin-gonic/gin"

func OK(c *gin.Context, data any) {
	c.JSON(200, gin.H{"success": true, "data": data})
}
func OKMsg(c *gin.Context, msg string, data any) {
	c.JSON(200, gin.H{"success": true, "message": msg, "data": data})
}
func BadRequest(c *gin.Context, msg string)   { c.JSON(400, gin.H{"success": false, "message": msg}) }
func Unauthorized(c *gin.Context, msg string) { c.JSON(401, gin.H{"success": false, "message": msg}) }
func Forbidden(c *gin.Context, msg string)    { c.JSON(403, gin.H{"success": false, "message": msg}) }
func ServerError(c *gin.Context, msg string)  { c.JSON(500, gin.H{"success": false, "message": msg}) }
func Paged(c *gin.Context, items any, total, page, limit int) {
	c.JSON(200, gin.H{"success": true, "data": gin.H{
		"items": items, "total": total, "page": page, "limit": limit,
	}})
}
