package warehouse

import (
	"errors"

	"github.com/ary21/golang-starter/internal/utils"
	"gorm.io/gorm"
)

type Service interface {
	Create(req CreateWarehouseRequest) (*WarehouseResponse, error)
	FindAll(p utils.Pagination, search string, status string) (*utils.Pagination, error)
	FindByID(id uint) (*WarehouseResponse, error)
	Update(id uint, req UpdateWarehouseRequest) (*WarehouseResponse, error)
	Delete(id uint) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo}
}

func (s *service) Create(req CreateWarehouseRequest) (*WarehouseResponse, error) {
	_, err := s.repo.FindByCode(req.Code)
	if err == nil {
		return nil, errors.New("warehouse code already exists")
	}

	w := &Warehouse{
		Code:     req.Code,
		Name:     req.Name,
		Address:  req.Address,
		City:     req.City,
		Province: req.Province,
		Status:   req.Status,
	}

	if err := s.repo.Create(w); err != nil {
		return nil, err
	}

	res := ToWarehouseResponse(w)
	return &res, nil
}

func (s *service) FindAll(p utils.Pagination, search string, status string) (*utils.Pagination, error) {
	res, err := s.repo.FindAll(&p, search, status)
	if err != nil {
		return nil, err
	}

	warehouses := res.Rows.([]Warehouse)
	res.Rows = ToWarehouseListResponse(warehouses)
	return res, nil
}

func (s *service) FindByID(id uint) (*WarehouseResponse, error) {
	w, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("warehouse not found")
		}
		return nil, err
	}

	res := ToWarehouseResponse(w)
	return &res, nil
}

func (s *service) Update(id uint, req UpdateWarehouseRequest) (*WarehouseResponse, error) {
	w, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("warehouse not found")
		}
		return nil, err
	}

	if req.Code != "" && req.Code != w.Code {
		_, err := s.repo.FindByCode(req.Code)
		if err == nil {
			return nil, errors.New("warehouse code already exists")
		}
		w.Code = req.Code
	}

	if req.Name != "" {
		w.Name = req.Name
	}
	if req.Address != "" {
		w.Address = req.Address
	}
	if req.City != "" {
		w.City = req.City
	}
	if req.Province != "" {
		w.Province = req.Province
	}
	if req.Status != "" {
		w.Status = req.Status
	}

	if err := s.repo.Update(w); err != nil {
		return nil, err
	}

	res := ToWarehouseResponse(w)
	return &res, nil
}

func (s *service) Delete(id uint) error {
	_, err := s.repo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("warehouse not found")
		}
		return err
	}

	return s.repo.Delete(id)
}
