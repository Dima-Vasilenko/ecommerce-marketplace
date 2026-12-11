package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/alexedwards/argon2id"
	"github.com/dima-vasilenko/ecommerce-marketplace/services/identity/internal/auth"
	"github.com/dima-vasilenko/ecommerce-marketplace/services/identity/internal/domain"
	"github.com/google/uuid"
)

type FakeUserRepository struct {
	user         *domain.User
	userErr      error
	calledCreate int
}

func (f *FakeUserRepository) CreateUser(ctx context.Context, user *domain.User) error {
	f.calledCreate++
	if f.userErr != nil {
		return f.userErr
	}
	f.user = user
	return nil
}

func (f *FakeUserRepository) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	f.calledCreate++
	if f.userErr != nil {
		return nil, f.userErr
	}
	if f.user.Email != email {
		return nil, domain.ErrUserNotFound
	}
	return f.user, nil
}

func (f *FakeUserRepository) GetUserByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	return nil, nil
}

func createService(t *testing.T, repo *FakeUserRepository) *UserService {
	t.Helper()
	key := "3DKNyaNjjLFV24ujhE/u3CGq7+wK1VoHPpwUlWS5oU4="
	manager, err := auth.NewTokenManager([]byte(key), "identity_service", time.Minute*10)
	if err != nil {
		t.Fatalf("create manager: %v", err)
	}
	serv, err := NewUserService(repo, manager)
	if err != nil {
		t.Fatalf("create service: %v", err)
	}
	return serv
}

func TestSuccessfulRegistration(t *testing.T) {
	repo := &FakeUserRepository{}
	service := createService(t, repo)

	email := "user@gmail.com"
	password := "1234qwer"

	user, err := service.Register(context.Background(), email, password)

	if err != nil {
		t.Fatalf("expect succed registration")
	}

	if repo.calledCreate != 1 {
		t.Fatalf("expect one call of repo, recieve: %v", repo.calledCreate)
	}

	if email != user.Email {
		t.Errorf("recieve : %v, expect %v", user.Email, email)
	}

	if password == user.PasswordHash {
		t.Errorf("expect that password hash will different to password")
	}

	ok, err := argon2id.ComparePasswordAndHash(password, user.PasswordHash)
	if err != nil {
		t.Fatalf("compare password and hash: %v", err)
	}

	if !ok {
		t.Errorf("expect that hash from repo will equal to generated hash")
	}
}

func TestNormalizeEmail(t *testing.T) {
	repo := &FakeUserRepository{}
	service := createService(t, repo)

	email := "  uSer@gmail.Com  "
	password := "1234qwer"

	user, err := service.Register(context.Background(), email, password)

	if err != nil {
		t.Fatalf("expect succed registration")
	}

	if user.Email != "user@gmail.com" {
		t.Errorf("recieve : %v, expect %v", user.Email, email)
	}
}

func TestIncorrectEmail(t *testing.T) {
	repo := &FakeUserRepository{}
	service := createService(t, repo)

	email := "user_gmail.com"
	password := "1234qwer"

	_, err := service.Register(context.Background(), email, password)

	if !errors.Is(err, ErrIncorrectEmail) {
		t.Fatalf("expect incorrect email error")
	}

	if repo.calledCreate != 0 {
		t.Errorf("recieve : %v, expect %v", repo.calledCreate, 0)
	}
}

func TestIncorrectPassword(t *testing.T) {
	repo := &FakeUserRepository{}
	service := createService(t, repo)

	email := "user@gmail.com"
	password := "1234qwe"

	_, err := service.Register(context.Background(), email, password)

	if !errors.Is(err, ErrIncorrectPassword) {
		t.Fatalf("expect incorrect password error")
	}

	if repo.calledCreate != 0 {
		t.Errorf("recieve : %v, expect %v", repo.calledCreate, 0)
	}
}

