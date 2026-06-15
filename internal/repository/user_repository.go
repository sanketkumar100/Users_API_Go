package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	generated "user-api/db/sqlc/generated"
)

// ErrNotFound is returned when a requested user does not exist.
var ErrNotFound = errors.New("user not found")

// UserRepository defines the persistence contract used by the service layer.
type UserRepository interface {
	Create(ctx context.Context, arg generated.CreateUserParams) (int64, error)
	GetByID(ctx context.Context, id int64) (generated.User, error)
	GetAll(ctx context.Context) ([]generated.User, error)
	Update(ctx context.Context, arg generated.UpdateUserParams) error
	Delete(ctx context.Context, id int64) error
}

type userRepository struct {
	q *generated.Queries
}

// NewUserRepository constructs a repository backed by SQLC Queries.
func NewUserRepository(q *generated.Queries) UserRepository {
	return &userRepository{q: q}
}

func (r *userRepository) Create(ctx context.Context, arg generated.CreateUserParams) (int64, error) {
	result, err := r.q.CreateUser(ctx, arg)
	if err != nil {
		return 0, fmt.Errorf("repository.Create: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("repository.Create: last insert id: %w", err)
	}
	return id, nil
}

func (r *userRepository) GetByID(ctx context.Context, id int64) (generated.User, error) {
	user, err := r.q.GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return generated.User{}, ErrNotFound
		}
		return generated.User{}, fmt.Errorf("repository.GetByID: %w", err)
	}
	return user, nil
}

func (r *userRepository) GetAll(ctx context.Context) ([]generated.User, error) {
	users, err := r.q.GetAllUsers(ctx)
	if err != nil {
		return nil, fmt.Errorf("repository.GetAll: %w", err)
	}
	return users, nil
}

func (r *userRepository) Update(ctx context.Context, arg generated.UpdateUserParams) error {
	// Verify the record exists so we can return a meaningful ErrNotFound.
	if _, err := r.GetByID(ctx, arg.ID); err != nil {
		return err
	}
	if err := r.q.UpdateUser(ctx, arg); err != nil {
		return fmt.Errorf("repository.Update: %w", err)
	}
	return nil
}

func (r *userRepository) Delete(ctx context.Context, id int64) error {
	// Verify existence first.
	if _, err := r.GetByID(ctx, id); err != nil {
		return err
	}
	if err := r.q.DeleteUser(ctx, id); err != nil {
		return fmt.Errorf("repository.Delete: %w", err)
	}
	return nil
}