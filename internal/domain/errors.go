package domain

import "errors"

// Domain errors — sentinel errors untuk error handling yang lebih clean
var (
    ErrNotFound         = errors.New("resource not found")
    ErrAlreadyExists    = errors.New("resource already exists")
    ErrInvalidInput     = errors.New("invalid input")
    ErrUnauthorized     = errors.New("unauthorized")
    ErrForbidden        = errors.New("forbidden")
    ErrInvalidPassword  = errors.New("invalid password")
    ErrInvalidToken     = errors.New("invalid token")
    ErrTokenExpired     = errors.New("token expired")
    ErrUserInactive     = errors.New("user is inactive")
)
