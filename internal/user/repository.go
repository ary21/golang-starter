package user

import (
	"github.com/ary21/golang-starter/internal/utils"
	"gorm.io/gorm"
)

type Repository interface {
	Create(u *User) error
	FindAll(p *utils.Pagination, search string, role string, status string) (*utils.Pagination, error)
	FindByID(id uint) (*User, error)
	FindByEmail(email string) (*User, error)
	Update(u *User) error
	Delete(id uint) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db}
}

func (r *repository) Create(u *User) error {
	return r.db.Create(u).Error
}

func (r *repository) FindAll(p *utils.Pagination, search string, role string, status string) (*utils.Pagination, error) {
	var users []User
	var totalRows int64

	query := r.db.Model(&User{})

	if search != "" {
		query = query.Where("name ILIKE ? OR email ILIKE ?", "%"+search+"%", "%"+search+"%")
	}

	if role != "" {
		query = query.Where("role = ?", role)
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

	err = query.Offset(p.GetOffset()).Limit(p.GetLimit()).Order("created_at DESC").Find(&users).Error
	if err != nil {
		return nil, err
	}

	p.Rows = users
	return p, nil
}

func (r *repository) FindByID(id uint) (*User, error) {
	var u User
	err := r.db.First(&u, id).Error
	return &u, err
}

func (r *repository) FindByEmail(email string) (*User, error) {
	var u User
	err := r.db.Where("email = ?", email).First(&u).Error
	return &u, err
}

func (r *repository) Update(u *User) error {
	return r.db.Save(u).Error
}

func (r *repository) Delete(id uint) error {
	return r.db.Delete(&User{}, id).Error
}
