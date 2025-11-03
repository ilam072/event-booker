package service

import (
	"context"
	"errors"
	"event-booker/internal/types/domain"
	"event-booker/internal/types/dto"
	"event-booker/internal/user/repo"
	"event-booker/pkg/errutils"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"time"
)

type UserRepo interface {
	CreateUser(ctx context.Context, user domain.User) (uuid.UUID, error)
	GetUserByEmail(ctx context.Context, email string) (domain.User, error)
}

type TokenManager interface {
	NewToken(userID string, ttl time.Duration) (string, error)
}

type User struct {
	userRepo UserRepo
	manager  TokenManager

	tokenTTL time.Duration
}

func NewUser(repo UserRepo, manager TokenManager, tokenTTL time.Duration) *User {
	return &User{
		userRepo: repo,
		manager:  manager,
		tokenTTL: tokenTTL,
	}
}

func (u *User) Register(ctx context.Context, user dto.RegisterUser) (string, error) {
	const op = "service.user.Register"

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return "", errutils.Wrap(op, err)
	}

	domainUser := domain.User{
		ID:           uuid.New(),
		Email:        user.Email,
		PasswordHash: string(passwordHash),
	}

	ID, err := u.userRepo.CreateUser(ctx, domainUser)
	if err != nil {
		if errors.Is(err, repo.ErrUserAlreadyExists) {
			return "", errutils.Wrap(op, domain.ErrUserAlreadyExists)

		}
		return "", errutils.Wrap(op, err)
	}

	return ID.String(), nil
}

func (u *User) Login(ctx context.Context, creds dto.LoginUser) (string, error) {
	const op = "service.user.Login"

	// Получаем пользователя из базы по email
	user, err := u.userRepo.GetUserByEmail(ctx, creds.Email)
	if err != nil {
		if errors.Is(err, repo.ErrUserNotFound) {
			return "", errutils.Wrap(op, domain.ErrInvalidCredentials)
		}
		return "", errutils.Wrap(op, err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(creds.Password)); err != nil {
		return "", errutils.Wrap(op, domain.ErrInvalidCredentials)
	}

	token, err := u.manager.NewToken(user.ID.String(), u.tokenTTL)
	if err != nil {
		return "", errutils.Wrap(op, err)
	}

	return token, nil
}
