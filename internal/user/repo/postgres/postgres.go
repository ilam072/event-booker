package userrepo

import (
	"context"
	"database/sql"
	"errors"
	"event-booker/internal/types/domain"
	"event-booker/internal/user/repo"
	"event-booker/pkg/errutils"
	"github.com/lib/pq"
	"github.com/wb-go/wbf/dbpg"

	"github.com/google/uuid"
)

type UserRepo struct {
	db *dbpg.DB
}

func New(db *dbpg.DB) *UserRepo {
	return &UserRepo{db: db}
}

func (r *UserRepo) CreateUser(ctx context.Context, user domain.User) (uuid.UUID, error) {
	query := `
		INSERT INTO users (id, email, password_hash)
		VALUES ($1, $2, $3)
		RETURNING id;
	`

	var id uuid.UUID
	if err := r.db.QueryRowContext(ctx, query, user.ID, user.Email, user.PasswordHash).Scan(&id); err != nil {
		if isUniqueViolation(err) {
			return uuid.Nil, errutils.Wrap("failed to create user", repo.ErrUserAlreadyExists)
		}
		return uuid.Nil, errutils.Wrap("failed to create user", err)
	}

	return id, nil
}

func (r *UserRepo) GetUserByEmail(ctx context.Context, email string) (domain.User, error) {
	query := `
		SELECT id, email, password_hash, created_at
		FROM users
		WHERE email = $1;
	`

	var user domain.User
	err := r.db.QueryRowContext(ctx, query, email).
		Scan(&user.ID, &user.Email, &user.PasswordHash, &user.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.User{}, errutils.Wrap("failed to get user", repo.ErrUserNotFound)
		}
		return domain.User{}, errutils.Wrap("failed to get user", err)
	}

	return user, nil
}

func (r *UserRepo) GetUserByID(ctx context.Context, ID uuid.UUID) (domain.User, error) {
	query := `
		SELECT id, email, password_hash, created_at
		FROM users
		WHERE id = $1;
	`

	var user domain.User
	err := r.db.QueryRowContext(ctx, query, ID).
		Scan(&user.ID, &user.Email, &user.PasswordHash, &user.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.User{}, errutils.Wrap("failed to get user", repo.ErrUserNotFound)
		}
		return domain.User{}, errutils.Wrap("failed to get user", err)
	}

	return user, nil
}

func isUniqueViolation(err error) bool {
	var pqErr *pq.Error
	return errors.As(err, &pqErr) && pqErr.Code == "23505"
}
