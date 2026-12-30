package services

import (
	"errors"
	"fmt"

	"github.com/felipedestro/todolist/api/internal/model"
	"github.com/felipedestro/todolist/api/internal/repository"
	"github.com/markbates/goth"
	"gorm.io/gorm"
)

type AuthService struct {
	db                      *gorm.DB
	userRepository          *repository.UserRepository
	socialAccountRepository *repository.SocialAccountRepository
}

var ErrAccountLinkRequired = errors.New("vinculação de conta necessária")

func NewAuthService(
	db *gorm.DB,
	userRepository *repository.UserRepository,
	socialAccountRepository *repository.SocialAccountRepository,
) *AuthService {
	return &AuthService{
		db:                      db,
		userRepository:          userRepository,
		socialAccountRepository: socialAccountRepository,
	}
}

func (s *AuthService) LoginWithGoogle(user goth.User) (*model.User, error) {
	account, err := s.socialAccountRepository.FindByProvider(user.Provider, user.UserID)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar conta social: %w", err)
	}

	if account != nil {
		return &account.User, nil
	}

	existingUser, err := s.userRepository.FindByEmail(user.Email)
	if err != nil {
		return nil, fmt.Errorf("erro ao localizar usuário: %w", err)
	}

	if existingUser != nil {
		return nil, ErrAccountLinkRequired
	}

	newUser := &model.User{
		Name:  user.Name,
		Email: user.Email,
	}

	err = s.db.Transaction(func(tx *gorm.DB) error {
		userRepo := repository.NewUserRepository(tx)
		socialRepo := repository.NewSocialAccountRepository(tx)

		if err := userRepo.Create(newUser); err != nil {
			return fmt.Errorf("erro ao criar usuário: %w", err)
		}

		social := &model.SocialAccount{
			UserID:     newUser.ID,
			ProviderID: user.UserID,
			Provider:   user.Provider,
		}

		if err := socialRepo.Create(social); err != nil {
			return fmt.Errorf("erro ao criar conta social: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("erro ao tentar criar usuário e conta: %w", err)
	}

	return newUser, nil
}

func (s *AuthService) GetAuthenticatedUser(userID uint) (*model.User, error) {
	user, err := s.userRepository.FindByID(userID)
	if err != nil {
		return nil, fmt.Errorf("erro ao localizar usuário: %w", err)
	}

	if user == nil {
		return nil, repository.ErrUserNotFound
	}

	return user, nil
}
