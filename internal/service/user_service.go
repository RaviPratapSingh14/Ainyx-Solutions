package service

import (
	"context"
	"time"

	"ravi-backend/db/sqlc"
	"ravi-backend/internal/models"
	"ravi-backend/internal/repository"
)

const dobLayout = "2006-01-02"

type UserService interface {
	Create(ctx context.Context, req models.UserRequest) (models.UserResponse, error)
	GetByID(ctx context.Context, id int32) (models.UserWithAgeResponse, error)
	List(ctx context.Context, page int32, limit int32) ([]models.UserWithAgeResponse, error)
	Update(ctx context.Context, id int32, req models.UserRequest) (models.UserResponse, error)
	Delete(ctx context.Context, id int32) error
}

type userService struct {
	repo repository.UserRepository
	now  func() time.Time
}

func NewUserService(repo repository.UserRepository) UserService {
	return &userService{
		repo: repo,
		now:  time.Now,
	}
}

func (s *userService) Create(ctx context.Context, req models.UserRequest) (models.UserResponse, error) {
	dob, err := parseDOB(req.Dob)
	if err != nil {
		return models.UserResponse{}, err
	}

	user, err := s.repo.Create(ctx, sqlc.CreateUserParams{
		Name: req.Name,
		Dob:  dob,
	})
	if err != nil {
		return models.UserResponse{}, err
	}
	return toUserResponse(user), nil
}

func (s *userService) GetByID(ctx context.Context, id int32) (models.UserWithAgeResponse, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return models.UserWithAgeResponse{}, err
	}
	return s.toUserWithAgeResponse(user), nil
}

func (s *userService) List(ctx context.Context, page int32, limit int32) ([]models.UserWithAgeResponse, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	users, err := s.repo.List(ctx, sqlc.ListUsersParams{
		Limit:  limit,
		Offset: (page - 1) * limit,
	})
	if err != nil {
		return nil, err
	}

	response := make([]models.UserWithAgeResponse, 0, len(users))
	for _, user := range users {
		response = append(response, s.toUserWithAgeResponse(user))
	}
	return response, nil
}

func (s *userService) Update(ctx context.Context, id int32, req models.UserRequest) (models.UserResponse, error) {
	dob, err := parseDOB(req.Dob)
	if err != nil {
		return models.UserResponse{}, err
	}

	user, err := s.repo.Update(ctx, sqlc.UpdateUserParams{
		ID:   id,
		Name: req.Name,
		Dob:  dob,
	})
	if err != nil {
		return models.UserResponse{}, err
	}
	return toUserResponse(user), nil
}

func (s *userService) Delete(ctx context.Context, id int32) error {
	return s.repo.Delete(ctx, id)
}

func parseDOB(value string) (time.Time, error) {
	return time.Parse(dobLayout, value)
}

func toUserResponse(user sqlc.User) models.UserResponse {
	return models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		Dob:  user.Dob.Format(dobLayout),
	}
}

func (s *userService) toUserWithAgeResponse(user sqlc.User) models.UserWithAgeResponse {
	return models.UserWithAgeResponse{
		ID:   user.ID,
		Name: user.Name,
		Dob:  user.Dob.Format(dobLayout),
		Age:  CalculateAge(user.Dob, s.now()),
	}
}
