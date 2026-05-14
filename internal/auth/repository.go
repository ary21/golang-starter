package auth

import (
	"github.com/ary21/golang-starter/internal/user"
	"gorm.io/gorm"
)

type Repository interface {
	FindByEmail(email string) (*user.User, error)
	FindByID(id uint) (*user.User, error)
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{db}
}

func (r *repository) FindByEmail(email string) (*user.User, error) {
	var u user.User
	err := r.db.Where("email = ? AND status = ?", email, user.StatusActive).First(&u).Error
	return &u, err
}

func (r *repository) FindByID(id uint) (*user.User, error) {
	var u user.User
	err := r.db.First(&u, id).Error
	return &u, err
}
