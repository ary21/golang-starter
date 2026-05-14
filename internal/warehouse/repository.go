package warehouse

import (
	"github.com/ary21/golang-starter/internal/utils"
	"gorm.io/gorm"
)

type Repository interface {
	Create(w *Warehouse) error
	FindAll(p *utils.Pagination, search string, status string) (*utils.Pagination, error)
	FindByID(id uint) (*Warehouse, error)
	FindByCode(code string) (*Warehouse, error)
	Update(w *Warehouse) error
	Delete(id uint) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db}
}

func (r *repository) Create(w *Warehouse) error {
	return r.db.Create(w).Error
}

func (r *repository) FindAll(p *utils.Pagination, search string, status string) (*utils.Pagination, error) {
	var warehouses []Warehouse
	var totalRows int64

	query := r.db.Model(&Warehouse{})

	if search != "" {
		query = query.Where("name ILIKE ? OR code ILIKE ? OR city ILIKE ?", "%"+search+"%", "%"+search+"%", "%"+search+"%")
	}

	if status != "" {
		query = query.Where("status = ?", status)
	}

	err := query.Count(&totalRows).Error
	if err != nil {
		return nil, err
	}

	p.TotalRows = totalRows
	p.SetTotalPages()

	err = query.Offset(p.GetOffset()).Limit(p.GetLimit()).Order("created_at DESC").Find(&warehouses).Error
	if err != nil {
		return nil, err
	}

	p.Rows = warehouses
	return p, nil
}

func (r *repository) FindByID(id uint) (*Warehouse, error) {
	var w Warehouse
	err := r.db.First(&w, id).Error
	return &w, err
}

func (r *repository) FindByCode(code string) (*Warehouse, error) {
	var w Warehouse
	err := r.db.Where("code = ?", code).First(&w).Error
	return &w, err
}

func (r *repository) Update(w *Warehouse) error {
	return r.db.Save(w).Error
}

func (r *repository) Delete(id uint) error {
	return r.db.Delete(&Warehouse{}, id).Error
}
