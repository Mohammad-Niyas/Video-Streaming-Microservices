package main

import (
	"log"
	"net"

	"github.com/niyas/video-service/config"
	"github.com/niyas/video-service/controllers"
	"github.com/niyas/video-service/models"
	pb "github.com/niyas/video-service/pkg/pb/proto"
	"github.com/niyas/video-service/repository"

	"github.com/joho/godotenv"
	"google.golang.org/grpc"
)

func main() {
	// Step 1: Load .env
	if err := godotenv.Load(); err != nil {
		log.Println("⚠️  No .env file found")
	}

	// Step 2: Connect to PostgreSQL
	config.ConnectDB()

	// Step 3: AutoMigrate — creates the videos table automatically
	err := config.DB.AutoMigrate(&models.Video{})
	if err != nil {
		log.Fatalf("❌ AutoMigrate failed: %v", err)
	}
	log.Println("✅ Database migration complete!")

	// Step 4: Create repository
	videoRepo := repository.NewVideoRepository(config.DB)

	// Step 5: Create controller
	videoController := controllers.NewVideoController(videoRepo)

	// Step 6: TCP listener on port 50052
	listener, err := net.Listen("tcp", ":50052")
	if err != nil {
		log.Fatalf("❌ Failed to listen on :50052: %v", err)
	}

	// Step 7: Create gRPC server
	grpcServer := grpc.NewServer()

	// Step 8: Register VideoController
	pb.RegisterVideoServiceServer(grpcServer, videoController)

	log.Println("🚀 Video Service running on :50052")

	// Step 9: Start serving
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatalf("❌ gRPC server error: %v", err)
	}
}
