package service

import (
	"context"
	"fmt"
	"time"

	"github.com/user/go-user-api/db/sqlc"
	"github.com/user/go-user-api/internal/models"
	"github.com/user/go-user-api/internal/repository"
	"go.uber.org/zap"
)

const dobLayout = "2006-01-02"

// UserService defines business-logic operations for users.
type UserService interface {
	CreateUser(ctx context.Context, req models.CreateUserRequest) (models.UserResponse, error)
	GetUser(ctx context.Context, id int32) (models.UserWithAgeResponse, error)
	ListUsers(ctx context.Context, page, limit int) (models.PaginatedUsersResponse, error)
	UpdateUser(ctx context.Context, id int32, req models.UpdateUserRequest) (models.UserResponse, error)
	DeleteUser(ctx context.Context, id int32) error
}

type userService struct {
	repo   repository.UserRepository
	logger *zap.Logger
}

// NewUserService creates a new UserService.
func NewUserService(repo repository.UserRepository, logger *zap.Logger) UserService {
	return &userService{repo: repo, logger: logger}
}

// CalculateAge computes a person's age from their date of birth.
// Exported so it can be unit-tested independently.
func CalculateAge(dob time.Time) int {
	now := time.Now()
	years := now.Year() - dob.Year()
	// Move birthday to the current year and check whether it has passed yet.
	if now.YearDay() < dob.YearDay() {
		years--
	}
	return years
}

func (s *userService) CreateUser(ctx context.Context, req models.CreateUserRequest) (models.UserResponse, error) {
	dob, err := time.Parse(dobLayout, req.DOB)
	if err != nil {
		return models.UserResponse{}, fmt.Errorf("invalid dob format: %w", err)
	}

	user, err := s.repo.Create(ctx, sqlc.CreateUserParams{
		Name: req.Name,
		Dob:  dob,
	})
	if err != nil {
		s.logger.Error("failed to create user", zap.Error(err))
		return models.UserResponse{}, err
	}

	s.logger.Info("user created", zap.Int32("id", user.ID), zap.String("name", user.Name))
	return toUserResponse(user), nil
}

func (s *userService) GetUser(ctx context.Context, id int32) (models.UserWithAgeResponse, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return models.UserWithAgeResponse{}, err
	}

	s.logger.Info("user fetched", zap.Int32("id", user.ID))
	return toUserWithAgeResponse(user), nil
}

func (s *userService) ListUsers(ctx context.Context, page, limit int) (models.PaginatedUsersResponse, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}
	offset := (page - 1) * limit

	users, err := s.repo.List(ctx, int32(limit), int32(offset))
	if err != nil {
		s.logger.Error("failed to list users", zap.Error(err))
		return models.PaginatedUsersResponse{}, err
	}

	total, err := s.repo.Count(ctx)
	if err != nil {
		return models.PaginatedUsersResponse{}, err
	}

	totalPages := int(total) / limit
	if int(total)%limit != 0 {
		totalPages++
	}

	data := make([]models.UserWithAgeResponse, 0, len(users))
	for _, u := range users {
		data = append(data, toUserWithAgeResponse(u))
	}

	s.logger.Info("users listed", zap.Int("count", len(data)), zap.Int("page", page))
	return models.PaginatedUsersResponse{
		Data:       data,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}, nil
}

func (s *userService) UpdateUser(ctx context.Context, id int32, req models.UpdateUserRequest) (models.UserResponse, error) {
	dob, err := time.Parse(dobLayout, req.DOB)
	if err != nil {
		return models.UserResponse{}, fmt.Errorf("invalid dob format: %w", err)
	}

	user, err := s.repo.Update(ctx, sqlc.UpdateUserParams{
		ID:   id,
		Name: req.Name,
		Dob:  dob,
	})
	if err != nil {
		s.logger.Error("failed to update user", zap.Int32("id", id), zap.Error(err))
		return models.UserResponse{}, err
	}

	s.logger.Info("user updated", zap.Int32("id", user.ID))
	return toUserResponse(user), nil
}

func (s *userService) DeleteUser(ctx context.Context, id int32) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		s.logger.Error("failed to delete user", zap.Int32("id", id), zap.Error(err))
		return err
	}
	s.logger.Info("user deleted", zap.Int32("id", id))
	return nil
}

// ── helpers ──────────────────────────────────────────────────────────────────

func toUserResponse(u sqlc.User) models.UserResponse {
	return models.UserResponse{
		ID:   u.ID,
		Name: u.Name,
		DOB:  u.Dob.Format(dobLayout),
	}
}

func toUserWithAgeResponse(u sqlc.User) models.UserWithAgeResponse {
	return models.UserWithAgeResponse{
		ID:   u.ID,
		Name: u.Name,
		DOB:  u.Dob.Format(dobLayout),
		Age:  CalculateAge(u.Dob),
	}
}
