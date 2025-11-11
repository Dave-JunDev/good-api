package repository

import (
	"context"
	"user-api/ent"
	"user-api/internal/domain"
)

const (
	DefaultPage  = 1
	DefaultLimit = 10
	Maxlimit     = 100
)

type UserRepository struct {
	client *ent.Client
}

func NewUserRepository(client *ent.Client) *UserRepository {
	return &UserRepository{client: client}
}

func (r *UserRepository) Create(ctx context.Context, u *domain.User) (*ent.User, error) {

	createdUser, err := r.client.User.
		Create().
		SetEmail(u.Email).
		SetPassword(u.Password).
		Save(ctx)

	if err != nil {
		return nil, err
	}

	return createdUser, nil
}

func (r *UserRepository) GetAll(ctx context.Context, page int, limit int) ([]*ent.User, error) {

	if page < 1 {
		page = DefaultPage
	}

	if limit < 1 || limit > Maxlimit {
		limit = DefaultLimit
	}

	offset := (page - 1) * limit

	users, err := r.client.User.
		Query().
		Offset(offset).
		Limit(limit).
		All(ctx)

	if err != nil {
		return nil, err
	}

	return users, nil
}
