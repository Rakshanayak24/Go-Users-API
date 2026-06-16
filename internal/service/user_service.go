package service

import (
	"context"
	"time"

	"github.com/example/go-users-api/internal/models"
	"github.com/example/go-users-api/internal/repository"
	"go.uber.org/zap"
)

const dobLayout = "2006-01-02"

// UserService defines the business-logic contract.
type UserService interface {
	CreateUser(ctx context.Context, req models.CreateUserRequest) (models.UserResponse, error)
	GetUserByID(ctx context.Context, id int64) (models.UserDetailResponse, error)
	UpdateUser(ctx context.Context, id int64, req models.UpdateUserRequest) (models.UserResponse, error)
	DeleteUser(ctx context.Context, id int64) error
	ListUsers(ctx context.Context, page, limit int) ([]models.UserDetailResponse, int64, error)
}

type userService struct {
	repo   repository.UserRepository
	logger *zap.Logger
}

// New creates a new UserService.
func New(repo repository.UserRepository, logger *zap.Logger) UserService {
	return &userService{repo: repo, logger: logger}
}

// CalculateAge returns the age in full years given a date of birth.
// Exported so it can be unit-tested independently.
func CalculateAge(dob time.Time) int {
	now := time.Now()
	years := now.Year() - dob.Year()
	// Subtract one year if the birthday hasn't occurred yet this year.
	if now.Month() < dob.Month() ||
		(now.Month() == dob.Month() && now.Day() < dob.Day()) {
		years--
	}
	return years
}

func (s *userService) CreateUser(ctx context.Context, req models.CreateUserRequest) (models.UserResponse, error) {
	dob, err := time.Parse(dobLayout, req.DOB)
	if err != nil {
		return models.UserResponse{}, err
	}

	user, err := s.repo.Create(ctx, req.Name, dob)
	if err != nil {
		s.logger.Error("failed to create user", zap.Error(err))
		return models.UserResponse{}, err
	}

	s.logger.Info("user created", zap.Int64("id", user.ID), zap.String("name", user.Name))
	return models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  user.Dob.Format(dobLayout),
	}, nil
}

func (s *userService) GetUserByID(ctx context.Context, id int64) (models.UserDetailResponse, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return models.UserDetailResponse{}, err
	}

	s.logger.Info("user fetched", zap.Int64("id", user.ID))
	return models.UserDetailResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  user.Dob.Format(dobLayout),
		Age:  CalculateAge(user.Dob),
	}, nil
}

func (s *userService) UpdateUser(ctx context.Context, id int64, req models.UpdateUserRequest) (models.UserResponse, error) {
	dob, err := time.Parse(dobLayout, req.DOB)
	if err != nil {
		return models.UserResponse{}, err
	}

	user, err := s.repo.Update(ctx, id, req.Name, dob)
	if err != nil {
		s.logger.Error("failed to update user", zap.Int64("id", id), zap.Error(err))
		return models.UserResponse{}, err
	}

	s.logger.Info("user updated", zap.Int64("id", user.ID))
	return models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  user.Dob.Format(dobLayout),
	}, nil
}

func (s *userService) DeleteUser(ctx context.Context, id int64) error {
	err := s.repo.Delete(ctx, id)
	if err != nil {
		s.logger.Error("failed to delete user", zap.Int64("id", id), zap.Error(err))
		return err
	}
	s.logger.Info("user deleted", zap.Int64("id", id))
	return nil
}

func (s *userService) ListUsers(ctx context.Context, page, limit int) ([]models.UserDetailResponse, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}
	offset := int32((page - 1) * limit)

	users, err := s.repo.List(ctx, int32(limit), offset)
	if err != nil {
		s.logger.Error("failed to list users", zap.Error(err))
		return nil, 0, err
	}

	total, err := s.repo.Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	result := make([]models.UserDetailResponse, 0, len(users))
	for _, u := range users {
		result = append(result, models.UserDetailResponse{
			ID:   u.ID,
			Name: u.Name,
			DOB:  u.Dob.Format(dobLayout),
			Age:  CalculateAge(u.Dob),
		})
	}

	s.logger.Info("users listed", zap.Int("count", len(result)), zap.Int64("total", total))
	return result, total, nil
}
