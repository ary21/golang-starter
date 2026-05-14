package domain

import (
    "context"
    "time"

    "github.com/google/uuid"
)

// LoginInput untuk endpoint POST /auth/login
type LoginInput struct {
    Email    string `json:"email"    validate:"required,email"`
    Password string `json:"password" validate:"required"`
}

// TokenPair berisi access & refresh token
type TokenPair struct {
    AccessToken  string    `json:"access_token"`
    RefreshToken string    `json:"refresh_token"`
    ExpiresAt    time.Time `json:"expires_at"`
}

// Claims adalah data yang tersimpan di dalam JWT
type Claims struct {
    UserID uuid.UUID `json:"user_id"`
    Email  string    `json:"email"`
    Role   Role      `json:"role"`
}

// RefreshTokenInput untuk endpoint POST /auth/refresh
type RefreshTokenInput struct {
    RefreshToken string `json:"refresh_token" validate:"required"`
}

// AuthService kontrak untuk authentication
type AuthService interface {
    Login(ctx context.Context, input LoginInput) (*TokenPair, error)
    Refresh(ctx context.Context, refreshToken string) (*TokenPair, error)
    Logout(ctx context.Context, userID uuid.UUID) error
    ValidateToken(token string) (*Claims, error)
}
