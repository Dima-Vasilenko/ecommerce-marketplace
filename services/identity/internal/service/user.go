package service

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/alexedwards/argon2id"
	"github.com/google/uuid"

	"github.com/dima-vasilenko/ecommerce-marketplace/services/identity/internal/domain"
)

var (
	ErrIncorrectEmail     = errors.New("incorrect email")
	ErrIncorrectPassword  = errors.New("incorrect password")
	ErrInvalidCredentials = errors.New("invalid credentials")
)

type LoginResult struct {
	AccessToken string
	ExpiresAt   time.Time
}

type UserRepository interface {
	CreateUser(ctx context.Context, user *domain.User) error
	GetUserByEmail(ctx context.Context, email string) (*domain.User, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (*domain.User, error)
}

type AccessTokenGenerator interface {
	GenerateToken(userID uuid.UUID) (string, time.Time, error)
}

type UserService struct {
	repository      UserRepository
	accessGenerator AccessTokenGenerator
	dummyHash       string
}

func NewUserService(repo UserRepository, gen AccessTokenGenerator) (*UserService, error) {
	if repo == nil {
		return nil, errors.New("repository is nil")
	}

	if gen == nil {
		return nil, errors.New("access token generator is nil")
	}

	dummyHash, err := argon2id.CreateHash("1234qwer", argon2id.DefaultParams)
	if err != nil {
		return nil, fmt.Errorf("create dummy hash: %w", err)
	}

	return &UserService{
		repository:      repo,
		accessGenerator: gen,
		dummyHash:       dummyHash,
	}, nil
}

func isValidEmail(email string) (string, bool) {
	normalEmail := strings.ToLower(strings.TrimSpace(email))
	if normalEmail == "" {
		return "", false
	}

	addr, err := mail.ParseAddress(normalEmail)
	if err != nil {
		return "", false
	}

	if addr.Address != normalEmail {
		return "", false
	}

	parts := strings.Split(normalEmail, "@")
	if len(parts) != 2 || !strings.Contains(parts[1], ".") {
		return "", false
	}
	return normalEmail, true
}

func (s *UserService) Register(ctx context.Context, email, password string) (*domain.User, error) {
	normalizedEmail, ok := isValidEmail(email)
	if !ok {
		return nil, ErrIncorrectEmail
	}

	if utf8.RuneCountInString(password) < 8 || len(password) > 1024 {
		return nil, ErrIncorrectPassword
	}

	id, err := uuid.NewRandom()
	if err != nil {
		return nil, fmt.Errorf("generate user id: %w", err)
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	hash, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {
		return nil, fmt.Errorf("generate argon hash: %w", err)
	}

	user := &domain.User{
		ID:           id,
		Email:        normalizedEmail,
		PasswordHash: hash,
	}

	createErr := s.repository.CreateUser(ctx, user)
	if createErr != nil {
		return nil, fmt.Errorf("create user: %w", createErr)
	}
	return user, nil
}

func (s *UserService) Login(ctx context.Context, email, password string) (*LoginResult, error) {

	normalizedEmail, okEmail := isValidEmail(email)
	if !okEmail {

		_, err := argon2id.ComparePasswordAndHash(password, s.dummyHash)
		if err != nil {
			return nil, fmt.Errorf("compare dummy hash: %w", err)
		}

		return nil, ErrInvalidCredentials
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	user, err := s.repository.GetUserByEmail(ctx, normalizedEmail)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			_, err := argon2id.ComparePasswordAndHash(password, s.dummyHash)
			if err != nil {
				return nil, fmt.Errorf("compare dummy hash: %w", err)
			}

			return nil, ErrInvalidCredentials
		}
		return nil, fmt.Errorf("get user by email: %w", err)
	}

	if user == nil {
		return nil, errors.New("return nil user from repo")
	}

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	passwordMatches, err := argon2id.ComparePasswordAndHash(password, user.PasswordHash)
	if err != nil {
		return nil, fmt.Errorf("compare password: %w", err)
	}

	if !passwordMatches {
		return nil, ErrInvalidCredentials
	}

	token, exp, err := s.accessGenerator.GenerateToken(user.ID)
	if err != nil {
		return nil, fmt.Errorf("token generation: %w", err)
	}

	return &LoginResult{
		AccessToken: token,
		ExpiresAt:   exp,
	}, nil
}
