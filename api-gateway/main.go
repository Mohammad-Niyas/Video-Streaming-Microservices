package main

import (
    "log"
    "os"

    "github.com/niyas/api-gateway/config"
    "github.com/niyas/api-gateway/controllers"
    "github.com/niyas/api-gateway/routes"

    "github.com/gin-gonic/gin"
    "github.com/joho/godotenv"
)

func main() {
    // Step 1: Load .env
    if err := godotenv.Load(); err != nil {
        log.Println("⚠️  No .env file found")
    }

    // Step 2: Connect to gRPC services (auth + video)
    config.ConnectGRPC()
    defer config.AuthConn.Close()
    defer config.VideoConn.Close()

    // Step 3: Create controllers
    authCtrl  := controllers.NewAuthController(config.AuthConn)
    videoCtrl := controllers.NewVideoController(config.VideoConn)

    // Step 4: Setup Gin
    r := gin.Default()

    // Step 5: Register all routes
    routes.SetupRoutes(r, authCtrl, videoCtrl)

    // Step 6: Start HTTP server
    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }

    log.Println("🌐 API Gateway running on :" + port)
    if err := r.Run(":" + port); err != nil {
        log.Fatalf("❌ Server error: %v", err)
    }
}