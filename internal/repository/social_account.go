// Package repository
package repository

import (
	"errors"

	"github.com/felipedestro/todolist/api/internal/model"
	"gorm.io/gorm"
)

type SocialAccountRepository struct {
	db *gorm.DB
}

func NewSocialAccountRepository(db *gorm.DB) *SocialAccountRepository {
	return &SocialAccountRepository{db: db}
}

func (r *SocialAccountRepository) Create(socialAccount *model.SocialAccount) error {
	return r.db.Create(socialAccount).Error
}

func (r *SocialAccountRepository) FindByProvider(provider, providerID string) (*model.SocialAccount, error) {
	var socialAccount model.SocialAccount

	err := r.db.Preload("User").
		Where("provider = ? AND provider_id = ?", provider, providerID).
		First(&socialAccount).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}

		return nil, err
	}

	return &socialAccount, nil
}

func (r *SocialAccountRepository) FindByUserID(userID uint) ([]model.SocialAccount, error) {
	var socialAccounts []model.SocialAccount
	if err := r.db.Where("user_id = ?", userID).Find(&socialAccounts).Error; err != nil {
		return nil, err
	}
	return socialAccounts, nil
}

func (r *SocialAccountRepository) FindByID(id uint) (*model.SocialAccount, error) {
	var socialAccount model.SocialAccount

	if err := r.db.First(&socialAccount, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}

		return nil, err
	}

	return &socialAccount, nil
}
