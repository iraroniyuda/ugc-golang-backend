package middlewares

import (
	"net/http"

	"go-backend/config"
	"go-backend/models"

	"github.com/gin-gonic/gin"
)

func CheckSuspended() gin.HandlerFunc {
	return func(c *gin.Context) {
		v, ok := c.Get("uid")
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Unauthorized"})
			return
		}

		uid := uint(0)
		switch x := v.(type) {
		case uint:
			uid = x
		case int:
			uid = uint(x)
		case int64:
			uid = uint(x)
		case float64:
			uid = uint(x)
		default:
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Invalid uid"})
			return
		}

		var u models.User
		if err := config.DB.WithContext(c).Select(`"id","isSuspended"`).First(&u, uid).Error; err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Unauthorized"})
			return
		}
		if u.IsSuspended {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"success": false, "message": "Account suspended"})
			return
		}
		c.Next()
	}
}
