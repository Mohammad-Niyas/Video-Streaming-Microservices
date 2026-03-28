package config

import (
    "log"
    "os"

    "google.golang.org/grpc"
    "google.golang.org/grpc/credentials/insecure"
)

var (
    AuthConn  *grpc.ClientConn
    VideoConn *grpc.ClientConn
)

func ConnectGRPC() {
    authAddr  := os.Getenv("AUTH_SERVICE")   // localhost:50051
    videoAddr := os.Getenv("VIDEO_SERVICE")  // localhost:50052

    var err error

    // Connect to Auth Service
    AuthConn, err = grpc.NewClient(authAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
    if err != nil {
        log.Fatalf("❌ Failed to connect to auth-service: %v", err)
    }
    log.Println("✅ Connected to Auth Service at", authAddr)

    // Connect to Video Service
    VideoConn, err = grpc.NewClient(videoAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
    if err != nil {
        log.Fatalf("❌ Failed to connect to video-service: %v", err)
    }
    log.Println("✅ Connected to Video Service at", videoAddr)
}