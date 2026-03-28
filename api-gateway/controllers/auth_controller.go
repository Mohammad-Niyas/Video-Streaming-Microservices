package controllers

import (
    "context"
    "net/http"

    authpb "github.com/niyas/api-gateway/pkg/pb/auth"

    "github.com/gin-gonic/gin"
    "google.golang.org/grpc"
)

type AuthController struct {
    client authpb.AuthServiceClient
}

func NewAuthController(conn *grpc.ClientConn) *AuthController {
    return &AuthController{
        client: authpb.NewAuthServiceClient(conn),
    }
}

// POST /auth/register
func (ac *AuthController) Register(c *gin.Context) {
    var req struct {
        Email    string `json:"email"`
        Password string `json:"password"`
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
        return
    }

    // Call auth-service via gRPC
    resp, err := ac.client.Register(context.Background(), &authpb.RegisterRequest{
        Email:    req.Email,
        Password: req.Password,
    })
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{"token": resp.Token})
}

// POST /auth/login
func (ac *AuthController) Login(c *gin.Context) {
    var req struct {
        Email    string `json:"email"`
        Password string `json:"password"`
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
        return
    }

    // Call auth-service via gRPC
    resp, err := ac.client.Login(context.Background(), &authpb.LoginRequest{
        Email:    req.Email,
        Password: req.Password,
    })
    if err != nil {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
        return
    }

    c.JSON(http.StatusOK, gin.H{"token": resp.Token})
}