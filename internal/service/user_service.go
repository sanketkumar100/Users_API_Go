package service

import (
	"context"
	"fmt"
	"time"

	"github.com/go-playground/validator/v10"
	"go.uber.org/zap"

	generated "user-api/db/sqlc/generated"
	"user-api/internal/models"
	"user-api/internal/repository"
)

// UserService defines the business-logic contract.
type UserService interface {
	CreateUser(ctx context.Context, req models.CreateUserRequest) (models.UserResponse, error)
	GetUserByID(ctx context.Context, id int64) (models.UserWithAgeResponse, error)
	GetAllUsers(ctx context.Context) ([]models.UserWithAgeResponse, error)
	UpdateUser(ctx context.Context, id int64, req models.UpdateUserRequest) (models.UserResponse, error)
	DeleteUser(ctx context.Context, id int64) error
}

type userService struct {
	repo     repository.UserRepository
	validate *validator.Validate
	log      *zap.Logger
}

// NewUserService constructs the service with its dependencies.
func NewUserService(repo repository.UserRepository, log *zap.Logger) UserService {
	v := validator.New()
	registerCustomValidations(v)
	return &userService{repo: repo, validate: v, log: log}
}

// ── public methods ─────────────────────────────────────────────────────────────

func (s *userService) CreateUser(ctx context.Context, req models.CreateUserRequest) (models.UserResponse, error) {
	if err := s.validate.Struct(req); err != nil {
		return models.UserResponse{}, err
	}

	dob, _ := time.Parse(models.DOBLayout(), req.DOB) // already validated

	id, err := s.repo.Create(ctx, generated.CreateUserParams{
		Name: req.Name,
		Dob:  dob,
	})
	if err != nil {
		s.log.Error("service.CreateUser: repository error", zap.Error(err))
		return models.UserResponse{}, fmt.Errorf("internal server error")
	}

	s.log.Info("user created", zap.Int64("id", id), zap.String("name", req.Name))
	return models.UserResponse{ID: id, Name: req.Name, DOB: req.DOB}, nil
}

func (s *userService) GetUserByID(ctx context.Context, id int64) (models.UserWithAgeResponse, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return models.UserWithAgeResponse{}, err // ErrNotFound propagates as-is
	}
	s.log.Info("user fetched", zap.Int64("id", id))
	return toUserWithAge(user), nil
}

func (s *userService) GetAllUsers(ctx context.Context) ([]models.UserWithAgeResponse, error) {
	users, err := s.repo.GetAll(ctx)
	if err != nil {
		s.log.Error("service.GetAllUsers: repository error", zap.Error(err))
		return nil, fmt.Errorf("internal server error")
	}

	result := make([]models.UserWithAgeResponse, 0, len(users))
	for _, u := range users {
		result = append(result, toUserWithAge(u))
	}

	s.log.Info("users listed", zap.Int("count", len(result)))
	return result, nil
}

func (s *userService) UpdateUser(ctx context.Context, id int64, req models.UpdateUserRequest) (models.UserResponse, error) {
	if err := s.validate.Struct(req); err != nil {
		return models.UserResponse{}, err
	}

	dob, _ := time.Parse(models.DOBLayout(), req.DOB)

	if err := s.repo.Update(ctx, generated.UpdateUserParams{
		ID:   id,
		Name: req.Name,
		Dob:  dob,
	}); err != nil {
		if err == repository.ErrNotFound {
			return models.UserResponse{}, repository.ErrNotFound
		}
		s.log.Error("service.UpdateUser: repository error", zap.Int64("id", id), zap.Error(err))
		return models.UserResponse{}, fmt.Errorf("internal server error")
	}

	s.log.Info("user updated", zap.Int64("id", id), zap.String("name", req.Name))
	return models.UserResponse{ID: id, Name: req.Name, DOB: req.DOB}, nil
}

func (s *userService) DeleteUser(ctx context.Context, id int64) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		if err == repository.ErrNotFound {
			return repository.ErrNotFound
		}
		s.log.Error("service.DeleteUser: repository error", zap.Int64("id", id), zap.Error(err))
		return fmt.Errorf("internal server error")
	}
	s.log.Info("user deleted", zap.Int64("id", id))
	return nil
}

// ── helpers ────────────────────────────────────────────────────────────────────

func toUserWithAge(u generated.User) models.UserWithAgeResponse {
	return models.UserWithAgeResponse{
		ID:   u.ID,
		Name: u.Name,
		DOB:  u.Dob.Format(models.DOBLayout()),
		Age:  models.CalculateAge(u.Dob),
	}
}

// registerCustomValidations adds the project-specific validator tags.
func registerCustomValidations(v *validator.Validate) {
	// dob_format: must parse as YYYY-MM-DD
	_ = v.RegisterValidation("dob_format", func(fl validator.FieldLevel) bool {
		_, err := time.Parse("2006-01-02", fl.Field().String())
		return err == nil
	})

	// dob_not_future: date must not be in the future
	_ = v.RegisterValidation("dob_not_future", func(fl validator.FieldLevel) bool {
		t, err := time.Parse("2006-01-02", fl.Field().String())
		if err != nil {
			return false // format already caught by dob_format
		}
		return !t.After(time.Now())
	})
}