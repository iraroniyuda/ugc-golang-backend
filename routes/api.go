package routes

import (
	"github.com/gin-gonic/gin"

	"go-backend/controllers"
	"go-backend/middlewares"
)

// mountAPIRoutes mendaftarkan semua route API di bawah base group (mis. /api atau /api/v1)
func mountAPIRoutes(g *gin.RouterGroup) {
	// ========== AUTH ==========
	auth := g.Group("/auth")
	{
		auth.POST("/register", controllers.Register)
		auth.POST("/login", controllers.Login)
		auth.POST("/refresh", controllers.Refresh)
		auth.POST("/logout", controllers.Logout)

	}

	// ========== USER (protected) ==========
	user := g.Group("/user")
	user.Use(middlewares.Auth(), middlewares.CheckSuspended())
	{
		user.GET("/me", controllers.GetMe)
		user.PATCH("/password", controllers.ChangePassword)
		user.PATCH("/profile", controllers.UpdateProfile)
	}

	ub := g.Group("/user/balance")
	ub.Use(middlewares.Auth(), middlewares.CheckSuspended())
	{
		ub.GET("", controllers.GetMyBalance)
	}

	// ======== ADMIN =========
	admin := g.Group("/admin")
	admin.Use(middlewares.Auth(), middlewares.RequireRole("admin"))
	{
		admin.GET("/users", controllers.AdminListUsers)
		admin.PATCH("/users/:id/suspend", controllers.AdminSetSuspend)
	}

}

func RegisterRoutes(r *gin.Engine) {
	// Root info (biar "/" gak 404)
	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"name":    "UGC Go API",
			"version": "v0.1.0",
			"health":  "/health",
			"docs":    "/api-docs",
		})
	})

	// Health di luar /api (untuk ping cepat)
	r.GET("/health", func(c *gin.Context) { c.JSON(200, gin.H{"ok": true}) })

	// Alias health di dalam /api agar terdokumentasi di Swagger
	// @Summary Healthcheck
	// @Tags Misc
	// @Success 200 {object} map[string]any
	// @Router /health [get]
	r.GET("/api/health", func(c *gin.Context) { c.JSON(200, gin.H{"ok": true}) })

	// ====== Mount tanpa versi (backward compatible) ======
	api := r.Group("/api")
	mountAPIRoutes(api)

	// ====== Mount versi v1 (alias baru) ======
	apiV1 := r.Group("/api/v1")
	mountAPIRoutes(apiV1)

	// Fallback 404 JSON
	r.NoRoute(func(c *gin.Context) {
		c.JSON(404, gin.H{"success": false, "message": "Not found"})
	})
}
