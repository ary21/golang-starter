package customer

import (
	"github.com/ary21/golang-starter/internal/utils"
	"gorm.io/gorm"
)

type Repository interface {
	Create(c *Customer) error
	FindAll(p *utils.Pagination, search string, status string) (*utils.Pagination, error)
	FindByID(id uint) (*Customer, error)
	FindByCode(code string) (*Customer, error)
	Update(c *Customer) error
	Delete(id uint) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db}
}

func (r *repository) Create(c *Customer) error {
	return r.db.Create(c).Error
}

func (r *repository) FindAll(p *utils.Pagination, search string, status string) (*utils.Pagination, error) {
	var customers []Customer
	var totalRows int64

	query := r.db.Model(&Customer{})

	if search != "" {
		query = query.Where("name ILIKE ? OR code ILIKE ? OR email ILIKE ?", "%"+search+"%", "%"+search+"%", "%"+search+"%")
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

	err = query.Offset(p.GetOffset()).Limit(p.GetLimit()).Order("created_at DESC").Find(&customers).Error
	if err != nil {
		return nil, err
	}

	p.Rows = customers
	return p, nil
}

func (r *repository) FindByID(id uint) (*Customer, error) {
	var c Customer
	err := r.db.First(&c, id).Error
	return &c, err
}

func (r *repository) FindByCode(code string) (*Customer, error) {
	var c Customer
	err := r.db.Where("code = ?", code).First(&c).Error
	return &c, err
}

func (r *repository) Update(c *Customer) error {
	return r.db.Save(c).Error
}

func (r *repository) Delete(id uint) error {
	return r.db.Delete(&Customer{}, id).Error
}
