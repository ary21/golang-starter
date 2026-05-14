package auth

import (
	"errors"
	"time"

	"github.com/ary21/golang-starter/configs"
	"github.com/ary21/golang-starter/internal/utils"
)

type Service interface {
	Login(req LoginRequest) (*LoginResponse, error)
	RefreshToken(req RefreshRequest) (string, error)
	GetMe(userID uint) (*UserDTO, error)
}

type service struct {
	repo Repository
	cfg  *configs.Config
}

func NewService(repo Repository, cfg *configs.Config) Service {
	return &service{repo, cfg}
}

func (s *service) Login(req LoginRequest) (*LoginResponse, error) {
	u, err := s.repo.FindByEmail(req.Email)
	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	if !utils.CheckPasswordHash(req.Password, u.Password) {
		return nil, errors.New("invalid email or password")
	}

	accessToken, err := utils.GenerateToken(u.ID, u.Email, u.Role, s.cfg.JWTSecret, 24*time.Hour)
	if err != nil {
		return nil, err
	}

	refreshToken, err := utils.GenerateToken(u.ID, u.Email, u.Role, s.cfg.JWTSecret, 7*24*time.Hour) // simplified secret
	if err != nil {
		return nil, err
	}

	return &LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User: UserDTO{
			ID:    u.ID,
			Name:  u.Name,
			Email: u.Email,
			Role:  u.Role,
		},
	}, nil
}

func (s *service) RefreshToken(req RefreshRequest) (string, error) {
	claims, err := utils.ValidateToken(req.RefreshToken, s.cfg.JWTSecret)
	if err != nil {
		return "", errors.New("invalid refresh token")
	}

	return utils.GenerateToken(claims.UserID, claims.Email, claims.Role, s.cfg.JWTSecret, 24*time.Hour)
}

func (s *service) GetMe(userID uint) (*UserDTO, error) {
	u, err := s.repo.FindByID(userID)
	if err != nil {
		return nil, err
	}

	return &UserDTO{
		ID:    u.ID,
		Name:  u.Name,
		Email: u.Email,
		Role:  u.Role,
	}, nil
}
