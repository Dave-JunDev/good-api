package core

import (
	"context"
	"errors"
	"user-api/ent"
	"user-api/internal/domain"

	"golang.org/x/crypto/bcrypt"
)

type UserRepository interface {
	Create(ctx context.Context, u *domain.User) (*ent.User, error)
	GetAll(ctx context.Context, page int, limit int) ([]*ent.User, error)
}

type UserService struct {
	repo UserRepository
}

func NewUserService(repo UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) CreateUser(ctx context.Context, u domain.User) (*ent.User, error) {

	if u.Email == "" || u.Password == "" {
		return nil, errors.New("email or password cannot be empty")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	u.PasswordHash = string(hashedPassword)

	return s.repo.Create(ctx, &u)
}

func (s *UserService) GetAllUsers(ctx context.Context, page int, limit int) ([]*ent.User, error) {
	return s.repo.GetAll(ctx, page, limit)
}
