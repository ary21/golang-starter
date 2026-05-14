package user

import (
	"errors"

	"github.com/ary21/golang-starter/internal/utils"
	"gorm.io/gorm"
)

type Service interface {
	Create(req CreateUserRequest) (*UserResponse, error)
	FindAll(p utils.Pagination, search string, role string, status string) (*utils.Pagination, error)
	FindByID(id uint) (*UserResponse, error)
	Update(id uint, req UpdateUserRequest) (*UserResponse, error)
	Delete(id uint) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo}
}

func (s *service) Create(req CreateUserRequest) (*UserResponse, error) {
	// Check if email already exists
	_, err := s.repo.FindByEmail(req.Email)
	if err == nil {
		return nil, errors.New("email already registered")
	}

	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	u := &User{
		Name:     req.Name,
		Email:    req.Email,
		Password: hashedPassword,
		Role:     req.Role,
		Status:   req.Status,
	}

	if err := s.repo.Create(u); err != nil {
		return nil, err
	}

	res := ToUserResponse(u)
	return &res, nil
}

func (s *service) FindAll(p utils.Pagination, search string, role string, status string) (*utils.Pagination, error) {
	res, err := s.repo.FindAll(&p, search, role, status)
	if err != nil {
		return nil, err
	}

	users := res.Rows.([]User)
	res.Rows = ToUserListResponse(users)
	return res, nil
}

func (s *service) FindByID(id uint) (*UserResponse, error) {
	u, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	res := ToUserResponse(u)
	return &res, nil
}

func (s *service) Update(id uint, req UpdateUserRequest) (*UserResponse, error) {
	u, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	if req.Name != "" {
		u.Name = req.Name
	}
	if req.Email != "" && req.Email != u.Email {
		// Check if new email already exists
		_, err := s.repo.FindByEmail(req.Email)
		if err == nil {
			return nil, errors.New("email already registered")
		}
		u.Email = req.Email
	}
	if req.Password != "" {
		hashedPassword, err := utils.HashPassword(req.Password)
		if err != nil {
			return nil, err
		}
		u.Password = hashedPassword
	}
	if req.Role != "" {
		u.Role = req.Role
	}
	if req.Status != "" {
		u.Status = req.Status
	}

	if err := s.repo.Update(u); err != nil {
		return nil, err
	}

	res := ToUserResponse(u)
	return &res, nil
}

func (s *service) Delete(id uint) error {
	u, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("user not found")
		}
		return err
	}

	if u.Role == RoleSuperAdmin {
		return errors.New("cannot delete super admin")
	}

	return s.repo.Delete(id)
}