func TestExistEmail(t *testing.T) {
	repo := &FakeUserRepository{userErr: domain.ErrEmailAlreadyExists}
	service := createService(t, repo)

	email := "user@gmail.com"
	password := "1234qwer"

	_, err := service.Register(context.Background(), email, password)
	_, err = service.Register(context.Background(), email, password)

	if !errors.Is(err, domain.ErrEmailAlreadyExists) {
		t.Fatalf("expect email already exists error, get: %v", err)
	}
}

func TestCalceledContext(t *testing.T) {
	repo := &FakeUserRepository{userErr: domain.ErrEmailAlreadyExists}
	service := createService(t, repo)

	email := "user@gmail.com"
	password := "1234qwer"

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := service.Register(ctx, email, password)

	if err == nil {
		t.Fatalf("expect token cancel error, but get: %v", err)
	}

	if repo.calledCreate != 0 {
		t.Errorf("expect no repo calls, get: %v", repo.calledCreate)
	}
}

func TestSuccessfulLogin(t *testing.T) {
	repo := &FakeUserRepository{}
	service := createService(t, repo)

	email := "user@gmail.com"
	password := "1234qwer"

	_, err := service.Register(context.Background(), email, password)
	if err != nil {
		t.Fatalf("expect succed registration")
	}

	loginRes, err := service.Login(context.Background(), email, password)

	if err != nil {
		t.Fatalf("expect succed login, %v", err)
	}

	if loginRes.AccessToken == "" {
		t.Error("expect anempty access token")
	}
}

func TestInvalidPasswordLogin(t *testing.T) {
	repo := &FakeUserRepository{}
	service := createService(t, repo)

	email := "user@gmail.com"
	password := "1234qwer"

	_, err := service.Register(context.Background(), email, password)
	if err != nil {
		t.Fatalf("expect succed registration")
	}

	_, err = service.Login(context.Background(), email, "1234qwert")

	if !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("expect %v get %v", ErrInvalidCredentials, err)
	}
}

func TestUserNotFoundLogin(t *testing.T) {
	repo := &FakeUserRepository{}
	service := createService(t, repo)

	email := "user@gmail.com"
	password := "1234qwer"

	_, err := service.Register(context.Background(), email, password)
	if err != nil {
		t.Fatalf("expect succed registration")
	}

	_, err = service.Login(context.Background(), "unknown@gmail.com", password)

	if !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("expect %v get %v", ErrInvalidCredentials, err)
	}
}

func TestInvalidEmailLogin(t *testing.T) {
	repo := &FakeUserRepository{}
	service := createService(t, repo)

	email := "user@gmail.com"
	password := "1234qwer"

	_, err := service.Register(context.Background(), email, password)
	if err != nil {
		t.Fatalf("expect succed registration")
	}

	_, err = service.Login(context.Background(), "user@gmailcom", password)

	if !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("expect %v get %v", ErrInvalidCredentials, err)
	}
}

func TestSuccessfulTrimEmailLogin(t *testing.T) {
	repo := &FakeUserRepository{}
	service := createService(t, repo)

	email := "user@gmail.com"
	password := "1234qwer"

	_, err := service.Register(context.Background(), email, password)
	if err != nil {
		t.Fatalf("expect succed registration")
	}

	_, err = service.Login(context.Background(), "   UsEr@gmail.Com  ", password)

	if err != nil {
		t.Fatalf("expect succed login, %v", err)
	}
}

func TestRepoErrorLogin(t *testing.T) {
	repo := &FakeUserRepository{userErr: errors.New("internal error")}
	service := createService(t, repo)

	email := "user@gmail.com"
	password := "1234qwer"

	service.Register(context.Background(), email, password)
	_, err := service.Login(context.Background(), "   UsEr@gmail.Com  ", password)
	if err == nil {
		t.Fatalf("expect internal error ")
	}
}

func TestCalceledContextLogin(t *testing.T) {
	repo := &FakeUserRepository{}
	service := createService(t, repo)

	email := "user@gmail.com"
	password := "1234qwer"

	_, err := service.Register(context.Background(), email, password)
	if err != nil {
		t.Fatalf("expect succed registration")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err = service.Login(ctx, "   UsEr@gmail.Com  ", password)
	if err == nil {
		t.Fatalf("expect cancceled toeken")
	}
}
