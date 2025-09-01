package main

// @title UGC Go API
// @version 0.1.0
// @description Backend Go hasil migrasi dari Node.js
// @BasePath /api
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	// Swagger
	_ "go-backend/docs"    // side-effect import hasil "swag init"
	docs "go-backend/docs" // untuk set BasePath/Title di runtime

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"go-backend/config"
	"go-backend/routes"
)

func main() {
	// 1) Load ENV file (.env.local / .env.production)
	envFile := ".env.local"
	if os.Getenv("NODE_ENV") == "production" {
		envFile = ".env.production"
	}
	_ = godotenv.Load(envFile)

	// 2) Set Gin mode otomatis
	if os.Getenv("NODE_ENV") == "production" {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}

	// 3) Ambil PORT
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	// 4) Init DB
	config.InitDB()

	// 5) Init Gin (logger + recovery)
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	// 6) Fix warning trusted proxies
	if err := r.SetTrustedProxies(nil); err != nil {
		log.Fatal("failed to set trusted proxies:", err)
	}

	// 7) CORS dinamis (izinkan origin kosong untuk mobile in-app browsers)
	allowed := map[string]bool{
		"https://universalgamecommunity.com":     true,
		"https://www.universalgamecommunity.com": true,
		"http://localhost:3001":                  true,
	}
	r.Use(cors.New(cors.Config{
		AllowOriginFunc: func(origin string) bool {
			if origin == "" {
				return true
			}
			return allowed[origin]
		},
		AllowMethods:     []string{"GET", "POST", "OPTIONS"},
		AllowHeaders:     []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	// 8) Static folder
	r.Static("/images", "./public")

	// 9) Routes (API)
	routes.RegisterRoutes(r)

	// 9.5) Set info Swagger di runtime (opsional, tapi rapi)
	docs.SwaggerInfo.BasePath = "/api"
	docs.SwaggerInfo.Title = "UGC Go API"
	docs.SwaggerInfo.Version = "0.1.0"

	// 10) Swagger UI
	// (Kalau ingin hanya di non-production, bungkus dengan if os.Getenv("NODE_ENV") != "production")
	r.GET("/api-docs/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// 11) Graceful shutdown
	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      r,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  90 * time.Second,
	}

	go func() {
		fmt.Println("🚀 Server running on port", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("❌ Failed to start server: %v", err)
		}
	}()

	// Tangkap Ctrl+C / SIGTERM
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit
	fmt.Println("\n⏳ Shutting down gracefully...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("❌ Server forced to shutdown: %v", err)
	}

	fmt.Println("✅ Server stopped.")
}
