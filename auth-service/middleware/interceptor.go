package middleware

import (
	"context"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type contextKey string

const UserIDKey contextKey = "user_id"

var publicMethods = map[string]bool{
	"/auth.AuthService/Register":      true,
	"/auth.AuthService/Login":         true,
	"/auth.AuthService/ValidateToken": true,
}

func JWTInterceptor(
	ctx context.Context,
	req interface{},
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (interface{}, error) {

	if publicMethods[info.FullMethod] {
		return handler(ctx, req)
	}

	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "missing metadata")
	}

	// Get the "authorization" header value
	authHeaders := md.Get("authorization")
	if len(authHeaders) == 0 {
		return nil, status.Error(codes.Unauthenticated, "missing authorization header")
	}

	// Header format expected: "Bearer <token>"
	tokenStr := strings.TrimPrefix(authHeaders[0], "Bearer ")
	if tokenStr == authHeaders[0] {
		return nil, status.Error(codes.Unauthenticated, "invalid authorization format, expected: Bearer <token>")
	}

	// Validate the JWT token
	userID, err := ValidateJWT(tokenStr)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "invalid or expired token")
	}

	// Inject user_id into context so downstream handlers can access it
	ctx = context.WithValue(ctx, UserIDKey, userID)

	// Continue to the actual gRPC handler
	return handler(ctx, req)
}
