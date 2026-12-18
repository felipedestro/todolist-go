package services

import (
	"errors"

	"github.com/felipedestro/todolist/api/internal/model"
	"github.com/felipedestro/todolist/api/internal/repository"
	"gorm.io/gorm"
)

var ErrSocialAccountNotFound = errors.New("social account not found")

type SocialAccountService struct {
	socialAccountRepository *repository.SocialAccountRepository
}

func NewSocialAccountService(socialAccountRepo *repository.SocialAccountRepository) *SocialAccountService {
	return &SocialAccountService{
		socialAccountRepository: socialAccountRepo,
	}
}

func (s *SocialAccountService) FindByProvider(provider, providerID string) (*model.SocialAccount, error) {
	socialAccount, err := s.socialAccountRepository.FindByProvider(provider, providerID)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrSocialAccountNotFound
	}

	if err != nil {
		return nil, err
	}

	return socialAccount, nil
}

func (s *SocialAccountService) FindByUserID(userID uint) ([]model.SocialAccount, error) {
	socialAccounts, err := s.socialAccountRepository.FindByUserID(userID)
	if err != nil {
		return nil, err
	}

	return socialAccounts, nil
}
