package main

import (
    "log"

    "github.com/niyas/streaming-service/config"
    "github.com/niyas/streaming-service/controllers"

    "github.com/gin-gonic/gin"
    "github.com/joho/godotenv"
)

func main() {
    // Step 1: Load .env
    if err := godotenv.Load(); err != nil {
        log.Println("⚠️  No .env file found")
    }

    // Step 2: Load config
    cfg := config.LoadConfig()

    // Step 3: Create stream controller
    streamCtrl := controllers.NewStreamController(cfg.HLSStorage)

    // Step 4: Setup Gin router
    r := gin.Default()

    // Step 5: Register routes
    r.GET("/health", streamCtrl.HealthCheck)
    r.GET("/stream/:video_id/index.m3u8", streamCtrl.ServePlaylist)
    r.GET("/stream/:video_id/:segment", streamCtrl.ServeSegment)

    // Step 6: Start HTTP server
    log.Println("📡 Streaming Service running on :" + cfg.Port)
    if err := r.Run(":" + cfg.Port); err != nil {
        log.Fatalf("❌ Server error: %v", err)
    }
}