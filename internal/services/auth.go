package services

import (
	"errors"
	"fmt"
	"strings"

	"github.com/felipedestro/todolist/api/internal/dto"
	"github.com/felipedestro/todolist/api/internal/model"
	"github.com/felipedestro/todolist/api/internal/repository"
	"github.com/markbates/goth"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var (
	ErrAccountLinkRequired = errors.New("vinculação de conta necessária")
	ErrEmailAlreadyExists  = errors.New("e-mail já cadastrado")
	ErrValidation          = errors.New("dados inválidos")
	ErrInvalidCredentials  = errors.New("e-mail ou senha inválidos")
)

type AuthService struct {
	db                      *gorm.DB
	userRepository          *repository.UserRepository
	socialAccountRepository *repository.SocialAccountRepository
}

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

func (s *AuthService) Register(request dto.RegisterRequest) (*model.User, error) {
	request.Name = strings.TrimSpace(request.Name)
	request.Email = strings.ToLower(strings.TrimSpace(request.Email))

	if err := request.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrValidation, err)
	}

	existingUser, err := s.userRepository.FindByEmail(request.Email)
	if err != nil {
		return nil, fmt.Errorf("erro ao localizar usuário: %w", err)
	}

	if existingUser != nil {
		return nil, ErrEmailAlreadyExists
	}

	passwordHash, err := bcrypt.GenerateFromPassword(
		[]byte(request.Password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return nil, fmt.Errorf("erro ao gerar hash da senha: %w", err)
	}

	hashedPassword := string(passwordHash)

	newUser := &model.User{
		Name:     request.Name,
		Email:    request.Email,
		Password: &hashedPassword,
	}

	if err := s.userRepository.Create(newUser); err != nil {
		return nil, fmt.Errorf("erro ao cadastrar usuário: %w", err)
	}

	return newUser, nil
}

func (s *AuthService) Login(request dto.LoginRequest) (*model.User, error) {
	request.Email = strings.ToLower(strings.TrimSpace(request.Email))

	if err := request.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrValidation, err)
	}

	user, err := s.userRepository.FindByEmail(request.Email)
	if err != nil {
		return nil, fmt.Errorf("erro ao localizar email: %w", err)
	}

	if user == nil || user.Password == nil {
		return nil, ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(*user.Password), []byte(request.Password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	return user, nil
}
