package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/user/go-user-api/db/sqlc"
)

// ErrNotFound is returned when a requested user does not exist.
var ErrNotFound = errors.New("user not found")

// UserRepository defines the data-access contract for users.
type UserRepository interface {
	Create(ctx context.Context, params sqlc.CreateUserParams) (sqlc.User, error)
	GetByID(ctx context.Context, id int32) (sqlc.User, error)
	List(ctx context.Context, limit, offset int32) ([]sqlc.User, error)
	Update(ctx context.Context, params sqlc.UpdateUserParams) (sqlc.User, error)
	Delete(ctx context.Context, id int32) error
	Count(ctx context.Context) (int64, error)
}

type userRepository struct {
	q *sqlc.Queries
}

// NewUserRepository creates a new repository backed by the given *sql.DB.
func NewUserRepository(db *sql.DB) UserRepository {
	return &userRepository{q: sqlc.New(db)}
}

func (r *userRepository) Create(ctx context.Context, params sqlc.CreateUserParams) (sqlc.User, error) {
	user, err := r.q.CreateUser(ctx, params)
	if err != nil {
		return sqlc.User{}, fmt.Errorf("repository.CreateUser: %w", err)
	}
	return user, nil
}

func (r *userRepository) GetByID(ctx context.Context, id int32) (sqlc.User, error) {
	user, err := r.q.GetUserByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return sqlc.User{}, ErrNotFound
	}
	if err != nil {
		return sqlc.User{}, fmt.Errorf("repository.GetUserByID: %w", err)
	}
	return user, nil
}

func (r *userRepository) List(ctx context.Context, limit, offset int32) ([]sqlc.User, error) {
	users, err := r.q.ListUsers(ctx, sqlc.ListUsersParams{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return nil, fmt.Errorf("repository.ListUsers: %w", err)
	}
	return users, nil
}

func (r *userRepository) Update(ctx context.Context, params sqlc.UpdateUserParams) (sqlc.User, error) {
	user, err := r.q.UpdateUser(ctx, params)
	if errors.Is(err, sql.ErrNoRows) {
		return sqlc.User{}, ErrNotFound
	}
	if err != nil {
		return sqlc.User{}, fmt.Errorf("repository.UpdateUser: %w", err)
	}
	return user, nil
}

func (r *userRepository) Delete(ctx context.Context, id int32) error {
	// First verify the user exists so we can return a meaningful 404.
	if _, err := r.GetByID(ctx, id); err != nil {
		return err
	}
	if err := r.q.DeleteUser(ctx, id); err != nil {
		return fmt.Errorf("repository.DeleteUser: %w", err)
	}
	return nil
}

func (r *userRepository) Count(ctx context.Context) (int64, error) {
	count, err := r.q.CountUsers(ctx)
	if err != nil {
		return 0, fmt.Errorf("repository.CountUsers: %w", err)
	}
	return count, nil
}
