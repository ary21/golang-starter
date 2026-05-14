package customer

import (
	"errors"

	"github.com/ary21/golang-starter/internal/utils"
	"gorm.io/gorm"
)

type Service interface {
	Create(req CreateCustomerRequest) (*CustomerResponse, error)
	FindAll(p utils.Pagination, search string, status string) (*utils.Pagination, error)
	FindByID(id uint) (*CustomerResponse, error)
	Update(id uint, req UpdateCustomerRequest) (*CustomerResponse, error)
	Delete(id uint) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo}
}

func (s *service) Create(req CreateCustomerRequest) (*CustomerResponse, error) {
	_, err := s.repo.FindByCode(req.Code)
	if err == nil {
		return nil, errors.New("customer code already exists")
	}

	c := &Customer{
		Code:     req.Code,
		Name:     req.Name,
		Email:    req.Email,
		Phone:    req.Phone,
		Address:  req.Address,
		City:     req.City,
		Province: req.Province,
		Status:   req.Status,
	}

	if err := s.repo.Create(c); err != nil {
		return nil, err
	}

	res := ToCustomerResponse(c)
	return &res, nil
}

func (s *service) FindAll(p utils.Pagination, search string, status string) (*utils.Pagination, error) {
	res, err := s.repo.FindAll(&p, search, status)
	if err != nil {
		return nil, err
	}

	customers := res.Rows.([]Customer)
	res.Rows = ToCustomerListResponse(customers)
	return res, nil
}

func (s *service) FindByID(id uint) (*CustomerResponse, error) {
	c, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("customer not found")
		}
		return nil, err
	}

	res := ToCustomerResponse(c)
	return &res, nil
}

func (s *service) Update(id uint, req UpdateCustomerRequest) (*CustomerResponse, error) {
	c, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("customer not found")
		}
		return nil, err
	}

	if req.Code != "" && req.Code != c.Code {
		_, err := s.repo.FindByCode(req.Code)
		if err == nil {
			return nil, errors.New("customer code already exists")
		}
		c.Code = req.Code
	}

	if req.Name != "" {
		c.Name = req.Name
	}
	if req.Email != "" {
		c.Email = req.Email
	}
	if req.Phone != "" {
		c.Phone = req.Phone
	}
	if req.Address != "" {
		c.Address = req.Address
	}
	if req.City != "" {
		c.City = req.City
	}
	if req.Province != "" {
		c.Province = req.Province
	}
	if req.Status != "" {
		c.Status = req.Status
	}

	if err := s.repo.Update(c); err != nil {
		return nil, err
	}

	res := ToCustomerResponse(c)
	return &res, nil
}

func (s *service) Delete(id uint) error {
	_, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("customer not found")
		}
		return err
	}

	return s.repo.Delete(id)
}
