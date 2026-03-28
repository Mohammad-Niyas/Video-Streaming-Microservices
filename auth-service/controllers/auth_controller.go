package controllers

import (
	"context"
	"errors"
	"fmt"
	"log"

	"auth-service/middleware"
	pb "auth-service/pkg/pb/proto"
	"auth-service/repository"
	"auth-service/service"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type AuthController struct {
	pb.UnimplementedAuthServiceServer
	userRepo *repository.UserRepository
}

func NewAuthController(userRepo *repository.UserRepository) *AuthController {
	return &AuthController{userRepo: userRepo}
}

// Register — creates a new user, returns JWT
func (c *AuthController) Register(ctx context.Context, req *pb.RegisterRequest) (*pb.AuthResponse, error) {
	// Check if email already exists
	_, err := c.userRepo.FindByEmail(req.Email)
	if err == nil {
		return nil, status.Error(codes.AlreadyExists, "email already registered")
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		log.Printf("❌ FindByEmail error: %v", err)
		return nil, status.Error(codes.Internal, "database error: "+err.Error())
	}

	// Hash password (bcrypt — from service layer)
	hash, err := service.HashPassword(req.Password)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to hash password")
	}

	// Save user to DB
	user, err := c.userRepo.CreateUser(req.Email, hash)
	if err != nil {
		log.Printf("❌ CreateUser error: %v", err)
		return nil, status.Error(codes.Internal, "failed to create user: "+err.Error())
	}

	// Generate JWT — convert uint ID to string
	token, err := middleware.GenerateJWT(fmt.Sprintf("%d", user.ID))
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to generate token")
	}

	return &pb.AuthResponse{Token: token}, nil
}

// Login — validates credentials, returns JWT
func (c *AuthController) Login(ctx context.Context, req *pb.LoginRequest) (*pb.AuthResponse, error) {
	user, err := c.userRepo.FindByEmail(req.Email)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, status.Error(codes.NotFound, "user not found")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, "database error")
	}

	if !service.CheckPassword(req.Password, user.PasswordHash) {
		return nil, status.Error(codes.Unauthenticated, "invalid password")
	}

	// Generate JWT — convert uint ID to string
	token, err := middleware.GenerateJWT(fmt.Sprintf("%d", user.ID))
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to generate token")
	}

	return &pb.AuthResponse{Token: token}, nil
}

// ValidateToken — validates a JWT, returns user_id
func (c *AuthController) ValidateToken(ctx context.Context, req *pb.ValidateRequest) (*pb.ValidateResponse, error) {
	userID, err := middleware.ValidateJWT(req.Token)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "invalid or expired token")
	}
	return &pb.ValidateResponse{UserId: userID}, nil
}
