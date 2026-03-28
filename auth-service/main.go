package main

import (
	"log"
	"net"

	"auth-service/config"
	"auth-service/controllers"
	"auth-service/middleware"
	"auth-service/models"
	pb "auth-service/pkg/pb/proto"
	"auth-service/repository"

	"github.com/joho/godotenv"
	"google.golang.org/grpc"
)

func main() {
	// Step 1: Load .env file (must be first!)
	if err := godotenv.Load(); err != nil {
		log.Println("⚠️  No .env file found, using system environment variables")
	}

	// Step 2: Connect to PostgreSQL via GORM
	config.ConnectDB()

	// Step 3: AutoMigrate — creates/updates the users table automatically
	err := config.DB.AutoMigrate(&models.User{})
	if err != nil {
		log.Fatalf("❌ AutoMigrate failed: %v", err)
	}
	log.Println("✅ Database migration complete!")

	// Step 3: Create repository (GORM-based)
	userRepo := repository.NewUserRepository(config.DB)

	// Step 4: Create gRPC controller
	authController := controllers.NewAuthController(userRepo)

	// Step 5: Create TCP listener on port 50051
	listener, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("❌ Failed to listen on :50051: %v", err)
	}

	// Step 6: Create gRPC server WITH the JWT interceptor middleware
	// The interceptor runs before every gRPC method call
	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(middleware.JWTInterceptor),
	)

	// Step 7: Register our AuthController
	pb.RegisterAuthServiceServer(grpcServer, authController)

	log.Println("🚀 Auth Service running on :50051")

	// Step 8: Start serving
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatalf("❌ gRPC server error: %v", err)
	}
}
