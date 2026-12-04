package repository

import (
	"errors"

	"github.com/felipedestro/todolist/api/internal/model"
	"gorm.io/gorm"
)

var ErrUserNotFound = errors.New("user not found")

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(user *model.User) error {
	return r.db.Create(user).Error
}

func (r *UserRepository) FindByEmail(email string) (*model.User, error) {
	var user model.User
	if err := r.db.Where("email = ?", email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}

		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) FindByID(id uint) (*model.User, error) {
	var user model.User
	if err := r.db.First(&user, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}

		return nil, err
	}
	return &user, nil
}

func (r *UserRepository) Update(id uint, updates map[string]interface{}) error {
	existingUser, err := r.FindByID(id)
	if err != nil {
		return err
	}

	if existingUser == nil {
		return ErrUserNotFound
	}

	return r.db.Model(existingUser).
		Updates(updates).Error
}

func (r *UserRepository) Delete(id uint) error {
	existingUser, err := r.FindByID(id)
	if err != nil {
		return err
	}

	if existingUser == nil {
		return ErrUserNotFound
	}

	return r.db.Delete(existingUser).Error
}
