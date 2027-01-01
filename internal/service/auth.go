package service

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"

	"github.com/quondem/job-tracker/internal/model"
	"golang.org/x/crypto/bcrypt"
)

type UserRepository interface {
	Create(ctx context.Context, email, passwordHash string) (model.User, error)
	GetByEmail(ctx context.Context, email string) (model.User, error)
}

type TokenGenerator interface {
	Generate(userID int64) (string, error)
}

type AuthService struct {
	users  UserRepository
	tokens TokenGenerator
}

func NewAuthService(users UserRepository, tokens TokenGenerator) *AuthService {
	return &AuthService{
		users:  users,
		tokens: tokens,
	}
}

func (s *AuthService) Register(ctx context.Context, input model.RegisterInput) (model.User, error) {
	email := strings.ToLower(strings.TrimSpace(input.Email))
	if !isValidEmail(email) {
		return model.User{}, fmt.Errorf("%w: invalid email", model.ErrInvalidInput)
	}

	if len(input.Password) < 8 {
		return model.User{}, fmt.Errorf("%w: password must be at least 8 bytes", model.ErrInvalidInput)
	}
	if len(input.Password) > 72 {
		return model.User{}, fmt.Errorf("%w: password must be at most 72 bytes", model.ErrInvalidInput)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return model.User{}, fmt.Errorf("service.Register hash password: %w", err)
	}

	return s.users.Create(ctx, email, string(hash))
}

func (s *AuthService) Login(ctx context.Context, input model.LoginInput) (string, error) {
	email := strings.ToLower(strings.TrimSpace(input.Email))
	if email == "" || input.Password == "" {
		return "", model.ErrInvalidCredentials
	}

	user, err := s.users.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return "", model.ErrInvalidCredentials
		}
		return "", err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(input.Password)); err != nil {
		return "", model.ErrInvalidCredentials
	}

	token, err := s.tokens.Generate(user.ID)
	if err != nil {
		return "", fmt.Errorf("service.Login generate token: %w", err)
	}

	return token, nil
}

func isValidEmail(email string) bool {
	if email == "" {
		return false
	}
	addr, err := mail.ParseAddress(email)
	return err == nil && addr.Address == email
}
